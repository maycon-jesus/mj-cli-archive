package automator

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
)

func NewWorkflow() *api.Workflow {
	var workflow api.Workflow

	RegisterDefaultRunners(&workflow)

	return &workflow
}
