package api

import "time"

type log struct {
	Message   string `json:"message"`
	Level     string `json:"level"`
	Timestamp string `json:"timestamp"`
}

type Logger struct {
	Logs []log `json:"logs"`
}

func newLogger() *Logger {
	return &Logger{
		Logs: make([]log, 0),
	}
}

func (l *Logger) AddLog(message, level string) {
	log := log{
		Message:   message,
		Level:     level,
		Timestamp: time.Now().String(), // Assume this function returns the current timestamp as a string
	}
	l.Logs = append(l.Logs, log)
}

func (l *Logger) GetLogs() []log {
	return l.Logs
}
