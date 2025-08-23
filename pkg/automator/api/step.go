package api

import (
	"encoding/json"
	"time"
)

type StepInterface interface {
	GetName() string
	GetType() string
	GetData() json.RawMessage
	GetSaveData() map[string]string
	Timeout() <-chan time.Time
	SetStatusPending()
	SetStatusRunning()
	SetStatusSuccess()
	SetStatusFailed(error)
	SetLogger(logger Logger)
	GetLogger() Logger
}

// Minimal API types used by runners and automator to avoid circular imports.
type Step struct {
	Executable
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Data     json.RawMessage   `json:"data,omitempty"`
	SaveData map[string]string `json:"saveData,omitempty"`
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

func (s *Step) NewRun() *StepRun {
	s.IncrementRetryCount()
	run := &StepRun{
		ExecutableBase: ExecutableBase{
			Status: STATUS_PENDING,
			Logger: NewLogger(),
		},
	}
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

type StepRunner func(ctx ContextInterface) ([]string, error)

type StepRunnerFactory struct {
	Type    string
	Execute StepRunner
}
