package api

import (
	"fmt"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

// Execute runs the complete workflow with all scenarios and their steps.
// It handles timeouts, retries, error recovery, and maintains execution state.
func (w *Workflow) Execute() {
	w.Start()
	wRun, err := w.newRun()
	if err != nil {
		w.Finish(false, err)
		return
	}
	wRun.Start()

	runScenarios := func() {
		hasScenarioError := false
		for wRun.hasScenariosToRun() {
			scenario := wRun.popScenarioToRun()
			if scenario == nil {
				break
			}
			err := w.executeScenario(wRun, scenario)
			wRun.restoreVariablesSnapshot()
			if err != nil {
				wRun.Finish(false, err)
				if w.GetRetryCount() < w.GetMaxRetries() {
					wRun.rollback()
					time.Sleep(time.Duration(w.GetRetryInterval()) * time.Second)
				} else {
					hasScenarioError = true
				}
			}
		}

		if hasScenarioError {
			wRun.Finish(false, fmt.Errorf("one or more scenarios failed"))
			w.Finish(false, fmt.Errorf("one or more scenarios failed"))
		} else {
			wRun.Finish(true, nil)
			w.Finish(true, nil)
		}
	}

	if timeout := w.Timeout(); timeout != nil {
		resultChan := make(chan struct{}, 1)
		go func() {
			runScenarios()
			resultChan <- struct{}{}
		}()
		select {
		case <-resultChan:
			// done
		case <-timeout:
			err := fmt.Errorf("workflow execution timed out after %d seconds", w.GetMaxDuration())
			wRun.Finish(false, err)
			w.Finish(false, err)
		}
	} else {
		runScenarios()
	}
}

// executeScenario runs a single scenario with all its steps, handling retries and timeouts
func (w *Workflow) executeScenario(wRun *WorkflowRun, scenario *Scenario) error {
	scenario.Start()
	sRun, err := scenario.NewRun()

	// add workflow variables to scenario run
	sRun.SetVariables(wRun.GetVariables())
	sRun.saveVariablesSnapshot()

	if err != nil {
		scenario.Finish(false, err)
		return err
	}
	sRun.Start()

	runSteps := func() error {
		for sRun.hasStepsToRun() {
			step := sRun.popStepToRun()
			if step == nil {
				break
			}
			err := w.executeStep(wRun, sRun, step)
			if err != nil {
				sRun.Finish(false, err)
				if scenario.GetRetryCount() < scenario.GetMaxRetries() {
					sRun.rollback()
					time.Sleep(time.Duration(scenario.GetRetryInterval()) * time.Second)
					continue
				} else {
					scenario.Finish(false, err)
					return err
				}
			}

			sRun.saveVariablesSnapshot()
		}

		hasStepFailed := false
		for _, step := range sRun.StepsRunned {
			if step.GetStatus() == STATUS_FAILED {
				hasStepFailed = true
				break
			}
		}

		if hasStepFailed {
			sRun.Finish(false, fmt.Errorf("one or more steps failed"))
			scenario.Finish(false, fmt.Errorf("one or more steps failed"))
			// return nil because errors is softfail handled in step execution
			return nil
		}

		sRun.Finish(true, nil)
		scenario.Finish(true, nil)
		return nil
	}

	if timeout := scenario.Timeout(); timeout != nil {
		type scenarioResult struct {
			err error
		}
		resultChan := make(chan scenarioResult, 1)
		go func() {
			err := runSteps()
			resultChan <- scenarioResult{err: err}
		}()
		select {
		case res := <-resultChan:
			return res.err
		case <-timeout:
			err := fmt.Errorf("scenario execution timed out after %d seconds", scenario.GetMaxDuration())
			sRun.Finish(false, err)
			scenario.Finish(false, err)
			return err
		}
	} else {
		return runSteps()
	}
}

// executeStep runs a single step with its configured runner, handling timeouts and block execution
func (w *Workflow) executeStep(wRun *WorkflowRun, scenarioRun *ScenarioRun, step *Step) error {
	step.Start()

	runner, ok := w.Runners[step.Type]
	if !ok {
		err := fmt.Errorf("no runner found for step type: %s", step.Type)
		step.Finish(false, err)
		return err
	}

	for {
		stepRun := step.NewRun()
		stepRun.Start()

		var blocks []string
		var err error

		if timeout := step.Timeout(); timeout != nil {
			type executeResult struct {
				blocks []string
				err    error
			}
			resultChan := make(chan executeResult, 1)
			go func() {
				b, e := runner.Execute(scenarioRun, step)
				resultChan <- executeResult{blocks: b, err: e}
			}()
			select {
			case res := <-resultChan:
				blocks = res.blocks
				err = res.err
			case <-timeout:
				err = fmt.Errorf("step execution timed out after %d seconds", step.GetMaxDuration())
			}
		} else {
			blocks, err = runner.Execute(scenarioRun, step)
		}

		if err != nil {
			stepRun.Finish(false, err)
			if step.GetRetryCount() < step.GetMaxRetries() {
				scenarioRun.restoreVariablesSnapshot()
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
		}

		if len(blocks) > 0 {
			for i := len(blocks) - 1; i >= 0; i-- {
				blockName := blocks[i]
				block, exists := w.Blocks[blockName]
				if !exists {
					err := fmt.Errorf("no block found with name: %s", blockName)
					stepRun.Finish(false, err)
					step.Finish(false, err)
					return err
				}

				steps := make([]*Step, len(block))
				err := utils.DeepCloneSlice(block, &steps)
				if err != nil {
					stepRun.Finish(false, err)
					step.Finish(false, err)
					return err
				}
				scenarioRun.addStepsToNextRun(steps)
			}
		}

		stepRun.Finish(true, nil)
		step.Finish(true, nil)
		return nil
	}
}