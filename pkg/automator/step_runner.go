package automator

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
	"github.com/maycon-jesus/mj-cli/pkg/automator/runners"
)

func RegisterDefaultRunners(w *api.Workflow) {
	if w.Runners == nil {
		w.Runners = make(map[string]api.StepRunnerFactory)
	}

	for _, f := range runners.DefaultRunners() {
		w.Runners[f.Type] = f
	}
}
