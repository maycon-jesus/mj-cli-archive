package api

import "encoding/json"

// StepInterface defines the contract for automation steps in the system.
// It provides methods to retrieve step metadata, execution data, expected outcomes,
// logging capabilities, and data persistence mappings.
//
// Implementations should provide:
//   - Name and type identification
//   - Raw JSON data for execution and expected results
//   - Data saving configuration for result persistence
//   - Logger instance for step execution logging
type StepInterface interface {
	GetName() string
	GetType() string
	GetData() json.RawMessage
	GetSaveData() map[string]string
	GetExpected() json.RawMessage
	GetLogger() Logger
}

// WorkflowInterface defines methods for managing workflow variables.
// It provides capabilities to get, set, and manage multiple variables
// within a workflow execution context.
type WorkflowInterface interface {
	GetVariable(name string) (string, bool)
	SetVariable(name, value string)
	GetVariables() map[string]string
	SetVariables(variables map[string]string)
}
