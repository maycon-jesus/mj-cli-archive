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
		Execute: func(ctx api.ContextInterface) ([]string, error) {
			logger := ctx.GetStep().GetLogger()
			logger.AddLog("Executing print step", "info")
			var data printStepData
			if err := json.Unmarshal(ctx.GetStep().GetData(), &data); err != nil {
				return nil, err
			}

			data.Message = utils.ReplaceVariables(data.Message, ctx.GetVariables())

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
	}
}
