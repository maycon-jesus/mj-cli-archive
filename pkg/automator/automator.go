package automator

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
)

type Workflow struct {
	api.Executable
	Variables map[string]string     `json:"variables"`
	Steps     []api.Step            `json:"steps"`
	Blocks    map[string][]api.Step `json:"blocks"`

	// Internal state for execution
	runners map[string]api.StepRunnerFactory `json:"-"`
	Runs    []*api.WorkflowRun               `json:"runs,omitempty"`
}

func NewWorkflow() *Workflow {
	w := &Workflow{
		Variables: make(map[string]string),
		Steps:     make([]api.Step, 0),
		Blocks:    make(map[string][]api.Step),
		runners:   make(map[string]api.StepRunnerFactory),

		// Initialize internal state
		Runs: make([]*api.WorkflowRun, 0),
	}
	RegisterDefaultRunners(w)
	w.SetStatusPending()
	return w
}

func (w *Workflow) Execute() {
	w.SetStatusRunning()
	wRun := w.NewRun()
	done := make(chan bool)

	go func() {
		defer close(done)
		w.executeWorkflow(wRun)
	}()

	select {
	case <-w.Timeout():
		wRun.SetStatusFailed(fmt.Errorf("workflow timed out"))
	case <-done:
		// executeWorkflow has finished, status is set inside it.
	}

	if wRun.GetStatus() == api.STATUS_SUCCESS {
		w.SetStatusSuccess()
	} else {
		if w.GetRetryCount() < w.GetMaxRetries() {
			time.Sleep(time.Duration(w.GetRetryInterval()) * time.Second)
			w.Execute()
		} else {
			w.SetStatusFailed(fmt.Errorf("retries limit reached for workflow"))
		}
	}

	r, _ := json.MarshalIndent(w, "", "  ")
	os.WriteFile("result.json", r, 0644)
}

func (w *Workflow) executeWorkflow(wRun *api.WorkflowRun) {
	wRun.SetStatusRunning()
	wRun.AddStepsToRun(w.Steps)
	wRun.SetVariables(w.Variables)

	for {
		step := wRun.GetNextStepToRun()
		if step == nil {
			break // No more steps
		}

		if step.GetRetryCount() == 0 {
			step.SetStatusRunning()
		}

		sRun := step.NewRun()
		sRun.GetLogger().AddLog("Starting step execution", "info")
		sRun.SetStatusRunning()

		runner, ok := w.runners[step.Type]
		if !ok {
			err := fmt.Errorf("no runner registered for step type '%s' (step: %s)", step.Type, step.Name)
			sRun.SetStatusFailed(err)
			step.SetStatusFailed(err)
			wRun.SetStatusFailed(err)
			return
		}

		nextBlocks, err := w.executeStep(wRun, runner, step)
		softFail := step.GetSoftFail()

		if err != nil {
			sRun.SetStatusFailed(err)
			if step.GetRetryCount() < step.GetMaxRetries() {
				step.IncrementRetryCount()
				wRun.AddStepToRunStack(step)
				time.Sleep(time.Duration(step.GetRetryInterval()) * time.Second)
				continue
			}
			step.SetStatusFailed(err)
			if softFail {
				continue
			} else {
				break
			}
		}

		for i := len(nextBlocks) - 1; i >= 0; i-- {
			blockName := nextBlocks[i]
			if steps, ok := w.Blocks[blockName]; ok {
				wRun.AddStepsToRun(steps)
			} else {
				fmt.Printf("Block %s not found in workflow blocks\n", blockName)
			}
		}

		sRun.SetStatusSuccess()
		step.SetStatusSuccess()
	}

	someError := ""
	for _, step := range wRun.GetStepsRunned() {
		if step.GetStatus() == api.STATUS_FAILED {
			someError = step.GetError()
			break
		}
	}

	if someError != "" {
		wRun.SetStatusFailed(errors.New(someError))
	} else {
		wRun.SetStatusSuccess()
	}
}

type stepResult struct {
	nextBlocks []string
	err        error
}

func (w *Workflow) executeStep(workflowRun *api.WorkflowRun, runner api.StepRunnerFactory, step *api.Step) ([]string, error) {
	resultChan := make(chan stepResult, 1)

	go func() {
		nextBlocks, err := runner.Execute(workflowRun, step)
		resultChan <- stepResult{nextBlocks: nextBlocks, err: err}
	}()

	select {
	case <-step.Timeout():
		return nil, fmt.Errorf("step %s timed out", step.Name)
	case result := <-resultChan:
		return result.nextBlocks, result.err
	}
}

func (w *Workflow) NewRun() *api.WorkflowRun {
	w.IncrementRetryCount()
	run := api.NewWorkflowRun()
	w.Runs = append(w.Runs, run)
	return run
}

func (w *Workflow) GetLastRun() *api.WorkflowRun {
	if len(w.Runs) == 0 {
		return nil
	}
	return w.Runs[len(w.Runs)-1]
}
