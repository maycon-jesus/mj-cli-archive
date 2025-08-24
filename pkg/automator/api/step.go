package api

import (
	"encoding/json"
)

// Minimal API types used by runners and automator to avoid circular imports.
type Step struct {
	Executable
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Data     json.RawMessage   `json:"data,omitempty"`
	SaveData map[string]string `json:"saveData,omitempty"`
	Expected json.RawMessage   `json:"expected,omitempty"`
	Runs     []*StepRun        `json:"runs,omitempty"`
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

func (s *Step) NewRun() *StepRun {
	s.IncrementRetryCount()
	run := newStepRun()
	s.Runs = append(s.Runs, run)
	return run
}

func (s *Step) GetRuns() []*StepRun {
	return s.Runs
}

func (s *Step) GetLastRun() *StepRun {
	if len(s.Runs) == 0 {
		return nil
	}
	return s.Runs[len(s.Runs)-1]
}
