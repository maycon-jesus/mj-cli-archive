package api

import "encoding/json"

// StepInterface defines the contract for steps in workflow execution.
// It provides access to step metadata, configuration data, and logging capabilities.
type StepInterface interface {
	// GetName returns the human-readable name of the step
	GetName() string

	// GetType returns the step type identifier used for runner selection
	GetType() string

	// GetData returns the raw JSON configuration data for the step
	GetData() json.RawMessage

	// GetSaveData returns key-value pairs for data persistence
	GetSaveData() map[string]string

	// GetExpected returns the expected outcome configuration
	GetExpected() json.RawMessage

	// GetLogger returns the logger instance for this step
	GetLogger() *Logger
}

// WorkflowInterface defines the contract for workflow variable management.
// It provides methods to access and modify workflow variables during execution.
type WorkflowInterface interface {
	// GetVariable retrieves a variable value by name, returns value and existence flag
	GetVariable(name string) (string, bool)

	// SetVariable sets a variable to the specified value
	SetVariable(name, value string)

	// GetVariables returns all current variables as a map
	GetVariables() map[string]string

	// SetVariables merges the provided variables into the current set
	SetVariables(variables map[string]string)
}