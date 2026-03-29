package workflow

import "fmt"

type State string

const (
    StateProposed               State = "proposed"
    StateFramed                 State = "framed"
    StateConcurrentDesign       State = "concurrent_design"
    StateAPIFrozen              State = "api_frozen"
    StateParallelImplementation State = "parallel_implementation"
    StateIntegratedEvaluation   State = "integrated_evaluation"
    StateHumanReview            State = "human_review"
    StateReleaseCandidate       State = "release_candidate"
    StateApproved               State = "approved"
    StateRejected               State = "rejected"
)

type Engine struct {
    state State
}

func New() Engine {
    return Engine{state: StateProposed}
}

func (e Engine) State() State {
    return e.state
}

func (e *Engine) Transition(next State) error {
    if !allowed(e.state, next) {
        return fmt.Errorf("invalid transition: %s -> %s", e.state, next)
    }
    e.state = next
    return nil
}

func allowed(from, to State) bool {
    switch from {
    case StateProposed:
        return to == StateFramed || to == StateRejected
    case StateFramed:
        return to == StateConcurrentDesign || to == StateRejected
    case StateConcurrentDesign:
        return to == StateAPIFrozen || to == StateRejected
    case StateAPIFrozen:
        return to == StateParallelImplementation || to == StateRejected
    case StateParallelImplementation:
        return to == StateIntegratedEvaluation || to == StateRejected
    case StateIntegratedEvaluation:
        return to == StateHumanReview || to == StateReleaseCandidate || to == StateRejected
    case StateHumanReview:
        return to == StateReleaseCandidate || to == StateRejected
    case StateReleaseCandidate:
        return to == StateApproved || to == StateRejected
    case StateApproved, StateRejected:
        return false
    default:
        return false
    }
}
