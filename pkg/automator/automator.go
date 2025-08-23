package automator

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

type Workflow struct {
	api.Executable
	Variables map[string]string     `json:"variables"`
	Steps     []api.Step            `json:"steps"`
	Blocks    map[string][]api.Step `json:"blocks"`

	// Internal state for execution
	runners     map[string]api.StepRunnerFactory `json:"-"`
	stepsToRun  []*api.Step                      `json:"-"`
	stepsRunned []*api.Step                      `json:"-"`
	ctx         *api.Context                     `json:"-"`
}

func NewWorkflow() *Workflow {
	w := &Workflow{
		Variables: make(map[string]string),
		Steps:     make([]api.Step, 0),
		Blocks:    make(map[string][]api.Step),
		runners:   make(map[string]api.StepRunnerFactory),

		// Initialize internal state
		stepsToRun:  make([]*api.Step, 0),
		stepsRunned: make([]*api.Step, 0),
		ctx: &api.Context{
			Variables: make(map[string]string),
			Step:      nil,
		},
	}
	RegisterDefaultRunners(w)
	return w
}

func (w *Workflow) Execute() {
	w.IncrementRetryCount()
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
			time.Sleep(time.Duration(w.GetRetryInterval()) * time.Second)
			w.Execute()
			return
		}
	case <-done:
	}

	r, _ := json.Marshal(w.stepsRunned)
	os.WriteFile("result.json", r, 0644)
}

func (w *Workflow) executeWorkflow() {
	for i := len(w.Steps) - 1; i >= 0; i-- {
		step := new(api.Step)
		utils.DeepClone(w.Steps[i], step)
		step.SetStatusPending()
		step.SetLogger(api.NewLogger())
		w.stepsToRun = append(w.stepsToRun, step)
	}

	w.ctx.Variables = make(map[string]string)

	for key, value := range w.Variables {
		w.ctx.Variables[key] = value
	}

	for len(w.stepsToRun) > 0 {
		step := w.stepsToRun[len(w.stepsToRun)-1]
		w.ctx.Step = step

		if step.GetRetryCount() == 0 {
			step.SetStatusRunning()
		}

		run := step.NewRun()
		run.GetLogger().AddLog("Starting step execution", "info")
		run.SetStatusRunning()

		runner, ok := w.runners[step.Type]
		if !ok {
			panic(fmt.Sprintf("No runner registered for step type '%s' (step: %s)", step.Type, step.Name))
		}

		nextBlocks, err := w.executeStep(runner)

		if err != nil {
			run.SetStatusFailed(err)
			run.SetStatusFailed(fmt.Errorf("step %s failed: %w", step.Name, err))
			if step.RetryCount < step.MaxRetries {
				time.Sleep(time.Duration(step.RetryInterval) * time.Second)
				continue
			}
			step.SetStatusFailed(fmt.Errorf("retries limit reached: %w", err))
			w.stepsToRun = w.stepsToRun[0 : len(w.stepsToRun)-1]
			w.stepsRunned = append(w.stepsRunned, step)
			break
		}

		for i := len(nextBlocks) - 1; i >= 0; i-- {
			block := nextBlocks[i]
			if steps, ok := w.Blocks[block]; ok {
				for j := len(steps) - 1; j >= 0; j-- {
					s := new(api.Step)
					utils.DeepClone(steps[j], s)
					s.SetStatusPending()
					s.SetLogger(api.NewLogger())
					w.stepsToRun = append(w.stepsToRun, s)
				}
			} else {
				fmt.Printf("Block %s not found in workflow blocks\n", block)
			}
		}

		run.SetStatusSuccess()
		step.SetStatusSuccess()
		w.stepsToRun = w.stepsToRun[0 : len(w.stepsToRun)-1]
		w.stepsRunned = append(w.stepsRunned, step)
	}
}

func (w *Workflow) executeStep(runner api.StepRunnerFactory) ([]string, error) {
	var nextBlocks []string
	var err error
	done := make(chan bool, 1)
	go func() {
		nextBlocks, err = runner.Execute(w.ctx)
		done <- true
	}()

	select {
	case <-w.ctx.Step.Timeout():
		err = fmt.Errorf("step %s timed out", w.ctx.Step.Name)
	case <-done:
		// do nothing, just proceed
	}

	return nextBlocks, err
}
