package model

type Severity string

const (
    SeverityInfo     Severity = "info"
    SeverityWarning  Severity = "warning"
    SeverityCritical Severity = "critical"
)

type Dimension string

const (
    DimensionAPI           Dimension = "api"
    DimensionCorrectness   Dimension = "correctness"
    DimensionSecurity      Dimension = "security"
    DimensionSafety        Dimension = "safety"
    DimensionCompliance    Dimension = "compliance"
    DimensionMigration     Dimension = "migration"
    DimensionObservability Dimension = "observability"
    DimensionPerformance   Dimension = "performance"
    DimensionUX            Dimension = "ux"
    DimensionWorkflow      Dimension = "workflow"
    DimensionScope         Dimension = "scope"
)

type Stance string

const (
    StanceSupport  Stance = "support"
    StancePrefer   Stance = "prefer"
    StanceOppose   Stance = "oppose"
    StanceQuestion Stance = "question"
)

type Claim struct {
    Dimension Dimension
    Position  string
    Stance    Stance
    Reason    string
}

type Finding struct {
    Code           string
    Severity       Severity
    Dimension      Dimension
    Position       string
    Message        string
    Recommendation string
    NeedsHuman     bool
}

type Proposal struct {
    ID          string
    Discipline  string
    Topic       string
    Summary     string
    Changes     []string
    Assumptions []string
    Claims      []Claim
}

type Critique struct {
    ID             string
    SourceProposal string
    Discipline     string
    Topic          string
    Severity       Severity
    Summary        string
    Concerns       []string
    NeedsHuman     bool
    Findings       []Finding
}

type ConflictOption struct {
    Position               string
    SupportingDisciplines  []string
    ChallengingDisciplines []string
}

type Conflict struct {
    ID            string
    Topic         string
    Dimension     Dimension
    Severity      Severity
    Summary       string
    ProposalIDs   []string
    CritiqueIDs   []string
    Positions     []string
    Options       []ConflictOption
    NeedsHuman    bool
    Unresolved    bool
    DecisionScope string
}

func (c Conflict) RequiresHuman() bool { return c.NeedsHuman }

type Evidence struct {
    Source   string
    Code     string
    Pattern  string
    Passed   bool
    Severity Severity
    Summary  string
}

type DesignModel struct {
    ID            string
    Goal          string
    Scope         []string
    Constraints   []string
    OpenQuestions []string
    Proposals     []Proposal
    Critiques     []Critique
    Conflicts     []Conflict
    Evidence      []Evidence
}
