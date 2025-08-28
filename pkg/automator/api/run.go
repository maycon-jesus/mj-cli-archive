package api

type StepRunner func(workflow WorkflowInterface, step StepInterface) ([]string, error)

type StepRunnerFactory struct {
	Type    string
	Execute StepRunner
}
