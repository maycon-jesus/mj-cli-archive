package api

import "time"

var STATUS_PENDING = "pending"
var STATUS_RUNNING = "running"
var STATUS_SUCCESS = "success"
var STATUS_FAILED = "failed"

type ExecutableBase struct {
	Status         string `json:"status,omitempty"` // pending, running, success, failed
	StartTimestamp int64  `json:"startTimestamp,omitempty"`
	EndTimestamp   int64  `json:"endTimestamp,omitempty"`
	Error          string `json:"error,omitempty"`
	Logger         Logger `json:"logger,omitempty"`
}

func (e *ExecutableBase) GetStatus() string {
	return e.Status
}

func (e *ExecutableBase) setStatus(status string) {
	e.Status = status
}

func (e *ExecutableBase) SetStatusPending() {
	e.setStatus(STATUS_PENDING)
}

func (e *ExecutableBase) SetStatusRunning() {
	e.setStatus(STATUS_RUNNING)
	e.StartTimestamp = time.Now().Unix()
}

func (e *ExecutableBase) SetStatusSuccess() {
	e.setStatus(STATUS_SUCCESS)
	e.EndTimestamp = time.Now().Unix()
}

func (e *ExecutableBase) SetStatusFailed(err error) {
	e.setStatus(STATUS_FAILED)
	e.Error = err.Error()
	e.EndTimestamp = time.Now().Unix()
}

func (e *ExecutableBase) GetStartTimestamp() int64 {
	return e.StartTimestamp
}

func (e *ExecutableBase) GetEndTimestamp() int64 {
	return e.EndTimestamp
}

func (e *ExecutableBase) GetError() string {
	return e.Error
}

func (e *ExecutableBase) SetLogger(logger Logger) {
	e.Logger = logger
}
func (e *ExecutableBase) GetLogger() Logger {
	return e.Logger
}

type Executable struct {
	ExecutableBase
	MaxDuration   int `json:"maxDuration"`   // Timeout in seconds
	MaxRetries    int `json:"maxRetries"`    // Number of retries
	RetryInterval int `json:"retryInterval"` // Interval between retries in seconds
	RetryCount    int `json:"retryCount,omitempty"`
}

func (e *Executable) GetMaxDuration() int {
	return e.MaxDuration
}

func (e *Executable) GetMaxRetries() int {
	return e.MaxRetries
}

func (e *Executable) GetRetryInterval() int {
	return e.RetryInterval
}

func (e *Executable) GetRetryCount() int {
	return e.RetryCount
}

func (e *Executable) IncrementRetryCount() {
	e.RetryCount++
}

func (e *Executable) Timeout() <-chan time.Time {
	if e.MaxDuration <= 0 {
		return nil
	}
	return time.After(time.Duration(e.MaxDuration) * time.Second)
}
