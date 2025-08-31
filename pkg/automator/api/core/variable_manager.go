package core

// VariableManager manages workflow variables with snapshot capabilities
type VariableManager struct {
	variables map[string]string
	snapshot  map[string]string
}

// NewVariableManager creates a new variable manager
func NewVariableManager() *VariableManager {
	return &VariableManager{
		variables: make(map[string]string),
		snapshot:  make(map[string]string),
	}
}

// Get retrieves a variable value
func (vm *VariableManager) Get(name string) (string, bool) {
	value, exists := vm.variables[name]
	return value, exists
}

// Set sets a variable value
func (vm *VariableManager) Set(name, value string) {
	vm.variables[name] = value
}

// GetAll returns a copy of all variables
func (vm *VariableManager) GetAll() map[string]string {
	result := make(map[string]string)
	for k, v := range vm.variables {
		result[k] = v
	}
	return result
}

// SetAll sets multiple variables from a map
func (vm *VariableManager) SetAll(variables map[string]string) {
	for name, value := range variables {
		vm.variables[name] = value
	}
}

// Clear removes all variables
func (vm *VariableManager) Clear() {
	vm.variables = make(map[string]string)
}

// SaveSnapshot saves the current state of variables
func (vm *VariableManager) SaveSnapshot() {
	vm.snapshot = make(map[string]string)
	for k, v := range vm.variables {
		vm.snapshot[k] = v
	}
}

// RestoreSnapshot restores variables from the last snapshot
func (vm *VariableManager) RestoreSnapshot() {
	vm.variables = make(map[string]string)
	for k, v := range vm.snapshot {
		vm.variables[k] = v
	}
}

// HasSnapshot returns true if a snapshot exists
func (vm *VariableManager) HasSnapshot() bool {
	return vm.snapshot != nil
}
