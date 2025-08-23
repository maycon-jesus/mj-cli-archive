package automator

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
)

type Workflow struct {
	Variables map[string]string                `json:"variables"`
	Steps     []*api.Step                      `json:"steps"`
	Blocks    map[string][]*api.Step           `json:"blocks"`
	runners   map[string]api.StepRunnerFactory `json:"-"`

	// Internal state for execution
	stepsToRun  []*api.Step  `json:"-"`
	stepsRunned []*api.Step  `json:"-"`
	ctx         *api.Context `json:"-"`
}

func NewWorkflow() *Workflow {
	w := &Workflow{
		Variables: make(map[string]string),
		Steps:     make([]*api.Step, 0),
		Blocks:    make(map[string][]*api.Step),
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
	for i := len(w.Steps) - 1; i >= 0; i-- {
		step := w.Steps[i]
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
		w.ctx.Step.SetStatusRunning()
		w.ctx.Step.RetryCount++

		w.stepsToRun = w.stepsToRun[0 : len(w.stepsToRun)-1]
		runner, ok := w.runners[step.Type]
		if !ok {
			panic(fmt.Sprintf("No runner registered for step type '%s' (step: %s)", step.Type, step.Name))
		}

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

		if err != nil {
			if w.ctx.Step.RetryCount < w.ctx.Step.MaxRetries {
				w.stepsToRun = append(w.stepsToRun, step)
				time.Sleep(time.Duration(w.ctx.Step.RetryInterval) * time.Second)
				continue
			}
			w.ctx.Step.SetStatusFailed(err)
			w.stepsRunned = append(w.stepsRunned, step)
			break
		}

		for i := len(nextBlocks) - 1; i >= 0; i-- {
			block := nextBlocks[i]
			if steps, ok := w.Blocks[block]; ok {
				w.stepsToRun = append(w.stepsToRun, steps...)
			} else {
				fmt.Printf("Block %s not found in workflow blocks\n", block)
			}
		}

		w.ctx.Step.SetStatusSuccess()
		w.stepsRunned = append(w.stepsRunned, step)
	}

	r, _ := json.Marshal(w.stepsRunned)
	os.WriteFile("result.json", r, 0644)
}
