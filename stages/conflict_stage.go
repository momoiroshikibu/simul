package stages

import (
    "simul/conflict"
    "simul/model"
)

type ConflictStage struct {
    Mapper conflict.Mapper
}

func (s ConflictStage) Run(m model.DesignModel) []model.Conflict {
    mapper := s.Mapper
    if mapper == nil {
        mapper = conflict.SmartMapper{}
    }
    return mapper.Map(m)
}
