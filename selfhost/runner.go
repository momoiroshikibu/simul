package selfhost

import (
    "context"
    "fmt"

    "simul/acceptance"
    "simul/agent"
    "simul/conflict"
    "simul/evaluator"
    "simul/gate"
    "simul/governance"
    "simul/model"
    "simul/reconciliation"
    "simul/stages"
    "simul/workflow"
)

type Request struct {
    Topic         string
    ChangeRequest string
    RepoRoot      string
    Project       governance.Project
    Proposal      governance.ChangeProposal
    Governance    governance.Policy
    History       []model.Evidence
}

type Runner struct {
    Proposers           []agent.Agent
    Critics             []agent.Agent
    Mapper              conflict.Mapper
    Acceptance          acceptance.Suite
    Reconciler          reconciliation.Reconciler
    Gate                gate.GovernedPolicy
    ProposalStage       stages.ProposalStage
    CritiqueStage       stages.CritiqueStage
    ConflictStage       stages.ConflictStage
    AcceptanceStage     stages.AcceptanceStage
    ReconciliationStage stages.ReconciliationStage
    DecisionStage       stages.DecisionStage
}

type Result struct {
    States              []workflow.State
    Model               model.DesignModel
    Critiques           []model.Critique
    Evidence            []model.Evidence
    Summary             evaluator.Summary
    Reconciliation      reconciliation.Result
    Decision            gate.Decision
    GovernanceCases     []governance.EscalationCase
    GovernanceConflicts []model.Conflict
}

