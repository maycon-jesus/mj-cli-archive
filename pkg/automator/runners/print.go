package runners

import (
	"encoding/json"
	"fmt"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

type printStepData struct {
	Message string `json:"message"`
}

// PrintRunner implements the StepRunner interface for print steps
type PrintRunner struct{}

// GetType returns the step type this runner handles
func (pr *PrintRunner) GetType() string {
	return "print"
}

// Execute executes a print step
func (pr *PrintRunner) Execute(context api.VariableAccessor, step api.StepAccessor) ([]string, error) {
	logger := step.GetLogger()
	logger.Info("Executing print step")

	var data printStepData
	if err := json.Unmarshal(step.GetData(), &data); err != nil {
		return nil, err
	}

	data.Message = utils.ReplaceVariables(data.Message, context.GetVariables())

	fmt.Println(data.Message)
	logger.Info("Print step executed successfully")
	return nil, nil
}

// NewPrintRunner creates a new print runner
func NewPrintRunner() api.StepRunner {
	return &PrintRunner{}
}

// DefaultRunners returns all available step runners
func DefaultRunners() []api.StepRunner {
	return []api.StepRunner{
		NewPrintRunner(),
		NewWaitRunner(),
		NewRequestRunner(),
		NewConditionRunner(),
	}
}
