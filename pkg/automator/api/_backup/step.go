package api

import (
	"encoding/json"
)

type Step struct {
	Executable[StepRun]
	ExecutableSoftFail
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Data     json.RawMessage   `json:"data,omitempty"`
	SaveData map[string]string `json:"saveData,omitempty"`
	Expected json.RawMessage   `json:"expected,omitempty"`
}

func (s *Step) NewRun() *StepRun {
	s.IncrementRetryCount()
	run := newStepRun()
	s.AddRun(run)
	return run
}

func NewStep() *Step {
	return &Step{
		Executable: NewExecutable[StepRun](),
		SaveData:   make(map[string]string),
	}
}

func (s *Step) GetName() string {
	return s.Name
}

func (s *Step) GetType() string {
	return s.Type
}

func (s *Step) GetData() json.RawMessage {
	return s.Data
}

func (s *Step) GetSaveData() map[string]string {
	return s.SaveData
}

func (s *Step) GetExpected() json.RawMessage {
	return s.Expected
}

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
