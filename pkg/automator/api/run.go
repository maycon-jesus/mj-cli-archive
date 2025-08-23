package api

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

type StepRun struct {
	ExecutableBase
}

func newStepRun() *StepRun {
	return &StepRun{
		ExecutableBase: ExecutableBase{
			Status: STATUS_PENDING,
			// Logger: NewLogger(),
		},
	}
}

type WorkflowRun struct {
	ExecutableBase
	Variables   map[string]string `json:"variables,omitempty"`
	StepsToRun  []*Step           `json:"stepsToRun,omitempty"`
	StepsRunned []*Step           `json:"stepsRunned,omitempty"`
}

func NewWorkflowRun() *WorkflowRun {
	return &WorkflowRun{
		ExecutableBase: ExecutableBase{
			Status: STATUS_PENDING,
			Logger: NewLogger(),
		},
		Variables:   make(map[string]string),
		StepsToRun:  make([]*Step, 0),
		StepsRunned: make([]*Step, 0),
	}
}

func (w *WorkflowRun) GetStepsToRun() []*Step {
	return w.StepsToRun
}

func (w *WorkflowRun) GetStepsRunned() []*Step {
	return w.StepsRunned
}

func (w *WorkflowRun) AddStepToRunStack(step *Step) {
	w.StepsToRun = append(w.StepsToRun, step)
}

func (w *WorkflowRun) AddStepsToRun(steps []Step) {
	for i := len(steps) - 1; i >= 0; i-- {
		step := new(Step)
		utils.DeepClone(steps[i], step)
		step.SetStatusPending()
		step.SetLogger(NewLogger())
		w.AddStepToRunStack(step)
	}
}

func (w *WorkflowRun) GetNextStepToRun() *Step {
	if len(w.StepsToRun) == 0 {
		return nil
	}
	step := w.StepsToRun[len(w.StepsToRun)-1]
	w.StepsToRun = w.StepsToRun[:len(w.StepsToRun)-1]
	w.StepsRunned = append(w.StepsRunned, step)
	return step
}

func (w *WorkflowRun) AddStepRunned(step *Step) {
	w.StepsRunned = append(w.StepsRunned, step)
}

func (w *WorkflowRun) SetVariables(variables map[string]string) {
	for k, v := range variables {
		w.Variables[k] = v
	}
}

func (w *WorkflowRun) GetVariable(name string) (string, bool) {
	val, ok := w.Variables[name]
	return val, ok
}

func (w *WorkflowRun) GetVariables() map[string]string {
	return w.Variables
}

func (w *WorkflowRun) SetVariable(name, value string) {
	w.Variables[name] = value
}

type StepRunner func(workflow WorkflowInterface, step StepInterface) ([]string, error)

type StepRunnerFactory struct {
	Type    string
	Execute StepRunner
}
