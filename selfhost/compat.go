package selfhost

import (
    "simul/model"
    "simul/reconciliation"
    "simul/stages"
)

func dropReasonsEvidence(result reconciliation.Result) []model.Evidence {
    return stages.DropReasonsEvidence(result)
}
