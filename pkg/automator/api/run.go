package api

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

// StepRun represents a concrete implementation of the ExecutableBase interface
// that defines a single executable step within an automation workflow. It provides
// the structure for running individual automation tasks with inherited base
// functionality from ExecutableBase.
type StepRun struct {
	ExecutableBase
}

// newStepRun creates a new StepRun instance with default status and logger.
// It initializes the ExecutableBase with a pending status and a new logger instance,
// preparing the step for execution within the automator workflow.
func newStepRun() *StepRun {
	return &StepRun{
		ExecutableBase: ExecutableBase{
			Status: STATUS_PENDING,
			Logger: NewLogger(),
		},
	}
}

// WorkflowRun represents a single execution of a workflow.
//
// It embeds ExecutableBase to inherit common executable properties and
// tracks the variables, the steps that are queued for execution, and the
// steps that have already been executed.
//
// Fields:
//
//	Variables   – a map of variable names to string values that are
//	               available during the run.
//	StepsToRun  – a slice of pointers to Step structs that are scheduled
//	               to run in this workflow run.
//	StepsRunned – a slice of pointers to Step structs that have already
//	               completed execution.
type WorkflowRun struct {
	ExecutableBase
	Variables   map[string]string `json:"variables,omitempty"`
	StepsToRun  []*Step           `json:"stepsToRun,omitempty"`
	StepsRunned []*Step           `json:"stepsRunned,omitempty"`
}

// NewWorkflowRun creates a new WorkflowRun instance with default values.
// It initializes the ExecutableBase with a pending status and a new logger,
// sets up an empty map for Variables, and initializes the StepsToRun and StepsRunned slices as empty.
// The returned WorkflowRun is ready to be configured and executed.
func NewWorkflowRun() *WorkflowRun {
	return &WorkflowRun{
		ExecutableBase: ExecutableBase{
			Status: STATUS_PENDING,
			Logger: NewLogger(),
		},
		Variables:   make(map[string]string),
		StepsToRun:  make([]*Step, 0),
		StepsRunned: make([]*Step, 0),
	}
}

// GetStepsToRun returns the slice of steps that are scheduled to run in this workflow run.
// The returned slice contains pointers to Step structs.
func (w *WorkflowRun) GetStepsToRun() []*Step {
	return w.StepsToRun
}

func (w *WorkflowRun) GetStepsRunned() []*Step {
	return w.StepsRunned
}

func (w *WorkflowRun) AddStepToRunStack(step *Step) {
	w.StepsToRun = append(w.StepsToRun, step)
}

func (w *WorkflowRun) AddStepsToRun(steps []Step) {
	for i := len(steps) - 1; i >= 0; i-- {
		step := new(Step)
		utils.DeepClone(steps[i], step)
		step.SetStatusPending()
		step.SetLogger(NewLogger())
		w.AddStepToRunStack(step)
	}
}

// GetNextStepToRun returns the next step to run from the workflow run.
// It removes the step from the StepsToRun slice and appends it to the StepsRunned slice
// if it hasn't already been added. If there are no steps left to run, it returns nil.
// The method updates the receiver's state accordingly.
func (w *WorkflowRun) GetNextStepToRun() *Step {
	if len(w.StepsToRun) == 0 {
		return nil
	}
	step := w.StepsToRun[len(w.StepsToRun)-1]
	w.StepsToRun = w.StepsToRun[:len(w.StepsToRun)-1]

	if len(w.StepsRunned) == 0 {
		w.StepsRunned = append(w.StepsRunned, step)
	} else if w.StepsRunned[len(w.StepsRunned)-1] != step {
		w.StepsRunned = append(w.StepsRunned, step)
	}
	return step
}

// AddStepRunned appends the given step to the WorkflowRun's StepsRunned slice,
// marking it as a step that has been run. The step is added to the end of the
// slice, preserving the order of execution.
func (w *WorkflowRun) AddStepRunned(step *Step) {
	w.StepsRunned = append(w.StepsRunned, step)
}

// SetVariables updates the workflow run's variables with the provided map.
// It iterates over each key-value pair in the input map and assigns the value
// to the corresponding key in the WorkflowRun's Variables map. Existing
// keys are overwritten, and new keys are added. This method does not
// return a value; it mutates the WorkflowRun in place.
func (w *WorkflowRun) SetVariables(variables map[string]string) {
	for k, v := range variables {
		w.Variables[k] = v
	}
}

// GetVariable retrieves the value of a variable by its name from the workflow run.
//
// It looks up the variable in the WorkflowRun's Variables map and returns the
// corresponding string value along with a boolean that indicates whether the
// variable was found. If the variable does not exist, the returned string
// will be the zero value ("") and the boolean will be false.
//
// Parameters:
//
//	name - the name of the variable to retrieve.
//
// Returns:
//
//	string - the value of the variable if it exists, otherwise "".
//	bool   - true if the variable was found, false otherwise.
func (w *WorkflowRun) GetVariable(name string) (string, bool) {
	val, ok := w.Variables[name]
	return val, ok
}

// GetVariables returns the map of variables associated with the workflow run.
func (w *WorkflowRun) GetVariables() map[string]string {
	return w.Variables
}

// SetVariable sets the variable with the given name to the specified value in the WorkflowRun.
// If the variable already exists, its value is overwritten.
// The variable is stored in the w.Variables map.
func (w *WorkflowRun) SetVariable(name, value string) {
	w.Variables[name] = value
}

// StepRunner is a function type that executes a single step within a workflow.
// It receives the current workflow and the step to run, and returns a slice of
// strings representing the output of the step and an error if the execution
// fails. The returned slice can contain any data that the step produces,
// such as logs, results, or intermediate values that may be used by
// subsequent steps. Implementations of StepRunner should handle the
// step-specific logic and ensure that the workflow state is updated
// appropriately before returning.
type StepRunner func(workflow WorkflowInterface, step StepInterface) ([]string, error)

// StepRunnerFactory holds a step runner implementation and its type identifier.
// The Type field specifies the step type, and Execute holds the StepRunner that
// performs the step execution.
type StepRunnerFactory struct {
	Type    string
	Execute StepRunner
}
