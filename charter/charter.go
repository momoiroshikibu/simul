package charter

// Charter captures the intent and operating constraints for a simul feature or system.
type Charter struct {
	Name               string
	Purpose            string
	Goals              []string
	NonGoals           []string
	AcceptanceCriteria []string
	Constraints        []string
	HumanInterventions []string
}
