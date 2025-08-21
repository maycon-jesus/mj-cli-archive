package api

import "time"

type Logger interface {
	AddLog(message, level string)
	GetLogs() []log
}

type log struct {
	Message   string `json:"message"`
	Level     string `json:"level"`
	Timestamp string `json:"timestamp"`
}

type logger struct {
	Logs []log `json:"logs"`
}

func NewLogger() Logger {
	return &logger{
		Logs: make([]log, 0),
	}
}

func (l *logger) AddLog(message, level string) {
	log := log{
		Message:   message,
		Level:     level,
		Timestamp: time.Now().String(), // Assume this function returns the current timestamp as a string
	}
	l.Logs = append(l.Logs, log)
}

func (l *logger) GetLogs() []log {
	return l.Logs
}
