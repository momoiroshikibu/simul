# QUALITY_PROGRESS

TDD target:
- split acceptance into structural / process / behavioral layers
- keep stage wiring stable
- make default foundation suite an explicit composition of those layers

Sub-split:
- `acceptance/suite.go`
- `acceptance/structural.go`
- `acceptance/process.go`
- `acceptance/behavioral.go`
- `acceptance/defaults.go`

Test command:
`go test ./acceptance ./stages ./selfhost ./governance ./gate ./reconciliation ./conflict ./workflow ./model ./agent`
