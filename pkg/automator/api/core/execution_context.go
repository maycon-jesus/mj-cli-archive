package core

import (
	"fmt"
	"time"
)

// ExecutionContext holds timing and status information for executable components
type ExecutionContext struct {
	Status         ExecutionStatus `json:"status"`
	StartTime      time.Time       `json:"startTime,omitempty"`
	EndTime        time.Time       `json:"endTime,omitempty"`
	Error          string          `json:"error,omitempty"`
	Logger         *Logger         `json:"logger,omitempty"`
	MaxDuration    time.Duration   `json:"maxDuration,omitempty"`
	MaxRetries     int             `json:"maxRetries"`
	RetryInterval  time.Duration   `json:"retryInterval,omitempty"`
	CurrentRetries int             `json:"currentRetries"`
}

// NewExecutionContext creates a new execution context
func NewExecutionContext() ExecutionContext {
	return ExecutionContext{
		Status: StatusPending,
		Logger: NewLogger(),
	}
}

// Start marks the execution as started
func (ctx *ExecutionContext) Start() {
	ctx.Status = StatusRunning
	ctx.StartTime = time.Now()
}

// Succeed marks the execution as successful
func (ctx *ExecutionContext) Succeed() {
	ctx.Status = StatusSuccess
	ctx.EndTime = time.Now()
}

// Fail marks the execution as failed with an error
func (ctx *ExecutionContext) Fail(err error) {
	ctx.Status = StatusFailed
	ctx.EndTime = time.Now()
	if err != nil {
		ctx.Error = err.Error()
	}
}

// Duration returns the execution duration if completed
func (ctx *ExecutionContext) Duration() time.Duration {
	if ctx.Status.IsTerminal() && !ctx.EndTime.IsZero() {
		return ctx.EndTime.Sub(ctx.StartTime)
	}
	return 0
}

// CanRetry returns true if the execution can be retried
func (ctx *ExecutionContext) CanRetry() bool {
	return ctx.CurrentRetries < ctx.MaxRetries
}

// IncrementRetries increments the retry counter
func (ctx *ExecutionContext) IncrementRetries() {
	ctx.CurrentRetries++
}

// HasTimeout returns true if a timeout is configured
func (ctx *ExecutionContext) HasTimeout() bool {
	return ctx.MaxDuration > 0
}

// CreateTimeoutChannel returns a channel that will receive a value when the timeout expires
func (ctx *ExecutionContext) CreateTimeoutChannel() <-chan time.Time {
	if !ctx.HasTimeout() {
		return nil
	}
	return time.After(ctx.MaxDuration)
}

// GetRetryInterval returns the retry interval
func (ctx *ExecutionContext) GetRetryInterval() time.Duration {
	return ctx.RetryInterval
}

// Validate checks if the execution context configuration is valid
func (ctx *ExecutionContext) Validate() error {
	if ctx.MaxRetries < 0 {
		return fmt.Errorf("maxRetries cannot be negative")
	}
	if ctx.RetryInterval < 0 {
		return fmt.Errorf("retryInterval cannot be negative")
	}
	if ctx.MaxDuration < 0 {
		return fmt.Errorf("maxDuration cannot be negative")
	}
	return nil
}
