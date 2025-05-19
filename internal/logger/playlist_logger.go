package logger

import (
	"plyalisthelper/internal/models"
	"time"
)

type PlaylistLogger struct {
	playlist  *models.Playlist
	observers []LogObserver
}

func NewPlaylistLogger(playlist *models.Playlist) *PlaylistLogger {
	return &PlaylistLogger{playlist: playlist, observers: []LogObserver{}}
}

func (l *PlaylistLogger) Info(message string) {
	l.log(models.LogLevelInfo, message)
}

func (l *PlaylistLogger) Warning(message string) {
	l.log(models.LogLevelWarning, message)
}

func (l *PlaylistLogger) Error(message string) {
	l.log(models.LogLevelError, message)
}

func (l *PlaylistLogger) log(level models.LogLevel, message string) {
	logEntry := models.LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
	}

	l.playlist.AddLog(level, message)
	l.notifyObservers(logEntry)
}

func (l *PlaylistLogger) AddObserver(observer LogObserver) {
	l.observers = append(l.observers, observer)
}

func (l *PlaylistLogger) notifyObservers(entry models.LogEntry) {
	for _, observer := range l.observers {
		observer.OnNewLog(entry)
	}
}

// GetLogs возвращает все записи логов из плейлиста
func (l *PlaylistLogger) GetLogs() []models.LogEntry {
	if l.playlist != nil {
		return l.playlist.Logs
	}
	return []models.LogEntry{}
}
