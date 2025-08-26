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

func createPrintRunner() api.StepRunnerFactory {
	return api.StepRunnerFactory{
		Type: "print",
		Execute: func(w api.WorkflowInterface, step api.StepInterface) ([]string, error) {
			logger := step.GetLogger()
			logger.AddLog("Executing print step", "info")
			var data printStepData
			if err := json.Unmarshal(step.GetData(), &data); err != nil {
				return nil, err
			}

			data.Message = utils.ReplaceVariables(data.Message, w.GetVariables())

			fmt.Println(data.Message)
			logger.AddLog("Print step executed successfully", "info")
			return nil, nil
		},
	}
}

func DefaultRunners() []api.StepRunnerFactory {
	return []api.StepRunnerFactory{
		createPrintRunner(),
		createWaitRunner(),
		createRequestRunner(),
		createConditionRunner(),
	}
}
