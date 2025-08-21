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
		Execute: func(ctx *api.Context) ([]string, error) {
			ctx.Logger.AddLog("Starting wait step", "info")
			var data waitStepData
			if err := json.Unmarshal(ctx.Step.Data, &data); err != nil {
				return nil, err
			}

			data.Duration = utils.ReplaceVariables(data.Duration, ctx.Variables)
			duration, err := strconv.Atoi(data.Duration)
			if err != nil {
				return nil, err
			}

			time.Sleep(time.Duration(duration) * time.Second) // Simulate a wait
			ctx.Logger.AddLog("Wait step completed", "info")
			return nil, nil
		},
	}
}