func (r Runner) Run(ctx context.Context, req Request) (Result, error) {
    engine := workflow.New()
    states := []workflow.State{engine.State()}
    advance := func(next workflow.State) error {
        if err := engine.Transition(next); err != nil {
            return err
        }
        states = append(states, engine.State())
        return nil
    }

    for _, next := range []workflow.State{
        workflow.StateFramed,
        workflow.StateConcurrentDesign,
        workflow.StateAPIFrozen,
        workflow.StateParallelImplementation,
    } {
        if err := advance(next); err != nil {
            return Result{}, err
        }
    }

    topic := req.Topic
    if topic == "" {
        topic = "simul-self-change"
    }

    dm := model.DesignModel{ID: req.Proposal.ID, Goal: firstNonEmpty(req.Proposal.Title, req.ChangeRequest, topic)}

    propOut, err := r.ProposalStage.Run(ctx, stages.ProposalInput{
        Topic:         topic,
        ChangeRequest: req.ChangeRequest,
        DesignModel:   dm,
        Explicit:      req.Proposal,
        Proposers:     r.Proposers,
    })
    if err != nil {
        return Result{}, fmt.Errorf("proposal stage: %w", err)
    }
    dm.ID = propOut.ChangeProposal.ID
    dm.Goal = firstNonEmpty(propOut.ChangeProposal.Title, req.ChangeRequest, topic)
    dm.Proposals = propOut.Proposals

    critiques, err := r.CritiqueStage.Run(ctx, r.Critics, dm, propOut.Proposals)
    if err != nil {
        return Result{}, fmt.Errorf("critique stage: %w", err)
    }
    dm.Critiques = critiques

    r.ConflictStage.Mapper = r.Mapper
    dm.Conflicts = r.ConflictStage.Run(dm)

    accOut, err := r.AcceptanceStage.Run(ctx, r.Acceptance, acceptance.Subject{RepoRoot: req.RepoRoot, Model: dm})
    if err != nil {
        return Result{}, fmt.Errorf("acceptance stage: %w", err)
    }
    evidence := accOut.Evidence
    summary := accOut.Summary
    dm.Evidence = evidence

    if err := advance(workflow.StateIntegratedEvaluation); err != nil {
        return Result{}, err
    }

    policy := req.Governance
    if policy.IsZero() {
        policy = governance.DefaultFoundationPolicy()
    }

    r.ReconciliationStage.Reconciler = r.Reconciler
    recOut, err := r.ReconciliationStage.Run(stages.ReconciliationInput{
        Topic:         topic,
        ChangeRequest: req.ChangeRequest,
        Proposals:     propOut.Proposals,
        Critiques:     critiques,
        Evidence:      evidence,
        Policy:        policy,
        Project:       req.Project,
        History:       req.History,
        Conflicts:     dm.Conflicts,
    })
    if err != nil {
        return Result{}, fmt.Errorf("reconciliation stage: %w", err)
    }
    evidence, summary = stages.MergeEvidence(evidence, recOut.DropEvidence)
    dm.Evidence = evidence

    switch recOut.Result.Status {
    case reconciliation.StatusNeedsHuman:
        dm.Conflicts = append(dm.Conflicts, recOut.Result.ToConflict(topic))
        if err := advance(workflow.StateHumanReview); err != nil {
            return Result{}, err
        }
        if err := advance(workflow.StateRejected); err != nil {
            return Result{}, err
        }
        return Result{
            States:         states,
            Model:          dm,
            Critiques:      critiques,
            Evidence:       evidence,
            Summary:        summary,
            Reconciliation: recOut.Result,
            Decision:       gate.Decision{Status: gate.StatusNeedsHuman, Reasons: []string{recOut.Result.Reason}},
        }, nil
    case reconciliation.StatusReplan:
        dm.Conflicts = append(dm.Conflicts, recOut.Result.ToConflict(topic))
        if err := advance(workflow.StateRejected); err != nil {
            return Result{}, err
        }
        return Result{
            States:         states,
            Model:          dm,
            Critiques:      critiques,
            Evidence:       evidence,
            Summary:        summary,
            Reconciliation: recOut.Result,
            Decision:       gate.Decision{Status: gate.StatusRejected, Reasons: []string{recOut.Result.Reason}},
        }, nil
    }

    finalProposal := recOut.ChangeProposal
    if (req.Proposal.ID != "" || req.Proposal.Title != "") && len(propOut.Proposals) == 1 && len(recOut.Selected) == 1 && recOut.Selected[0].ID == propOut.Proposals[0].ID {
        finalProposal = req.Proposal
    }
    dm.Conflicts = markConflictsResolved(dm.Conflicts)
    dm.ID = finalProposal.ID
    dm.Goal = firstNonEmpty(finalProposal.Title, req.ChangeRequest, topic)

    decOut := r.DecisionStage.Run(stages.DecisionInput{
        Gate:           r.Gate,
        Project:        req.Project,
        Policy:         policy,
        Topic:          topic,
        Summary:        summary,
        Conflicts:      dm.Conflicts,
        ChangeProposal: finalProposal,
        History:        req.History,
    })
    if len(decOut.GovernanceConflicts) > 0 {
        dm.Conflicts = append(dm.Conflicts, decOut.GovernanceConflicts...)
    }

    switch decOut.Decision.Status {
    case gate.StatusNeedsHuman:
        if err := advance(workflow.StateHumanReview); err != nil {
            return Result{}, err
        }
        if err := advance(workflow.StateRejected); err != nil {
            return Result{}, err
        }
    case gate.StatusRejected:
        if err := advance(workflow.StateRejected); err != nil {
            return Result{}, err
        }
    case gate.StatusApproved:
        if err := advance(workflow.StateReleaseCandidate); err != nil {
            return Result{}, err
        }
        if err := advance(workflow.StateApproved); err != nil {
            return Result{}, err
        }
    default:
        return Result{}, fmt.Errorf("unknown gate status %q", decOut.Decision.Status)
    }

    return Result{
        States:              states,
        Model:               dm,
        Critiques:           critiques,
        Evidence:            evidence,
        Summary:             summary,
        Reconciliation:      recOut.Result,
        Decision:            decOut.Decision,
        GovernanceCases:     decOut.Cases,
        GovernanceConflicts: decOut.GovernanceConflicts,
    }, nil
}

func markConflictsResolved(conflicts []model.Conflict) []model.Conflict {
    resolved := make([]model.Conflict, 0, len(conflicts))
    for _, conflict := range conflicts {
        conflict.NeedsHuman = false
        conflict.Unresolved = false
        resolved = append(resolved, conflict)
    }
    return resolved
}

func firstNonEmpty(values ...string) string {
    for _, value := range values {
        if value != "" {
            return value
        }
    }
    return ""
}
