package acceptance

func DefaultFoundationSuite() Suite {
    return composeSuites(
        StructuralSuite(),
        ProcessSuite(),
        BehavioralSuite(),
    )
}
