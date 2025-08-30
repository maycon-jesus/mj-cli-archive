package api

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

type WorkflowRun struct {
	ExecutableBase
	workflowVariables
	ScenariosToRun    []*Scenario       `json:"scenariosToRun"`
	ScenariosRunned   []*Scenario       `json:"scenariosRunned"`
	variablesSnapshot map[string]string `json:"-"`
}

func NewWorkflowRun() *WorkflowRun {
	return &WorkflowRun{
		ExecutableBase:    NewExecutableBase(),
		workflowVariables: newWorkflowVariables(),
		ScenariosToRun:    make([]*Scenario, 0),
		ScenariosRunned:   make([]*Scenario, 0),
		variablesSnapshot: make(map[string]string),
	}
}

func (w *WorkflowRun) initData(wf *Workflow) error {
	// copy variables
	for k, v := range wf.Variables {
		w.Variables[k] = v
	}
	w.saveVariablesSnapshot()

	// copy scenarios
	if len(wf.Scenarios) > 0 {
		scenarios := make([]*Scenario, 0)
		err := utils.DeepCloneSlice(wf.Scenarios, &scenarios)
		if err != nil {
			return err
		}
		w.addScenariosToRun(scenarios)
	}

	return nil
}

func (w *WorkflowRun) hasScenariosToRun() bool {
	return len(w.ScenariosToRun) > 0
}

func (w *WorkflowRun) addScenarioToRun(scenario *Scenario) {
	w.ScenariosToRun = append([]*Scenario{scenario}, w.ScenariosToRun...)
}

func (w *WorkflowRun) addScenariosToRun(scenarios []*Scenario) {
	w.ScenariosToRun = append(w.ScenariosToRun, scenarios...)
}

func (s *WorkflowRun) popScenarioToRun() *Scenario {
	if !s.hasScenariosToRun() {
		return nil
	}
	step := s.ScenariosToRun[0]
	s.ScenariosToRun = s.ScenariosToRun[1:len(s.ScenariosToRun)]
	s.addScenarioToRunned(step)
	return step
}

func (w *WorkflowRun) rollback() {
	scenario := w.ScenariosRunned[len(w.ScenariosRunned)-1]
	w.addScenarioToRun(scenario)
	w.restoreVariablesSnapshot()
}

func (w *WorkflowRun) addScenarioToRunned(scenario *Scenario) {
	w.ScenariosRunned = append(w.ScenariosRunned, scenario)
}
