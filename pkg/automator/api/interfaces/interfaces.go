package interfaces

import (
	"encoding/json"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api/core"
)

// Executable represents a component that can be executed
type Executable interface {
	Start()
	Succeed()
	Fail(error)
	GetStatus() core.ExecutionStatus
	GetLogger() *core.Logger
	CanRetry() bool
	IncrementRetries()
	HasTimeout() bool
	CreateTimeoutChannel() <-chan time.Time
	GetRetryInterval() time.Duration
}

// VariableAccessor provides access to workflow variables
type VariableAccessor interface {
	GetVariable(name string) (string, bool)
	SetVariable(name, value string)
	GetVariables() map[string]string
	SetVariables(variables map[string]string)
}

// StepAccessor provides access to step data
type StepAccessor interface {
	GetName() string
	GetType() string
	GetData() json.RawMessage
	GetSaveData() map[string]string
	GetExpected() json.RawMessage
	GetLogger() *core.Logger
	GetSoftFail() bool
}

// StepRunner defines how a step type should be executed
type StepRunner interface {
	Execute(context VariableAccessor, step StepAccessor) ([]string, error)
	GetType() string
}

// WorkflowExecutor handles the execution of workflows
type WorkflowExecutor interface {
	Execute(workflow WorkflowDefinition) error
}

// WorkflowDefinition defines the structure of a workflow
type WorkflowDefinition interface {
	GetScenarios() []ScenarioDefinition
	GetBlocks() map[string][]StepDefinition
	GetStepRunner(stepType string) (StepRunner, bool)
	VariableAccessor
	Executable
}

// ScenarioDefinition defines the structure of a scenario
type ScenarioDefinition interface {
	GetName() string
	GetSteps() []StepDefinition
	VariableAccessor
	Executable
}

// StepDefinition defines the structure of a step
type StepDefinition interface {
	StepAccessor
	Executable
}
