package execution

import (
	"fmt"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api/interfaces"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/models"
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

// Engine handles the execution of workflows, scenarios, and steps
type Engine struct{}

// NewEngine creates a new execution engine
func NewEngine() *Engine {
	return &Engine{}
}

// ExecuteWorkflow executes a complete workflow
func (e *Engine) ExecuteWorkflow(workflow *models.Workflow) error {
	workflow.Start()

	workflowRun, err := workflow.CreateRun()
	if err != nil {
		workflow.Fail(err)
		return err
	}

	workflowRun.Start()

	err = e.executeWorkflowRun(workflow, workflowRun)
	if err != nil {
		workflowRun.Fail(err)
		workflow.Fail(err)
		return err
	}

	workflowRun.Succeed()
	workflow.Succeed()
	return nil
}

// executeWorkflowRun executes a single workflow run
func (e *Engine) executeWorkflowRun(workflow *models.Workflow, workflowRun *models.WorkflowRun) error {
	executor := func() error {
		hasScenarioError := false

		for workflowRun.HasScenariosToRun() {
			scenario := workflowRun.PopScenarioToRun()
			if scenario == nil {
				break
			}

			err := e.executeScenario(workflow, workflowRun, scenario)
			workflowRun.RestoreVariablesSnapshot()

			if err != nil {
				workflowRun.Fail(err)
				if workflow.CanRetry() {
					workflowRun.Rollback()
					time.Sleep(workflow.GetRetryInterval())
					continue
				} else {
					hasScenarioError = true
				}
			}
		}

		if hasScenarioError {
			return fmt.Errorf("one or more scenarios failed")
		}

		return nil
	}

	return e.executeWithTimeout(workflow, executor)
}

// executeScenario executes a single scenario
func (e *Engine) executeScenario(workflow *models.Workflow, workflowRun *models.WorkflowRun, scenario *models.Scenario) error {
	scenario.Start()

	scenarioRun, err := scenario.CreateRun()
	if err != nil {
		scenario.Fail(err)
		return err
	}

	// Copy workflow variables to scenario run
	scenarioRun.SetVariables(workflowRun.GetVariables())
	scenarioRun.SaveVariablesSnapshot()
	scenarioRun.Start()

	executor := func() error {
		for scenarioRun.HasStepsToRun() {
			step := scenarioRun.PopStepToRun()
			if step == nil {
				break
			}

			err := e.executeStep(workflow, scenarioRun, step)
			if err != nil {
				scenarioRun.Fail(err)
				if scenario.CanRetry() {
					scenarioRun.Rollback()
					time.Sleep(scenario.GetRetryInterval())
					continue
				} else {
					scenario.Fail(err)
					return err
				}
			}

			scenarioRun.SaveVariablesSnapshot()
		}

		// Check if any steps failed
		hasStepFailed := false
		for _, step := range scenarioRun.StepsRunned {
			if step.GetStatus().IsFailed() {
				hasStepFailed = true
				break
			}
		}

		if hasStepFailed {
			err := fmt.Errorf("one or more steps failed")
			scenarioRun.Fail(err)
			scenario.Fail(err)
			return nil // Soft fail handled in step execution
		}

		scenarioRun.Succeed()
		scenario.Succeed()
		return nil
	}

	return e.executeWithTimeout(scenario, executor)
}

// executeStep executes a single step
func (e *Engine) executeStep(workflow *models.Workflow, scenarioRun *models.ScenarioRun, step *models.Step) error {
	step.Start()

	runner, exists := workflow.GetStepRunner(step.GetType())
	if !exists {
		err := fmt.Errorf("no runner found for step type: %s", step.GetType())
		step.Fail(err)
		return err
	}

	for {
		stepRun := step.CreateRun()
		stepRun.Start()

		executor := func() ([]string, error) {
			return runner.Execute(scenarioRun, step)
		}

		var blocks []string
		var err error

		if step.HasTimeout() {
			type executeResult struct {
				blocks []string
				err    error
			}
			resultChan := make(chan executeResult, 1)

			go func() {
				b, e := executor()
				resultChan <- executeResult{blocks: b, err: e}
			}()

			select {
			case res := <-resultChan:
				blocks = res.blocks
				err = res.err
			case <-step.CreateTimeoutChannel():
				err = fmt.Errorf("step execution timed out")
			}
		} else {
			blocks, err = executor()
		}

		if err != nil {
			stepRun.Fail(err)
			if step.CanRetry() {
				scenarioRun.RestoreVariablesSnapshot()
				time.Sleep(step.GetRetryInterval())
				continue
			} else {
				step.Fail(err)
				if step.GetSoftFail() {
					step.GetLogger().Warning("Step failed but continuing due to softfail: %s", err.Error())
					return nil
				}
				return err
			}
		}

		// Handle blocks execution
		if len(blocks) > 0 {
			err = e.executeBlocks(workflow, scenarioRun, blocks)
			if err != nil {
				stepRun.Fail(err)
				step.Fail(err)
				return err
			}
		}

		stepRun.Succeed()
		step.Succeed()
		return nil
	}
}

// executeBlocks handles block execution for steps
func (e *Engine) executeBlocks(workflow *models.Workflow, scenarioRun *models.ScenarioRun, blockNames []string) error {
	for i := len(blockNames) - 1; i >= 0; i-- {
		blockName := blockNames[i]
		block, exists := workflow.Blocks[blockName]
		if !exists {
			return fmt.Errorf("no block found with name: %s", blockName)
		}

		steps := make([]*models.Step, len(block))
		err := utils.DeepCloneSlice(block, &steps)
		if err != nil {
			return fmt.Errorf("failed to clone block steps: %w", err)
		}

		scenarioRun.AddStepsToRun(steps)
	}

	return nil
}

// executeWithTimeout executes a function with optional timeout
func (e *Engine) executeWithTimeout(executable interfaces.Executable, executor func() error) error {
	if !executable.HasTimeout() {
		return executor()
	}

	type result struct {
		err error
	}

	resultChan := make(chan result, 1)
	go func() {
		err := executor()
		resultChan <- result{err: err}
	}()

	select {
	case res := <-resultChan:
		return res.err
	case <-executable.CreateTimeoutChannel():
		return fmt.Errorf("execution timed out")
	}
}

// Add retry interval support to execution context
func getRetryInterval(executable interfaces.Executable) time.Duration {
	// This would need to be implemented based on the actual interface
	// For now, return a default
	return time.Second
}
