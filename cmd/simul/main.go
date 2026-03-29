package main

import (
	"fmt"

	"simul/workflow"
)

func main() {
	wf := workflow.New()
	fmt.Printf("simul workflow state: %s\n", wf.State())
}
