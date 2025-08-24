package api

import "time"

// Status constants define the possible states of an executable operation
var (
	// STATUS_PENDING indicates the operation is waiting to start
	STATUS_PENDING = "pending"
	// STATUS_RUNNING indicates the operation is currently executing
	STATUS_RUNNING = "running"
	// STATUS_SUCCESS indicates the operation completed successfully
	STATUS_SUCCESS = "success"
	// STATUS_FAILED indicates the operation failed with an error
	STATUS_FAILED = "failed"
)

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
	Logger Logger `json:"logger,omitempty"`
}

// GetStatus returns the current status of the executable operation
func (e *ExecutableBase) GetStatus() string {
	return e.Status
}

// setStatus is an internal method to update the operation status
func (e *ExecutableBase) setStatus(status string) {
	e.Status = status
}

// SetStatusPending marks the operation as pending (waiting to start)
func (e *ExecutableBase) SetStatusPending() {
	e.setStatus(STATUS_PENDING)
}

// SetStatusRunning marks the operation as running and records the start time
func (e *ExecutableBase) SetStatusRunning() {
	e.setStatus(STATUS_RUNNING)
	e.StartTimestamp = time.Now().Unix()
}

// SetStatusSuccess marks the operation as successfully completed and records the end time
func (e *ExecutableBase) SetStatusSuccess() {
	e.setStatus(STATUS_SUCCESS)
	e.EndTimestamp = time.Now().Unix()
}

// SetStatusFailed marks the operation as failed, records the error and end time
func (e *ExecutableBase) SetStatusFailed(err error) {
	e.setStatus(STATUS_FAILED)
	e.Error = err.Error()
	e.EndTimestamp = time.Now().Unix()
}

// GetStartTimestamp returns the Unix timestamp when the operation started
func (e *ExecutableBase) GetStartTimestamp() int64 {
	return e.StartTimestamp
}

// GetEndTimestamp returns the Unix timestamp when the operation ended
func (e *ExecutableBase) GetEndTimestamp() int64 {
	return e.EndTimestamp
}

// GetError returns the error message if the operation failed
func (e *ExecutableBase) GetError() string {
	return e.Error
}

// SetLogger assigns a logger instance to the executable operation
func (e *ExecutableBase) SetLogger(logger Logger) {
	e.Logger = logger
}

// GetLogger returns the logger instance associated with this operation
func (e *ExecutableBase) GetLogger() Logger {
	return e.Logger
}

// Executable extends ExecutableBase with retry and timeout capabilities.
// It provides configurable execution limits and automatic retry functionality.
type Executable struct {
	ExecutableBase
	// MaxDuration defines the maximum execution time in seconds (0 = no timeout)
	MaxDuration int `json:"maxDuration"`
	// MaxRetries defines the maximum number of retry attempts
	MaxRetries int `json:"maxRetries"`
	// RetryInterval defines the wait time between retries in seconds
	RetryInterval int `json:"retryInterval"`
	// RetryCount tracks the current number of retry attempts
	RetryCount int `json:"retryCount,omitempty"`
}

// GetMaxDuration returns the maximum allowed execution time in seconds
func (e *Executable) GetMaxDuration() int {
	return e.MaxDuration
}

// GetMaxRetries returns the maximum number of retry attempts allowed
func (e *Executable) GetMaxRetries() int {
	return e.MaxRetries
}

// GetRetryInterval returns the wait time between retries in seconds
func (e *Executable) GetRetryInterval() int {
	return e.RetryInterval
}

// GetRetryCount returns the current number of retry attempts
func (e *Executable) GetRetryCount() int {
	return e.RetryCount
}

// IncrementRetryCount increases the retry counter by one
func (e *Executable) IncrementRetryCount() {
	e.RetryCount++
}

// Timeout returns a channel that will receive a signal after the maximum duration expires.
// Returns nil if no timeout is configured (MaxDuration <= 0).
func (e *Executable) Timeout() <-chan time.Time {
	if e.MaxDuration <= 0 {
		return nil
	}
	return time.After(time.Duration(e.MaxDuration) * time.Second)
}
