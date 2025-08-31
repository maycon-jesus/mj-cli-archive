package api

type workflowVariables struct {
	Variables         map[string]string `json:"variables"`
	variablesSnapshot map[string]string `json:"-"`
}

func (w *workflowVariables) saveVariablesSnapshot() {
	w.variablesSnapshot = make(map[string]string)
	for k, v := range w.Variables {
		w.variablesSnapshot[k] = v
	}
}

func (w *workflowVariables) restoreVariablesSnapshot() {
	w.Variables = make(map[string]string)
	for k, v := range w.variablesSnapshot {
		w.Variables[k] = v
	}
}

func (w *workflowVariables) setupVariables() {
	if w.Variables == nil {
		w.Variables = make(map[string]string)
	}
	if w.variablesSnapshot == nil {
		w.variablesSnapshot = make(map[string]string)
	}
}

func (w *workflowVariables) GetVariable(name string) (string, bool) {
	value, exists := w.Variables[name]
	return value, exists
}

func (w *workflowVariables) SetVariable(name, value string) {
	w.Variables[name] = value
}

func (w *workflowVariables) GetVariables() map[string]string {
	return w.Variables
}

func (w *workflowVariables) SetVariables(variables map[string]string) {
	for k, v := range variables {
		w.Variables[k] = v
	}
}

func newWorkflowVariables() workflowVariables {
	return workflowVariables{
		Variables:         make(map[string]string),
		variablesSnapshot: make(map[string]string),
	}
}
