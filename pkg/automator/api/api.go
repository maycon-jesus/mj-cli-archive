package api

import "encoding/json"

// Minimal API types used by runners and automator to avoid circular imports.
type Step struct {
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Data     json.RawMessage   `json:"data,omitempty"`
	SaveData map[string]string `json:"saveData,omitempty"`
}

type ContextInterface interface {
	getLogger() Logger
	getVariable(name string) string
	setVariable(name, value string)
}

type Context struct {
	Logger    Logger
	Variables map[string]string
	Step      *Step
}

func (c *Context) getLogger() Logger {
	return c.Logger
}

func (c *Context) getVariable(name string) (string, bool) {
	value, ok := c.Variables[name]
	return value, ok
}

func (c *Context) setVariable(name, value string) {
	c.Variables[name] = value
}

type StepRunner func(ctx *Context) ([]string, error)

type StepRunnerFactory struct {
	Type    string
	Execute StepRunner
}
