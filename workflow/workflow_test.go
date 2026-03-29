package workflow

import "testing"

func TestWorkflowTransitions(t *testing.T) {
    wf := New()
    for _, next := range []State{StateFramed, StateConcurrentDesign, StateAPIFrozen, StateParallelImplementation, StateIntegratedEvaluation, StateReleaseCandidate, StateApproved} {
        if err := wf.Transition(next); err != nil {
            t.Fatalf("transition to %s failed: %v", next, err)
        }
    }
}

func TestWorkflowHumanReviewTransition(t *testing.T) {
    wf := New()
    for _, next := range []State{StateFramed, StateConcurrentDesign, StateAPIFrozen, StateParallelImplementation, StateIntegratedEvaluation, StateHumanReview, StateRejected} {
        if err := wf.Transition(next); err != nil {
            t.Fatalf("transition to %s failed: %v", next, err)
        }
    }
}
