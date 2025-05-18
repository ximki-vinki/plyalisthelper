package logger

import (
	"fmt"
	"os"
	"plyalisthelper/internal/models"
	"sync"
	"time"
)

// TODO заменить на чтение файлов
type LogStats struct {
	Total     int `json:"total"`     // Общее количество операций
	Completed int `json:"completed"` // Успешно завершенные операции
	Failed    int `json:"failed"`    // Операции с ошибками
}

type LogObserver interface {
	OnNewLog(entry models.LogEntry)
	OnStatsUpdate(stats LogStats)
}

type ObservableLogger struct {
	mu        sync.Mutex
	logs      []models.LogEntry
	stats     LogStats
	observers []LogObserver
}

func NewObservableLogger() *ObservableLogger {
	return &ObservableLogger{
		logs:      make([]models.LogEntry, 0),
		observers: make([]LogObserver, 0),
	}
}

func (l *ObservableLogger) AddObserver(observer LogObserver) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.observers = append(l.observers, observer)
}

// ?
func (l *ObservableLogger) RemoveObserver(observer LogObserver) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, obs := range l.observers {
		if obs == observer {
			l.observers = append(l.observers[:i], l.observers[i+1:]...)
			break
		}
	}
}

func (l *ObservableLogger) notifyNewLog(entry models.LogEntry) {
	observers := l.getObservers()
	for _, observer := range observers {
		observer.OnNewLog(entry)
	}
}

func (l *ObservableLogger) notifyStatsUpdate() {
	observers := l.getObservers()
	stats := l.GetStats()
	for _, observer := range observers {
		observer.OnStatsUpdate(stats)
	}
}

func (l *ObservableLogger) getObservers() []LogObserver {
	l.mu.Lock()
	defer l.mu.Unlock()

	observers := make([]LogObserver, len(l.observers))
	copy(observers, l.observers)
	return observers
}
func (l *ObservableLogger) log(level models.LogLevel, message string) {
	// Создаем запись лога
	entry := models.LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
	}

	// Блокируем мьютекс только для обновления данных
	l.mu.Lock()
	l.logs = append(l.logs, entry)
	l.stats.Total++

	switch level {
	case models.LogLevelInfo:
		l.stats.Completed++
	case models.LogLevelError:
		l.stats.Failed++
	}

	// Создаем копию наблюдателей для уведомления
	observers := make([]LogObserver, len(l.observers))
	copy(observers, l.observers)

	// Получаем копию статистики
	stats := l.stats

	// Освобождаем мьютекс перед уведомлением наблюдателей
	l.mu.Unlock()

	// Уведомляем наблюдателей без блокировки мьютекса
	for _, observer := range observers {
		observer.OnNewLog(entry)
		observer.OnStatsUpdate(stats)
	}
}

func (l *ObservableLogger) Info(message string) {
	l.log(models.LogLevelInfo, message)
}

func (l *ObservableLogger) Warning(message string) {
	l.log(models.LogLevelWarning, message)
}

func (l *ObservableLogger) Error(message string) {
	l.log(models.LogLevelError, message)
}

func (l *ObservableLogger) GetLogs() []models.LogEntry {
	l.mu.Lock()
	defer l.mu.Unlock()

	logsCopy := make([]models.LogEntry, len(l.logs))
	copy(logsCopy, l.logs)

	return logsCopy
}

func (l *ObservableLogger) GetStats() LogStats {
	l.mu.Lock()
	defer l.mu.Unlock()
	statsCopy := l.stats
	return statsCopy
}

func (l *ObservableLogger) ResetStats() {
	l.mu.Lock()
	l.stats = LogStats{}
	l.mu.Unlock()

	// Уведомляем наблюдателей вне блокировки
	l.notifyStatsUpdate()
}

func (l *ObservableLogger) SaveLogsToFile(filePath string) error {
	logs := l.GetLogs() // Получаем копию логов

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, entry := range logs {
		logStr := fmt.Sprintf("%s [%s] %s\n",
			entry.Timestamp.Format("2006-01-02 15:04:05"),
			entry.Level,
			entry.Message)

		_, err := file.WriteString(logStr)
		if err != nil {
			return err
		}
	}

	return nil
}

func (l *ObservableLogger) ClearLogs() {
	l.mu.Lock()
	l.logs = make([]models.LogEntry, 0)
	l.mu.Unlock()
}
