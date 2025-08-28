package api

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

type WorkflowRun struct {
	ExecutableBase
	Variables       map[string]string `json:"variables"`
	ScenariosToRun  []*Scenario       `json:"scenariosToRun"`
	ScenariosRunned []*Scenario       `json:"scenariosRunned"`
}

func NewWorkflowRun() *WorkflowRun {
	return &WorkflowRun{
		ExecutableBase:  NewExecutableBase(),
		Variables:       make(map[string]string),
		ScenariosToRun:  make([]*Scenario, 0),
		ScenariosRunned: make([]*Scenario, 0),
	}
}

func (w *WorkflowRun) initData(wf *Workflow) error {
	// copy variables
	for k, v := range wf.Variables {
		w.Variables[k] = v
	}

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
	w.ScenariosToRun = append(w.ScenariosToRun, scenario)
}

func (w *WorkflowRun) addScenariosToRun(scenarios []*Scenario) {
	for i := len(scenarios) - 1; i >= 0; i-- {
		w.addScenarioToRun(scenarios[i])
	}
}

func (w *WorkflowRun) popScenarioToRun() *Scenario {
	if !w.hasScenariosToRun() {
		return nil
	}
	scenario := w.ScenariosToRun[len(w.ScenariosToRun)-1]
	w.ScenariosToRun = w.ScenariosToRun[:len(w.ScenariosToRun)-1]
	return scenario
}

func (w *WorkflowRun) getNextScenarioToRun() *Scenario {
	scenario := w.popScenarioToRun()
	if scenario == nil {
		return nil
	}
	return scenario
}

func (w *WorkflowRun) addScenarioToRunned(scenario *Scenario) {
	w.ScenariosRunned = append(w.ScenariosRunned, scenario)
}

// func (w *WorkflowRun) GetScenariosToRun() []*Scenario {
// 	return w.ScenariosToRun
// }

// func (w *WorkflowRun) GetScenariosRunned() []*Scenario {
// 	return w.ScenariosRunned
// }

// func (w *WorkflowRun) AddScenarioToRun(scenario *Scenario) {
// 	w.ScenariosToRun = append(w.ScenariosToRun, scenario)
// }

// func (w *WorkflowRun) AddScenariosToRun(scenarios []Scenario) {
// 	for i := len(scenarios) - 1; i >= 0; i-- {
// 		scenario := new(Scenario)
// 		utils.DeepClone(scenarios[i], scenario)
// 		scenario.SetStatusPending()
// 		scenario.SetLogger(newLogger())
// 		w.AddScenarioToRun(scenario)
// 	}
// }

// func (w *WorkflowRun) GetNextScenarioToRun() *Scenario {
// 	if len(w.ScenariosToRun) == 0 {
// 		return nil
// 	}
// 	scenario := w.ScenariosToRun[len(w.ScenariosToRun)-1]
// 	w.ScenariosToRun = w.ScenariosToRun[:len(w.ScenariosToRun)-1]

// 	if len(w.ScenariosRunned) == 0 {
// 		w.ScenariosRunned = append(w.ScenariosRunned, scenario)
// 	} else if w.ScenariosRunned[len(w.ScenariosRunned)-1] != scenario {
// 		w.ScenariosRunned = append(w.ScenariosRunned, scenario)
// 	}
// 	return scenario
// }

// func (w *WorkflowRun) SetVariables(variables map[string]string) {
// 	for k, v := range variables {
// 		w.Variables[k] = v
// 	}
// }

// func (w *WorkflowRun) GetVariable(name string) (string, bool) {
// 	val, ok := w.Variables[name]
// 	return val, ok
// }

// func (w *WorkflowRun) GetVariables() map[string]string {
// 	return w.Variables
// }

// func (w *WorkflowRun) SetVariable(name, value string) {
// 	w.Variables[name] = value
// }
