package automator

import (
	"encoding/json"
)

type Workflow struct {
	Executable
	Variables map[string]string `json:"variables"`
	Scenarios []Scenario        `json:"scenarios"`
	Blocks    map[string][]Step `json:"blocks"`
}

type Scenario struct {
	Executable
	ExecutableSoftFail
	Name      string            `json:"name"`
	Steps     []Step            `json:"steps"`
	Variables map[string]string `json:"variables"`
}

type Step struct {
	Executable
	ExecutableSoftFail
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Data     json.RawMessage   `json:"data,omitempty"`
	SaveData map[string]string `json:"saveData,omitempty"`
	Expected json.RawMessage   `json:"expected,omitempty"`
}

type Executable struct {
	MaxDuration   int `json:"maxDuration"`
	MaxRetries    int `json:"maxRetries"`
	RetryInterval int `json:"retryInterval"`
	RetryCount    int `json:"retryCount,omitempty"`
}

type ExecutableSoftFail struct {
	SoftFail bool `json:"softFail"`
}
