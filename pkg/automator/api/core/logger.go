package core

import (
	"fmt"
	"time"
)

// Logger handles logging for automator components
type Logger struct {
	entries []LogEntry
}

// LogEntry represents a single log entry
type LogEntry struct {
	Message   string    `json:"message"`
	Level     LogLevel  `json:"level"`
	Timestamp time.Time `json:"timestamp"`
}

// LogLevel represents the severity level of a log entry
type LogLevel string

const (
	LogLevelDebug   LogLevel = "debug"
	LogLevelInfo    LogLevel = "info"
	LogLevelWarning LogLevel = "warning"
	LogLevelError   LogLevel = "error"
)

// NewLogger creates a new logger instance
func NewLogger() *Logger {
	return &Logger{
		entries: make([]LogEntry, 0),
	}
}

// Log adds a new log entry with the specified level
func (l *Logger) Log(level LogLevel, message string, args ...interface{}) {
	formattedMessage := message
	if len(args) > 0 {
		formattedMessage = fmt.Sprintf(message, args...)
	}

	entry := LogEntry{
		Message:   formattedMessage,
		Level:     level,
		Timestamp: time.Now(),
	}
	l.entries = append(l.entries, entry)
}

// Debug logs a debug message
func (l *Logger) Debug(message string, args ...interface{}) {
	l.Log(LogLevelDebug, message, args...)
}

// Info logs an info message
func (l *Logger) Info(message string, args ...interface{}) {
	l.Log(LogLevelInfo, message, args...)
}

// Warning logs a warning message
func (l *Logger) Warning(message string, args ...interface{}) {
	l.Log(LogLevelWarning, message, args...)
}

// Error logs an error message
func (l *Logger) Error(message string, args ...interface{}) {
	l.Log(LogLevelError, message, args...)
}

// GetEntries returns all log entries
func (l *Logger) GetEntries() []LogEntry {
	return l.entries
}

// Clear removes all log entries
func (l *Logger) Clear() {
	l.entries = l.entries[:0]
}
