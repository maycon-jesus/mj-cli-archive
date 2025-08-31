package api

import "github.com/maycon-jesus/mj-cli/pkg/automator/utils"

// StepRun represents a single execution attempt of a step.
// It provides execution state tracking for individual step runs.
type StepRun struct {
	ExecutableBase
}

// newStepRun creates a new StepRun with default values
func newStepRun() *StepRun {
	return &StepRun{
		ExecutableBase: ExecutableBase{
			Status: STATUS_PENDING,
			Logger: newLogger(),
		},
	}
}

// ScenarioRun represents the execution state of a scenario.
// It manages step queues, execution history, and variable state during scenario execution.
type ScenarioRun struct {
	ExecutableBase
	variableManager

	// StepsToRun contains steps waiting to be executed (FIFO queue)
	StepsToRun []*Step `json:"stepsToRun,omitempty"`

	// StepsRunned contains steps that have been executed (FILO stack)
	StepsRunned []*Step `json:"stepsRunned,omitempty"`
}

// newScenarioRun creates a new ScenarioRun with default values
func newScenarioRun() *ScenarioRun {
	return &ScenarioRun{
		ExecutableBase:  NewExecutableBase(),
		variableManager: newVariableManager(),
		StepsToRun:      make([]*Step, 0),
		StepsRunned:     make([]*Step, 0),
	}
}

// hasStepsToRun returns true if there are steps waiting to be executed
func (s *ScenarioRun) hasStepsToRun() bool {
	return len(s.StepsToRun) > 0
}

// popStepToRun removes and returns the next step from the execution queue
func (s *ScenarioRun) popStepToRun() *Step {
	if !s.hasStepsToRun() {
		return nil
	}
	step := s.StepsToRun[0]
	s.StepsToRun = s.StepsToRun[1:len(s.StepsToRun)]
	s.addStepToRunned(step)
	return step
}

// addStepToRun adds a step to the front of the execution queue
func (s *ScenarioRun) addStepToRun(step *Step) {
	s.StepsToRun = append([]*Step{step}, s.StepsToRun...)
}

// addStepsToNextRun adds multiple steps to the front of the execution queue in reverse order
func (s *ScenarioRun) addStepsToNextRun(steps []*Step) {
	for i := len(steps) - 1; i >= 0; i-- {
		s.addStepToRun(steps[i])
	}
}

// addStepToRunned adds a step to the executed steps history
func (s *ScenarioRun) addStepToRunned(step *Step) {
	s.StepsRunned = append(s.StepsRunned, step)
}

// rollback moves the most recently executed step back to the execution queue
func (s *ScenarioRun) rollback() {
	step := s.StepsRunned[len(s.StepsRunned)-1]
	s.StepsRunned = s.StepsRunned[:len(s.StepsRunned)-1]
	s.addStepToRun(step)
	s.restoreVariablesSnapshot()
}

// initData initializes the scenario run with data from the parent scenario
func (run *ScenarioRun) initData(s *Scenario) error {
	// copy variables
	for k, v := range s.Variables {
		run.Variables[k] = v
	}
	run.saveVariablesSnapshot()

	if len(s.Steps) > 0 {
		steps := make([]*Step, len(s.Steps))
		err := utils.DeepCloneSlice(s.Steps, &steps)
		if err != nil {
			return err
		}
		run.StepsToRun = append(run.StepsToRun, steps...)
	}

	return nil
}

// WorkflowRun represents the execution state of a workflow.
// It manages scenario queues, execution history, and variable state during workflow execution.
type WorkflowRun struct {
	ExecutableBase
	variableManager

	// ScenariosToRun contains scenarios waiting to be executed
	ScenariosToRun []*Scenario `json:"scenariosToRun"`

	// ScenariosRunned contains scenarios that have been executed
	ScenariosRunned []*Scenario `json:"scenariosRunned"`

	// variablesSnapshot stores a backup of variables for rollback operations
	variablesSnapshot map[string]string `json:"-"`
}

// NewWorkflowRun creates a new WorkflowRun with default values
func NewWorkflowRun() *WorkflowRun {
	return &WorkflowRun{
		ExecutableBase:    NewExecutableBase(),
		variableManager:   newVariableManager(),
		ScenariosToRun:    make([]*Scenario, 0),
		ScenariosRunned:   make([]*Scenario, 0),
		variablesSnapshot: make(map[string]string),
	}
}

// initData initializes the workflow run with data from the parent workflow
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

// hasScenariosToRun returns true if there are scenarios waiting to be executed
func (w *WorkflowRun) hasScenariosToRun() bool {
	return len(w.ScenariosToRun) > 0
}

// addScenarioToRun adds a scenario to the front of the execution queue
func (w *WorkflowRun) addScenarioToRun(scenario *Scenario) {
	w.ScenariosToRun = append([]*Scenario{scenario}, w.ScenariosToRun...)
}

// addScenariosToRun adds multiple scenarios to the execution queue
func (w *WorkflowRun) addScenariosToRun(scenarios []*Scenario) {
	w.ScenariosToRun = append(w.ScenariosToRun, scenarios...)
}

// popScenarioToRun removes and returns the next scenario from the execution queue
func (s *WorkflowRun) popScenarioToRun() *Scenario {
	if !s.hasScenariosToRun() {
		return nil
	}
	scenario := s.ScenariosToRun[0]
	s.ScenariosToRun = s.ScenariosToRun[1:len(s.ScenariosToRun)]
	s.addScenarioToRunned(scenario)
	return scenario
}

// rollback moves the most recently executed scenario back to the execution queue
func (w *WorkflowRun) rollback() {
	scenario := w.ScenariosRunned[len(w.ScenariosRunned)-1]
	w.addScenarioToRun(scenario)
	w.restoreVariablesSnapshot()
}

// addScenarioToRunned adds a scenario to the executed scenarios history
func (w *WorkflowRun) addScenarioToRunned(scenario *Scenario) {
	w.ScenariosRunned = append(w.ScenariosRunned, scenario)
}