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
	Timeout() <-chan bool
	SetStatusPending()
	SetStatusRunning()
	SetStatusSuccess()
	SetStatusFailed(error)
	SetLogger(logger Logger)
	GetLogger() Logger
}

// Minimal API types used by runners and automator to avoid circular imports.
type Step struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	MaxDuration int    `json:"maxDuration,omitempty"` // Timeout in seconds
	// Retry    int               `json:"retry,omitempty"`   // Number of retries
	// Interval int               `json:"interval,omitempty"` // Interval between retries in seconds
	Data     json.RawMessage   `json:"data,omitempty"`
	SaveData map[string]string `json:"saveData,omitempty"`

	// Internal fields
	StartTimestamp int64  `json:"startTimestamp,omitempty"`
	EndTimestamp   int64  `json:"endTimestamp,omitempty"`
	Status         string `json:"status,omitempty"` // pending, running, success, failed
	Logger         Logger `json:"logger,omitempty"`
	Error          string `json:"error,omitempty"`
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

func (s *Step) Timeout() <-chan bool {
	if s.MaxDuration <= 0 {
		return nil
	}
	timeout := make(chan bool, 1)
	go func() {
		time.Sleep(time.Duration(s.MaxDuration) * time.Second)
		timeout <- true
	}()
	return timeout
}

func (s *Step) SetStatusPending() {
	s.Status = "pending"
}

func (s *Step) SetStatusRunning() {
	s.Status = "running"
	s.StartTimestamp = time.Now().Unix()
}

func (s *Step) SetStatusSuccess() {
	s.Status = "success"
	s.EndTimestamp = time.Now().Unix()
}

func (s *Step) SetStatusFailed(err error) {
	s.Status = "failed"
	s.Error = err.Error()
	s.EndTimestamp = time.Now().Unix()
}

func (s *Step) SetLogger(logger Logger) {
	s.Logger = logger
}

func (s *Step) GetLogger() Logger {
	return s.Logger
}

type StepRunner func(ctx ContextInterface) ([]string, error)

type StepRunnerFactory struct {
	Type    string
	Execute StepRunner
}
