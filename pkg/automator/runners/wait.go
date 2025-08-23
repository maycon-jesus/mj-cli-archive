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

func createWaitRunner() api.StepRunnerFactory {
	return api.StepRunnerFactory{
		Type: "wait",
		Execute: func(w api.WorkflowInterface, step api.StepInterface) ([]string, error) {
			var data waitStepData
			if err := json.Unmarshal(step.GetData(), &data); err != nil {
				return nil, err
			}

			data.Duration = utils.ReplaceVariables(data.Duration, w.GetVariables())
			duration, err := strconv.Atoi(data.Duration)
			if err != nil {
				return nil, err
			}

			time.Sleep(time.Duration(duration) * time.Second) // Simulate a wait
			return nil, nil
		},
	}
}
