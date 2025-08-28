package api

import "encoding/json"

type StepInterface interface {
	GetName() string
	GetType() string
	GetData() json.RawMessage
	GetSaveData() map[string]string
	GetExpected() json.RawMessage
	GetLogger() *Logger
}

type WorkflowInterface interface {
	GetVariable(name string) (string, bool)
	SetVariable(name, value string)
	GetVariables() map[string]string
	SetVariables(variables map[string]string)
}
