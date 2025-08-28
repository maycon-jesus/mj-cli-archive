package api

import "time"

var (
	STATUS_PENDING = "pending"
	STATUS_RUNNING = "running"
	STATUS_SUCCESS = "success"
	STATUS_FAILED  = "failed"
)

type ExecutableBase struct {
	Status         string  `json:"status,omitempty"`
	StartTimestamp int64   `json:"startTimestamp,omitempty"`
	EndTimestamp   int64   `json:"endTimestamp,omitempty"`
	Error          string  `json:"error,omitempty"`
	Logger         *Logger `json:"logger,omitempty"`
}

func NewExecutableBase() ExecutableBase {
	return ExecutableBase{
		Status: STATUS_PENDING,
		Logger: newLogger(),
	}
}

func (e *ExecutableBase) GetStatus() string {
	return e.Status
}

func (e *ExecutableBase) setStatus(status string) {
	e.Status = status
}

func (e *ExecutableBase) Start() {
	e.setStatus(STATUS_RUNNING)
	e.StartTimestamp = time.Now().Unix()
}

func (e *ExecutableBase) Finish(success bool, err error) {
	if success {
		e.setStatus(STATUS_SUCCESS)
	} else {
		e.setStatus(STATUS_FAILED)
		if err != nil {
			e.Error = err.Error()
		}
	}
	e.EndTimestamp = time.Now().Unix()
}

// DEPRECATED: use Start() and Finish() instead
func (e *ExecutableBase) SetStatusPending() {
	e.setStatus(STATUS_PENDING)
}

// DEPRECATED: use Start() and Finish() instead
func (e *ExecutableBase) SetStatusRunning() {
	e.setStatus(STATUS_RUNNING)
	e.StartTimestamp = time.Now().Unix()
}

// DEPRECATED: use Start() and Finish() instead
func (e *ExecutableBase) SetStatusSuccess() {
	e.setStatus(STATUS_SUCCESS)
	e.EndTimestamp = time.Now().Unix()
}

// DEPRECATED: use Start() and Finish() instead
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

func (e *ExecutableBase) SetLogger(logger *Logger) {
	e.Logger = logger
}

func (e *ExecutableBase) GetLogger() *Logger {
	return e.Logger
}

func (e *ExecutableBase) setupExecutableBase() {
	if e.Status == "" {
		e.Status = STATUS_PENDING
	}
	if e.Logger == nil {
		e.Logger = newLogger()
	}
}

type Executable[T any] struct {
	ExecutableBase
	MaxDuration   int  `json:"maxDuration"`
	MaxRetries    int  `json:"maxRetries"`
	RetryInterval int  `json:"retryInterval"`
	RetryCount    int  `json:"retryCount"`
	Runs          []*T `json:"runs"`
}

func NewExecutable[R any]() Executable[R] {
	return Executable[R]{
		ExecutableBase: NewExecutableBase(),
		Runs:           make([]*R, 0),
	}
}

func (e *Executable[R]) GetMaxDuration() int {
	return e.MaxDuration
}

func (e *Executable[R]) GetMaxRetries() int {
	return e.MaxRetries
}

func (e *Executable[R]) GetRetryInterval() int {
	return e.RetryInterval
}

func (e *Executable[R]) GetRetryCount() int {
	return e.RetryCount
}

func (e *Executable[R]) IncrementRetryCount() {
	e.RetryCount++
}

func (e *Executable[R]) Timeout() <-chan time.Time {
	if e.MaxDuration <= 0 {
		return nil
	}
	return time.After(time.Duration(e.MaxDuration) * time.Second)
}

func (e *Executable[R]) GetRuns() []*R {
	return e.Runs
}

func (e *Executable[R]) GetLastRun() *R {
	if len(e.Runs) == 0 {
		return nil
	}
	return e.Runs[len(e.Runs)-1]
}

func (e *Executable[R]) AddRun(run *R) {
	e.Runs = append(e.Runs, run)
}

func (e *Executable[R]) setupExecutable() {
	e.setupExecutableBase()
	if e.MaxRetries < 0 {
		e.MaxRetries = 0
	}
	if e.RetryInterval < 0 {
		e.RetryInterval = 0
	}
	if e.Runs == nil {
		e.Runs = make([]*R, 0)
	}
}

type ExecutableSoftFail struct {
	SoftFail bool `json:"softFail"`
}

func (e *ExecutableSoftFail) GetSoftFail() bool {
	return e.SoftFail
}
