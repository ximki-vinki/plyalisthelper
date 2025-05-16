package models

import (
	"time"
)

type LogLevel string

const (
	LogLevelInfo LogLevel = "INFO"

	LogLevelWarning LogLevel = "WARNING"

	LogLevelError LogLevel = "ERROR"
)

type LogEntry struct {
	Timestamp time.Time

	Level LogLevel

	Message string
}
