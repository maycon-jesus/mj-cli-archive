package api

import "encoding/json"

// Step represents a single executable operation within a workflow scenario.
// It combines execution capabilities with step-specific configuration and soft failure handling.
type Step struct {
	Executable[StepRun]
	ExecutableSoftFail

	// Name is the human-readable identifier for this step
	Name string `json:"name"`

	// Type identifies the step runner to use for execution
	Type string `json:"type"`

	// Data contains the step-specific configuration as raw JSON
	Data json.RawMessage `json:"data,omitempty"`

	// SaveData stores key-value pairs for data persistence across steps
	SaveData map[string]string `json:"saveData,omitempty"`

	// Expected defines the expected outcome configuration for validation
	Expected json.RawMessage `json:"expected,omitempty"`
}

// NewStep creates a new Step with default values
func NewStep() *Step {
	return &Step{
		Executable: NewExecutable[StepRun](),
		SaveData:   make(map[string]string),
	}
}

// GetName returns the human-readable name of the step
func (s *Step) GetName() string {
	return s.Name
}

// GetType returns the step type identifier used for runner selection
func (s *Step) GetType() string {
	return s.Type
}

// GetData returns the raw JSON configuration data for the step
func (s *Step) GetData() json.RawMessage {
	return s.Data
}

// GetSaveData returns key-value pairs for data persistence
func (s *Step) GetSaveData() map[string]string {
	return s.SaveData
}

// GetExpected returns the expected outcome configuration
func (s *Step) GetExpected() json.RawMessage {
	return s.Expected
}

// NewRun creates a new execution run for this step
func (s *Step) NewRun() *StepRun {
	s.IncrementRetryCount()
	run := newStepRun()
	s.AddRun(run)
	return run
}

// setup initializes default values for the step configuration
func (s *Step) setup() {
	s.setupExecutable()
	if s.Data == nil {
		s.Data = json.RawMessage([]byte("{}"))
	}
	if s.SaveData == nil {
		s.SaveData = make(map[string]string)
	}
	if s.Expected == nil {
		s.Expected = json.RawMessage([]byte("{}"))
	}
}