package logger

import (
	"fmt"
	"plyalisthelper/internal/models"
	"time"
)

// Пример реализации Observer
type ConsoleObserver struct{}

func (c *ConsoleObserver) OnNewLog(entry models.LogEntry) {
	fmt.Printf("[%s] %s: %s\n", entry.Timestamp.Format(time.RFC3339), entry.Level, entry.Message)
}
