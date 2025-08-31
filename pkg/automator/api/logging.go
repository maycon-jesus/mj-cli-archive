package api

import "time"

// log represents a single log entry with message, level, and timestamp
type log struct {
	// Message contains the log content
	Message string `json:"message"`

	// Level indicates the log severity (info, warning, error, etc.)
	Level string `json:"level"`

	// Timestamp records when the log entry was created
	Timestamp string `json:"timestamp"`
}

// Logger provides structured logging capabilities for workflow execution.
// It maintains a collection of log entries with different severity levels.
type Logger struct {
	// Logs contains all log entries in chronological order
	Logs []log `json:"logs"`
}

// newLogger creates a new Logger instance with an empty log collection
func newLogger() *Logger {
	return &Logger{
		Logs: make([]log, 0),
	}
}

// AddLog appends a new log entry with the specified message and level
func (l *Logger) AddLog(message, level string) {
	logEntry := log{
		Message:   message,
		Level:     level,
		Timestamp: time.Now().String(),
	}
	l.Logs = append(l.Logs, logEntry)
}

// GetLogs returns all log entries
func (l *Logger) GetLogs() []log {
	return l.Logs
}