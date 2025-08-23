package automator

import (
	"encoding/json"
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
	done := make(chan bool, 1)

	go func() {
		defer close(done)
		w.executeWorkflow()
		done <- true
	}()

	select {
	case <-w.Timeout():
		fmt.Println("Workflow timed out")
		if w.GetRetryCount() < w.GetMaxRetries() {
			w.SetStatusFailed(fmt.Errorf("workflow timed out"))
			time.Sleep(time.Duration(w.GetRetryInterval()) * time.Second)
			w.Execute()
			return
		} else {
			w.SetStatusFailed(fmt.Errorf("retries limit reached"))
		}
	case <-done:
		if wRun.GetStatus() != api.STATUS_FAILED {
			fmt.Println("Workflow error")
			if w.GetRetryCount() < w.GetMaxRetries() {
				time.Sleep(time.Duration(w.GetRetryInterval()) * time.Second)
				w.Execute()
				return
			} else {
				w.SetStatusFailed(fmt.Errorf("retries limit reached"))
			}
		} else if wRun.GetStatus() == api.STATUS_SUCCESS {
			fmt.Println("Workflow completed successfully")
			w.SetStatusSuccess()
		}
	}

	r, _ := json.Marshal(w)
	os.WriteFile("result.json", r, 0644)
}

func (w *Workflow) executeWorkflow() {
	wRun := w.GetLastRun()
	wRun.SetStatusRunning()

	wRun.AddStepsToRun(w.Steps)
	wRun.SetVariables(w.Variables)

	for step := wRun.GetNextStepToRun(); step != nil; step = wRun.GetNextStepToRun() {
		if step.GetRetryCount() == 0 {
			step.SetStatusRunning()
		}

		sRun := step.NewRun()
		sRun.GetLogger().AddLog("Starting step execution", "info")
		sRun.SetStatusRunning()

		runner, ok := w.runners[step.Type]
		if !ok {
			panic(fmt.Sprintf("No runner registered for step type '%s' (step: %s)", step.Type, step.Name))
		}

		nextBlocks, err := w.executeStep(wRun, runner, step)

		if err != nil {
			sRun.SetStatusFailed(err)
			if step.RetryCount < step.MaxRetries {
				wRun.AddStepToRunStack(step)
				time.Sleep(time.Duration(step.RetryInterval) * time.Second)
				continue
			}
			step.SetStatusFailed(fmt.Errorf("retries limit reached"))
			wRun.SetStatusFailed(fmt.Errorf("step %s failed: %w", step.Name, err))
			break
		}

		for i := len(nextBlocks) - 1; i >= 0; i-- {
			block := nextBlocks[i]
			if steps, ok := w.Blocks[block]; ok {
				wRun.AddStepsToRun(steps)
			} else {
				fmt.Printf("Block %s not found in workflow blocks\n", block)
			}
		}

		sRun.SetStatusSuccess()
		step.SetStatusSuccess()
	}

	if wRun.GetStatus() != api.STATUS_FAILED {
		wRun.SetStatusSuccess()
	}

}

func (w *Workflow) executeStep(workflowRun *api.WorkflowRun, runner api.StepRunnerFactory, step *api.Step) ([]string, error) {
	var nextBlocks []string
	var err error
	done := make(chan bool, 1)
	go func() {
		nextBlocks, err = runner.Execute(workflowRun, step)
		done <- true
	}()

	select {
	case <-step.Timeout():
		err = fmt.Errorf("step %s timed out", step.Name)
	case <-done:
		// do nothing, just proceed
	}

	return nextBlocks, err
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
