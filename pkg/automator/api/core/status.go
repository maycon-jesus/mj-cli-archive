package core

// ExecutionStatus represents the current state of an executable component
type ExecutionStatus string

const (
	StatusPending ExecutionStatus = "pending"
	StatusRunning ExecutionStatus = "running"
	StatusSuccess ExecutionStatus = "success"
	StatusFailed  ExecutionStatus = "failed"
)

// String returns the string representation of the status
func (s ExecutionStatus) String() string {
	return string(s)
}

// IsTerminal returns true if the status represents a completed execution
func (s ExecutionStatus) IsTerminal() bool {
	return s == StatusSuccess || s == StatusFailed
}

// IsSuccessful returns true if the status represents successful completion
func (s ExecutionStatus) IsSuccessful() bool {
	return s == StatusSuccess
}

// IsFailed returns true if the status represents failed completion
func (s ExecutionStatus) IsFailed() bool {
	return s == StatusFailed
}
