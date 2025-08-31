package api

// StepRunner defines a function that executes a workflow step.
// It takes a workflow context and step configuration, returning block names and any error.
type StepRunner func(workflow WorkflowInterface, step StepInterface) ([]string, error)

// StepRunnerFactory provides metadata and execution function for a step type.
// It associates a step type identifier with its corresponding runner implementation.
type StepRunnerFactory struct {
	// Type identifies the step type this factory handles
	Type string

	// Execute is the function that performs the step execution
	Execute StepRunner
}