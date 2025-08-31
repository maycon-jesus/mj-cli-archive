package automator

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/models"
	"github.com/maycon-jesus/mj-cli/pkg/automator/runners"
)

func RegisterDefaultRunners(w *models.Workflow) {
	for _, runner := range runners.DefaultRunners() {
		w.RegisterStepRunner(runner)
	}
}
