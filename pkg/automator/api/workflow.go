package api

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

type Workflow struct {
	Executable[WorkflowRun]
	ExecutableSoftFail
	Variables map[string]string  `json:"variables"`
	Scenarios []*Scenario        `json:"scenarios"`
	Blocks    map[string][]*Step `json:"blocks"`

	// Internal state for execution
	Runners map[string]StepRunnerFactory `json:"-"`
}

func (w *Workflow) Execute() {
	for {
		w.Start()
		wRun, err := w.newRun()
		if err != nil {
			if w.GetRetryCount() < w.GetMaxRetries() {
				time.Sleep(time.Duration(w.GetRetryInterval()) * time.Second)
				continue
			} else {
				w.Finish(false, err)
				if w.GetSoftFail() {
					// Log the error but continue execution (though this is the top level)
					if w.GetLogger() != nil {
						w.GetLogger().AddLog("Workflow failed but continuing due to softfail: "+err.Error(), "warning")
					}
					return
				}
				return
			}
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
				if w.GetRetryCount() < w.GetMaxRetries() {
					time.Sleep(time.Duration(w.GetRetryInterval()) * time.Second)
					break // break inner loop to retry workflow
				} else {
					w.Finish(false, err)
					if w.GetSoftFail() {
						// Log the error but continue execution (though this is the top level)
						if w.GetLogger() != nil {
							w.GetLogger().AddLog("Workflow failed but continuing due to softfail: "+err.Error(), "warning")
						}
						return
					}
					return
				}
			}
		}

		wRun.Finish(true, nil)
		w.Finish(true, nil)
		return
	}
}

func (w *Workflow) executeScenario(scenario *Scenario) error {
	for {
		scenario.Start()

		sRun, err := scenario.NewRun()
		if err != nil {
			if scenario.GetRetryCount() < scenario.GetMaxRetries() {
				time.Sleep(time.Duration(scenario.GetRetryInterval()) * time.Second)
				continue
			} else {
				scenario.Finish(false, err)
				if scenario.GetSoftFail() {
					// Log the error but continue execution
					if scenario.GetLogger() != nil {
						scenario.GetLogger().AddLog("Scenario failed but continuing due to softfail: "+err.Error(), "warning")
					}
					return nil
				}
				return err
			}
		}
		sRun.Start()

		for sRun.hasStepsToRun() {
			step := sRun.popStepToRun()
			if step == nil {
				break
			}
			err := w.executeStep(scenario, step)
			if err != nil {
				sRun.Finish(false, err)
				if scenario.GetRetryCount() < scenario.GetMaxRetries() {
					time.Sleep(time.Duration(scenario.GetRetryInterval()) * time.Second)
					break // break inner loop to retry scenario
				} else {
					scenario.Finish(false, err)
					if scenario.GetSoftFail() {
						// Log the error but continue execution
						if scenario.GetLogger() != nil {
							scenario.GetLogger().AddLog("Scenario failed but continuing due to softfail: "+err.Error(), "warning")
						}
						return nil
					}
					return err
				}
			}
		}

		sRun.Finish(true, nil)
		scenario.Finish(true, nil)
		return nil
	}
}

func (w *Workflow) executeStep(scenario *Scenario, step *Step) error {
	step.Start()

	runner, ok := w.Runners[step.Type]
	if !ok {
		err := fmt.Errorf("no runner found for step type: %s", step.Type)
		step.Finish(false, err)
		if step.GetSoftFail() {
			// Log the error but continue execution
			if step.GetLogger() != nil {
				step.GetLogger().AddLog("Step failed but continuing due to softfail: "+err.Error(), "warning")
			}
			return nil
		}
		return err
	}

	for {
		stepRun := step.NewRun()
		stepRun.Start()

		blocks, err := runner.Execute(w, step)

		if err != nil {
			stepRun.Finish(false, err)
			if step.GetRetryCount() < step.GetMaxRetries() {
				time.Sleep(time.Duration(step.GetRetryInterval()) * time.Second)
				continue
			} else {
				step.Finish(false, err)
				if step.GetSoftFail() {
					// Log the error but continue execution
					if step.GetLogger() != nil {
						step.GetLogger().AddLog("Step failed but continuing due to softfail: "+err.Error(), "warning")
					}
					return nil
				}
				return err
			}
		} else {
			if len(blocks) > 0 {
				for i := len(blocks) - 1; i >= 0; i-- {
					blockName := blocks[i]
					block, exists := w.Blocks[blockName]
					if !exists {
						err := fmt.Errorf("no block found with name: %s", blockName)
						stepRun.Finish(false, err)
						if step.GetSoftFail() {
							// Log the error but continue execution
							if step.GetLogger() != nil {
								step.GetLogger().AddLog("Step failed but continuing due to softfail: "+err.Error(), "warning")
							}
							return nil
						}
						return err
					}

					steps := make([]*Step, len(block))
					err := utils.DeepCloneSlice(block, &steps)
					if err != nil {
						stepRun.Finish(false, err)
						if step.GetSoftFail() {
							// Log the error but continue execution
							if step.GetLogger() != nil {
								step.GetLogger().AddLog("Step failed but continuing due to softfail: "+err.Error(), "warning")
							}
							return nil
						}
						return err
					}
					scenario.GetLastRun().addStepsToRun(steps)
				}
			}

			stepRun.Finish(true, nil)
			step.Finish(true, nil)
			return nil
		}
	}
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
		Blocks:     make(map[string][]*Step),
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
		w.Blocks = make(map[string][]*Step)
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
