package api

type ContextInterface interface {
	GetVariable(name string) (string, bool)
	SetVariable(name, value string)
	GetStep() StepInterface
	GetVariables() map[string]string
}

type Context struct {
	Variables map[string]string
	Step      *Step
}

func (c *Context) GetVariable(name string) (string, bool) {
	value, ok := c.Variables[name]
	return value, ok
}

func (c *Context) SetVariable(name, value string) {
	c.Variables[name] = value
}

func (c *Context) GetStep() StepInterface {
	return c.Step
}

func (c *Context) GetVariables() map[string]string {
	return c.Variables
}
