package automator

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/models"
)

func NewWorkflow() *models.Workflow {
	workflow := api.CreateWorkflow()

	RegisterDefaultRunners(workflow)

	return workflow
}
