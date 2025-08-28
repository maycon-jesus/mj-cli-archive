package api

import (
	"encoding/json"
	"fmt"
)

type Workflow struct {
	Executable[WorkflowRun]
	Variables map[string]string
	Scenarios []*Scenario
	Blocks    map[string][]Step

	// Internal state for execution
	Runners map[string]StepRunnerFactory
}

func (w *Workflow) Execute() {
	w.Start()
	wRun, err := w.newRun()
	if err != nil {
		w.Finish(false, err)
		return
	}
	wRun.Start()

	for wRun.hasScenariosToRun() {
		scenario := wRun.popScenarioToRun()
		if scenario == nil {
			break
		}
		err := w.executeScenario(scenario)
		if err != nil {
			wRun.Finish(false, err)
			w.Finish(false, err)
			return
		}
	}

	wRun.Finish(true, nil)
	w.Finish(true, nil)
	// done := make(chan bool, 1)

	// go func() {
	// 	defer close(done)
	// 	wRun.SetStatusRunning()
	// 	err := w.executeWorkflow(wRun)
	// 	if err != nil {
	// 		wRun.SetStatusFailed(err)
	// 	} else {
	// 		wRun.SetStatusSuccess()
	// 	}
	// 	done <- true
	// }()

	// select {
	// case <-w.Timeout():
	// 	wRun.SetStatusFailed(fmt.Errorf("workflow timed out"))
	// case <-done:
	// 	// executeWorkflow has finished, status is set inside it.
	// }

	// if wRun.GetStatus() == api.STATUS_SUCCESS {
	// 	w.SetStatusSuccess()
	// } else {
	// 	if w.GetRetryCount() < w.GetMaxRetries() {
	// 		time.Sleep(time.Duration(w.GetRetryInterval()) * time.Second)
	// 		w.Execute()
	// 	} else {
	// 		w.SetStatusFailed(fmt.Errorf("retries limit reached for workflow"))
	// 	}
	// }
}

func (w *Workflow) executeScenario(scenario *Scenario) error {
	scenario.Start()

	sRun, err := scenario.NewRun()
	if err != nil {
		scenario.Finish(false, err)
		return err
	}
	sRun.Start()

	for sRun.hasStepsToRun() {
		step := sRun.popStepToRun()
		if step == nil {
			break
		}
		err := w.executeStep(step)
		if err != nil {
			sRun.Finish(false, err)
			scenario.Finish(false, err)
			return err
		}
	}

	sRun.Finish(true, nil)
	scenario.Finish(true, nil)
	return nil
}

func (w *Workflow) executeStep(step *Step) error {
	step.Start()
	stepRun := step.NewRun()
	stepRun.Start()

	runner, ok := w.Runners[step.Type]
	if !ok {
		err := fmt.Errorf("no runner found for step type: %s", step.Type)
		stepRun.Finish(false, err)
		step.Finish(false, err)
	}
	_, err := runner.Execute(w, step)
	if err != nil {
		stepRun.Finish(false, err)
		step.Finish(false, err)
	}

	stepRun.Finish(true, nil)
	step.Finish(true, nil)
	return nil
}

func (w *Workflow) newRun() (*WorkflowRun, error) {
	w.IncrementRetryCount()
	run := NewWorkflowRun()
	err := run.initData(w)
	if err != nil {
		return nil, err
	}
	w.AddRun(run)
	return run, nil
}

func (w *Workflow) RegisterStepRunner(factory StepRunnerFactory) {
	if w.Runners == nil {
		w.Runners = make(map[string]StepRunnerFactory)
	}
	w.Runners[factory.Type] = factory
}

func NewWorkflow() *Workflow {
	w := &Workflow{
		Executable: NewExecutable[WorkflowRun](),
		Variables:  make(map[string]string),
		Scenarios:  make([]*Scenario, 0),
		Blocks:     make(map[string][]Step),
		Runners:    make(map[string]StepRunnerFactory),
	}
	return w
}

func (w *Workflow) ReadFromJson(data []byte) error {
	err := json.Unmarshal(data, w)
	if err != nil {
		return err
	}
	w.setup()
	return nil
}

func (w *Workflow) setup() {
	w.setupExecutable()

	if w.Variables == nil {
		w.Variables = make(map[string]string)
	}
	if w.Scenarios == nil {
		w.Scenarios = make([]*Scenario, 0)
	}
	if w.Blocks == nil {
		w.Blocks = make(map[string][]Step)
	}
	if w.Runners == nil {
		w.Runners = make(map[string]StepRunnerFactory)
	}

	for _, scenario := range w.Scenarios {
		scenario.setup()
	}
	for _, steps := range w.Blocks {
		for _, step := range steps {
			step.setup()
		}
	}
}

// REMOVE THIS FUNCTIONS IF NOT USED

func (w *Workflow) GetVariable(name string) (string, bool) {
	value, exists := w.Variables[name]
	return value, exists
}

func (w *Workflow) SetVariable(name, value string) {
	w.Variables[name] = value
}

func (w *Workflow) GetVariables() map[string]string {
	return w.Variables
}

func (w *Workflow) SetVariables(variables map[string]string) {
	w.Variables = variables
}
