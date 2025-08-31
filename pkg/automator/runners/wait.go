package runners

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

type waitStepData struct {
	Duration string `json:"duration"`
}

// WaitRunner implements the StepRunner interface for wait steps
type WaitRunner struct{}

// GetType returns the step type this runner handles
func (wr *WaitRunner) GetType() string {
	return "wait"
}

// Execute executes a wait step
func (wr *WaitRunner) Execute(context api.VariableAccessor, step api.StepAccessor) ([]string, error) {
	var data waitStepData
	if err := json.Unmarshal(step.GetData(), &data); err != nil {
		return nil, err
	}

	data.Duration = utils.ReplaceVariables(data.Duration, context.GetVariables())
	duration, err := strconv.Atoi(data.Duration)
	if err != nil {
		return nil, err
	}

	time.Sleep(time.Duration(duration) * time.Second) // Simulate a wait
	return nil, nil
}

// NewWaitRunner creates a new wait runner
func NewWaitRunner() api.StepRunner {
	return &WaitRunner{}
}
