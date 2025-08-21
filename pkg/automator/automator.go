package automator

import (
	"fmt"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api"
)

type Workflow struct {
	Variables map[string]string                `json:"variables"`
	Steps     []api.Step                       `json:"steps"`
	Blocks    map[string][]api.Step            `json:"blocks"`
	runners   map[string]api.StepRunnerFactory `json:"-"`

	// Internal state for execution
	stepsToRun  []api.Step   `json:"-"`
	stepsRunned []api.Step   `json:"-"`
	ctx         *api.Context `json:"-"`
}

func NewWorkflow() *Workflow {
	w := &Workflow{
		Variables: make(map[string]string),
		Blocks:    make(map[string][]api.Step),
		runners:   make(map[string]api.StepRunnerFactory),
		ctx: &api.Context{
			Logger:    api.NewLogger(),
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
		w.stepsToRun = append(w.stepsToRun, step)
	}

	w.ctx.Variables = make(map[string]string)

	for key, value := range w.Variables {
		w.ctx.Variables[key] = value
	}

	for len(w.stepsToRun) > 0 {
		step := w.stepsToRun[len(w.stepsToRun)-1]
		w.ctx.Step = &step
		w.stepsToRun = w.stepsToRun[0 : len(w.stepsToRun)-1]
		runner, ok := w.runners[step.Type]
		if !ok {
			panic(fmt.Sprintf("No runner registered for step type '%s' (step: %s)", step.Type, step.Name))
		}

		nextBlocks, err := runner.Execute(w.ctx)
		if err != nil {
			panic(fmt.Sprintf("Error executing step %s: %v", step.Name, err))
		}

		for i := len(nextBlocks) - 1; i >= 0; i-- {
			block := nextBlocks[i]
			if steps, ok := w.Blocks[block]; ok {
				w.stepsToRun = append(w.stepsToRun, steps...)
			} else {
				fmt.Printf("Block %s not found in workflow blocks\n", block)
			}
		}

		w.stepsRunned = append(w.stepsRunned, step)
	}

	fmt.Println(w.ctx.Logger.GetLogs())
}
