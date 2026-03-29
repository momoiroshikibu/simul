package conflict

import (
    "testing"

    "simul/model"
)

func TestSmartMapperDetectsCompetingProposalPositions(t *testing.T) {
    conflicts := SmartMapper{}.Map(model.DesignModel{
        Proposals: []model.Proposal{
            {ID: "p1", Discipline: "architecture", Topic: "csv export", Claims: []model.Claim{{Dimension: model.DimensionAPI, Position: "sync_download", Stance: model.StanceSupport}}},
            {ID: "p2", Discipline: "sre", Topic: "csv export", Claims: []model.Claim{{Dimension: model.DimensionAPI, Position: "async_job", Stance: model.StanceSupport}}},
        },
    })
    if len(conflicts) != 1 || !conflicts[0].NeedsHuman || !conflicts[0].Unresolved || len(conflicts[0].Options) != 2 {
        t.Fatalf("unexpected conflicts: %+v", conflicts)
    }
}

func TestSmartMapperDetectsProposalVsCritiqueContradiction(t *testing.T) {
    conflicts := SmartMapper{}.Map(model.DesignModel{
        Proposals: []model.Proposal{
            {ID: "p1", Discipline: "architecture", Topic: "csv export", Claims: []model.Claim{{Dimension: model.DimensionSecurity, Position: "signed_url", Stance: model.StanceSupport}}},
        },
        Critiques: []model.Critique{
            {ID: "c1", Discipline: "critic", Topic: "csv export", Severity: model.SeverityCritical, Findings: []model.Finding{{Code: "url_leak", Severity: model.SeverityCritical, Dimension: model.DimensionSecurity, Position: "signed_url", Message: "signed URLs may leak into logs"}}},
        },
    })
    if len(conflicts) != 1 || conflicts[0].Severity != model.SeverityCritical || len(conflicts[0].Options[0].ChallengingDisciplines) == 0 {
        t.Fatalf("unexpected conflicts: %+v", conflicts)
    }
}

func TestSmartMapperEscalatesStandaloneHumanFinding(t *testing.T) {
    conflicts := SmartMapper{}.Map(model.DesignModel{
        Critiques: []model.Critique{
            {ID: "c1", Discipline: "critic", Topic: "csv export", Findings: []model.Finding{{Code: "privacy_review", Severity: model.SeverityWarning, Dimension: model.DimensionCompliance, Message: "privacy review required", NeedsHuman: true}}},
        },
    })
    if len(conflicts) != 1 || conflicts[0].Dimension != model.DimensionCompliance || len(conflicts[0].Options) == 0 {
        t.Fatalf("unexpected conflicts: %+v", conflicts)
    }
}
