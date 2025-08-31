package api

// variableManager handles workflow variable storage and snapshot functionality.
// It provides methods to manage variables with rollback capabilities for error recovery.
type variableManager struct {
	// Variables stores the current variable state
	Variables map[string]string `json:"variables"`

	// variablesSnapshot stores a backup of variables for rollback operations
	variablesSnapshot map[string]string `json:"-"`
}

// newVariableManager creates a new variable manager with empty state
func newVariableManager() variableManager {
	return variableManager{
		Variables:         make(map[string]string),
		variablesSnapshot: make(map[string]string),
	}
}

// saveVariablesSnapshot creates a backup of the current variable state
func (v *variableManager) saveVariablesSnapshot() {
	v.variablesSnapshot = make(map[string]string)
	for key, value := range v.Variables {
		v.variablesSnapshot[key] = value
	}
}

// restoreVariablesSnapshot restores variables from the saved snapshot
func (v *variableManager) restoreVariablesSnapshot() {
	v.Variables = make(map[string]string)
	for key, value := range v.variablesSnapshot {
		v.Variables[key] = value
	}
}

// setupVariables initializes the variable maps if they are nil
func (v *variableManager) setupVariables() {
	if v.Variables == nil {
		v.Variables = make(map[string]string)
	}
	if v.variablesSnapshot == nil {
		v.variablesSnapshot = make(map[string]string)
	}
}

// GetVariable retrieves a variable value by name
func (v *variableManager) GetVariable(name string) (string, bool) {
	value, exists := v.Variables[name]
	return value, exists
}

// SetVariable sets a variable to the specified value
func (v *variableManager) SetVariable(name, value string) {
	v.Variables[name] = value
}

// GetVariables returns a copy of all current variables
func (v *variableManager) GetVariables() map[string]string {
	return v.Variables
}

// SetVariables merges the provided variables into the current set
func (v *variableManager) SetVariables(variables map[string]string) {
	for key, value := range variables {
		v.Variables[key] = value
	}
}