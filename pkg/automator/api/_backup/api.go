// Package api provides a clean, well-structured API for the automator system.
// This package has been refactored for better code clarity and maintainability.
package api

import (
	"encoding/json"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api/core"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/execution"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/interfaces"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/models"
)

// Re-export core types for backward compatibility
type ExecutionStatus = core.ExecutionStatus
type Logger = core.Logger
type LogEntry = core.LogEntry
type LogLevel = core.LogLevel

// Re-export execution status constants
const (
	StatusPending = core.StatusPending
	StatusRunning = core.StatusRunning
	StatusSuccess = core.StatusSuccess
	StatusFailed  = core.StatusFailed
)

// Re-export log level constants
const (
	LogLevelDebug   = core.LogLevelDebug
	LogLevelInfo    = core.LogLevelInfo
	LogLevelWarning = core.LogLevelWarning
	LogLevelError   = core.LogLevelError
)

// Re-export model types
type Workflow = models.Workflow
type WorkflowRun = models.WorkflowRun
type Scenario = models.Scenario
type ScenarioRun = models.ScenarioRun
type Step = models.Step
type StepRun = models.StepRun

// Re-export interfaces
type WorkflowDefinition = interfaces.WorkflowDefinition
type ScenarioDefinition = interfaces.ScenarioDefinition
type StepDefinition = interfaces.StepDefinition
type StepAccessor = interfaces.StepAccessor
type VariableAccessor = interfaces.VariableAccessor
type Executable = interfaces.Executable
type StepRunner = interfaces.StepRunner

// Legacy compatibility types
// These are deprecated and will be removed in a future version

// StepInterface is deprecated. Use StepAccessor instead.
type StepInterface = interfaces.StepAccessor

// WorkflowInterface is deprecated. Use VariableAccessor instead.
type WorkflowInterface = interfaces.VariableAccessor

// Legacy StepRunnerFactory for backward compatibility
// Deprecated: Use StepRunner interface directly
type StepRunnerFactory struct {
	Type    string
	Execute func(workflow WorkflowInterface, step StepInterface) ([]string, error)
}

// NewWorkflow creates a new workflow instance
func NewWorkflow() *Workflow {
	return models.NewWorkflow()
}

// NewScenario creates a new scenario instance  
func NewScenario() *Scenario {
	return models.NewScenario()
}

// NewStep creates a new step instance
func NewStep() *Step {
	return models.NewStep()
}

// NewLogger creates a new logger instance
func NewLogger() *Logger {
	return core.NewLogger()
}

// NewEngine creates a new execution engine
func NewEngine() *execution.Engine {
	return execution.NewEngine()
}

// CreateStepRunnerFromFactory creates a StepRunner from a legacy StepRunnerFactory
// Deprecated: Use StepRunner interface directly
func CreateStepRunnerFromFactory(factory StepRunnerFactory) StepRunner {
	return models.NewStepRunnerAdapter(factory.Type, factory.Execute)
}

// ExecuteWorkflow executes a workflow using the execution engine
func ExecuteWorkflow(workflow *Workflow) error {
	engine := NewEngine()
	return engine.ExecuteWorkflow(workflow)
}

// Legacy compatibility functions

// NewExecutableBase creates a new execution context
// Deprecated: This is handled internally now
func NewExecutableBase() struct {
	Status         string  `json:"status,omitempty"`
	StartTimestamp int64   `json:"startTimestamp,omitempty"`
	EndTimestamp   int64   `json:"endTimestamp,omitempty"`
	Error          string  `json:"error,omitempty"`
	Logger         *Logger `json:"logger,omitempty"`
} {
	return struct {
		Status         string  `json:"status,omitempty"`
		StartTimestamp int64   `json:"startTimestamp,omitempty"`
		EndTimestamp   int64   `json:"endTimestamp,omitempty"`
		Error          string  `json:"error,omitempty"`
		Logger         *Logger `json:"logger,omitempty"`
	}{
		Status: string(StatusPending),
		Logger: NewLogger(),
	}
}

// Legacy status constants for backward compatibility
var (
	STATUS_PENDING = string(StatusPending)
	STATUS_RUNNING = string(StatusRunning)
	STATUS_SUCCESS = string(StatusSuccess)
	STATUS_FAILED  = string(StatusFailed)
)

// Helper functions for backward compatibility

// ReadWorkflowFromJSON reads a workflow from JSON data
func ReadWorkflowFromJSON(data []byte) (*Workflow, error) {
	workflow := NewWorkflow()
	err := workflow.ReadFromJSON(data)
	return workflow, err
}

// RegisterStepRunner registers a step runner with a workflow
func RegisterStepRunner(workflow *Workflow, runner StepRunner) {
	workflow.RegisterStepRunner(runner)
}

// RegisterStepRunnerFactory registers a step runner factory with a workflow
// Deprecated: Use RegisterStepRunner instead
func RegisterStepRunnerFactory(workflow *Workflow, factory StepRunnerFactory) {
	runner := CreateStepRunnerFromFactory(factory)
	workflow.RegisterStepRunner(runner)
}
