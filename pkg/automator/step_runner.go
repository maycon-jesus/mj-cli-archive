package automator

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
	"github.com/maycon-jesus/mj-cli/pkg/automator/runners"
)

func RegisterDefaultRunners(w *Workflow) {
	if w.runners == nil {
		w.runners = make(map[string]api.StepRunnerFactory)
	}

	for _, f := range runners.DefaultRunners() {
		w.runners[f.Type] = f
	}
}

// RegisterStepRunner registers a factory for a runner using the API types.
func (w *Workflow) RegisterStepRunner(factory api.StepRunnerFactory) {
	if w.runners == nil {
		w.runners = make(map[string]api.StepRunnerFactory)
	}
	w.runners[factory.Type] = factory
}
