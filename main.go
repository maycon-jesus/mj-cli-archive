package main

import (
	"encoding/json"
	"os"

	"github.com/maycon-jesus/mj-cli/pkg/automator"
)

func main() {
	// Create workflow with defaults (includes default runners)
	workflow := automator.NewWorkflow()
	workflowFile, _ := os.ReadFile("test.json")
	json.Unmarshal(workflowFile, &workflow)
	// Optionally override or register additional runners here
	workflow.Execute()

}
