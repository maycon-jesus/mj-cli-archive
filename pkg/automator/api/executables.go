package api

import "time"

// ExecutableBase provides the foundation for executable operations with status tracking.
// It manages execution state, timestamps, error handling, and logging capabilities.
type ExecutableBase struct {
	// Status represents the current state of the operation (pending, running, success, failed)
	Status string `json:"status,omitempty"`

	// StartTimestamp records when the operation began (Unix timestamp)
	StartTimestamp int64 `json:"startTimestamp,omitempty"`

	// EndTimestamp records when the operation completed (Unix timestamp)
	EndTimestamp int64 `json:"endTimestamp,omitempty"`

	// Error contains the error message if the operation failed
	Error string `json:"error,omitempty"`

	// Logger provides logging capabilities for the operation
	Logger *Logger `json:"logger,omitempty"`
}

// NewExecutableBase creates a new ExecutableBase with default values
func NewExecutableBase() ExecutableBase {
	return ExecutableBase{
		Status: STATUS_PENDING,
		Logger: newLogger(),
	}
}

// GetStatus returns the current status of the executable operation
func (e *ExecutableBase) GetStatus() string {
	return e.Status
}

// setStatus updates the operation status to the specified value
func (e *ExecutableBase) setStatus(status string) {
	e.Status = status
}

// Start marks the operation as running and records the start time
func (e *ExecutableBase) Start() {
	e.setStatus(STATUS_RUNNING)
	e.StartTimestamp = time.Now().Unix()
}

// Finish marks the operation as completed with success or failure status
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

// GetStartTimestamp returns when the operation started
func (e *ExecutableBase) GetStartTimestamp() int64 {
	return e.StartTimestamp
}

// GetEndTimestamp returns when the operation completed
func (e *ExecutableBase) GetEndTimestamp() int64 {
	return e.EndTimestamp
}

// GetError returns the error message if the operation failed
func (e *ExecutableBase) GetError() string {
	return e.Error
}

// SetLogger assigns a logger instance to this executable
func (e *ExecutableBase) SetLogger(logger *Logger) {
	e.Logger = logger
}

// GetLogger returns the logger instance for this executable
func (e *ExecutableBase) GetLogger() *Logger {
	return e.Logger
}

// setupExecutableBase initializes default values for the executable base
func (e *ExecutableBase) setupExecutableBase() {
	if e.Status == "" {
		e.Status = STATUS_PENDING
	}
	if e.Logger == nil {
		e.Logger = newLogger()
	}
}

// Executable extends ExecutableBase with retry and timeout capabilities.
// It provides configurable execution limits and automatic retry functionality.
type Executable[T any] struct {
	ExecutableBase

	// MaxDuration defines the maximum execution time in seconds (0 = no timeout)
	MaxDuration int `json:"maxDuration"`

	// MaxRetries defines the maximum number of retry attempts
	MaxRetries int `json:"maxRetries"`

	// RetryInterval defines the wait time between retries in seconds
	RetryInterval int `json:"retryInterval"`

	// RetryCount tracks the current number of retry attempts
	RetryCount int `json:"retryCount,omitempty"`

	// Runs contains the execution history for this executable
	Runs []*T `json:"runs"`
}

// NewExecutable creates a new Executable with default values
func NewExecutable[R any]() Executable[R] {
	return Executable[R]{
		ExecutableBase: NewExecutableBase(),
		Runs:           make([]*R, 0),
	}
}

// GetMaxDuration returns the maximum execution time in seconds
func (e *Executable[R]) GetMaxDuration() int {
	return e.MaxDuration
}

// GetMaxRetries returns the maximum number of retry attempts
func (e *Executable[R]) GetMaxRetries() int {
	return e.MaxRetries
}

// GetRetryInterval returns the wait time between retries in seconds
func (e *Executable[R]) GetRetryInterval() int {
	return e.RetryInterval
}

// GetRetryCount returns the current number of retry attempts
func (e *Executable[R]) GetRetryCount() int {
	return e.RetryCount
}

// IncrementRetryCount increases the retry counter by one
func (e *Executable[R]) IncrementRetryCount() {
	e.RetryCount++
}

// Timeout returns a channel that will receive a signal after the maximum duration expires.
// Returns nil if no timeout is configured (MaxDuration <= 0).
func (e *Executable[R]) Timeout() <-chan time.Time {
	if e.MaxDuration <= 0 {
		return nil
	}
	return time.After(time.Duration(e.MaxDuration) * time.Second)
}

// GetRuns returns all execution runs for this executable
func (e *Executable[R]) GetRuns() []*R {
	return e.Runs
}

// GetLastRun returns the most recent execution run, or nil if no runs exist
func (e *Executable[R]) GetLastRun() *R {
	if len(e.Runs) == 0 {
		return nil
	}
	return e.Runs[len(e.Runs)-1]
}

// AddRun appends a new execution run to the history
func (e *Executable[R]) AddRun(run *R) {
	e.Runs = append(e.Runs, run)
}

// setupExecutable initializes default values for the executable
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

// ExecutableSoftFail provides soft failure capability for executable operations.
// When SoftFail is true, failures are logged but do not stop execution.
type ExecutableSoftFail struct {
	// SoftFail indicates whether failures should be treated as warnings
	SoftFail bool `json:"softFail"`
}

// GetSoftFail returns whether soft failure mode is enabled
func (e *ExecutableSoftFail) GetSoftFail() bool {
	return e.SoftFail
}

// DEPRECATED: SetStatusPending - use Start() and Finish() instead
func (e *ExecutableBase) SetStatusPending() {
	e.setStatus(STATUS_PENDING)
}

// DEPRECATED: SetStatusRunning - use Start() and Finish() instead
func (e *ExecutableBase) SetStatusRunning() {
	e.setStatus(STATUS_RUNNING)
	e.StartTimestamp = time.Now().Unix()
}

// DEPRECATED: SetStatusSuccess - use Start() and Finish() instead
func (e *ExecutableBase) SetStatusSuccess() {
	e.setStatus(STATUS_SUCCESS)
	e.EndTimestamp = time.Now().Unix()
}

// DEPRECATED: SetStatusFailed - use Start() and Finish() instead
func (e *ExecutableBase) SetStatusFailed(err error) {
	e.setStatus(STATUS_FAILED)
	e.Error = err.Error()
	e.EndTimestamp = time.Now().Unix()
}