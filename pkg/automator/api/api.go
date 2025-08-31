// Package api provides a clean, well-structured API for the automator system.
package api

import (
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/core"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/execution"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/interfaces"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/models"
)

// Core types
type ExecutionStatus = core.ExecutionStatus
type Logger = core.Logger
type LogEntry = core.LogEntry
type LogLevel = core.LogLevel

// Execution status constants
const (
	StatusPending = core.StatusPending
	StatusRunning = core.StatusRunning
	StatusSuccess = core.StatusSuccess
	StatusFailed  = core.StatusFailed
)

// Log level constants
const (
	LogLevelDebug   = core.LogLevelDebug
	LogLevelInfo    = core.LogLevelInfo
	LogLevelWarning = core.LogLevelWarning
	LogLevelError   = core.LogLevelError
)

// Interface types
type WorkflowDefinition = interfaces.WorkflowDefinition
type ScenarioDefinition = interfaces.ScenarioDefinition
type StepDefinition = interfaces.StepDefinition
type StepAccessor = interfaces.StepAccessor
type VariableAccessor = interfaces.VariableAccessor
type Executable = interfaces.Executable
type StepRunner = interfaces.StepRunner

// Execution Engine
type Engine = execution.Engine

// Constructor functions - these provide the main API entry points
func CreateWorkflow() *models.Workflow {
	return models.NewWorkflow()
}

func CreateScenario() *models.Scenario {
	return models.NewScenario()
}

func CreateStep() *models.Step {
	return models.NewStep()
}

func CreateLogger() *Logger {
	return core.NewLogger()
}

func CreateEngine() *Engine {
	return execution.NewEngine()
}

// Core API functions

// ExecuteWorkflow executes a workflow using the execution engine
func ExecuteWorkflow(workflow *models.Workflow) error {
	engine := CreateEngine()
	return engine.ExecuteWorkflow(workflow)
}

// ReadWorkflowFromJSON reads a workflow from JSON data
func ReadWorkflowFromJSON(data []byte) (*models.Workflow, error) {
	workflow := CreateWorkflow()
	err := workflow.ReadFromJSON(data)
	return workflow, err
}

// RegisterStepRunner registers a step runner with a workflow
func RegisterStepRunner(workflow *models.Workflow, runner StepRunner) {
	workflow.RegisterStepRunner(runner)
}
