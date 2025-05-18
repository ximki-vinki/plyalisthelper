package logger

import "plyalisthelper/internal/models"

type PlaylistLogger struct {
	playlist *models.Playlist
}

func NewPlaylistLogger(playlist *models.Playlist) *PlaylistLogger {
	return &PlaylistLogger{playlist: playlist}
}

func (l *PlaylistLogger) Info(message string) {
	l.playlist.AddLog(models.LogLevelInfo, message)
}

func (l *PlaylistLogger) Warning(message string) {
	l.playlist.AddLog(models.LogLevelWarning, message)
}

func (l *PlaylistLogger) Error(message string) {
	l.playlist.AddLog(models.LogLevelError, message)
}

func (l *PlaylistLogger) SetObserver(observer models.LogObserver) {
	l.playlist.SetObserver(observer)
}

func WithObserver(log Logger, observer models.LogObserver) Logger {
	if pl, ok := log.(*PlaylistLogger); ok {
		pl.SetObserver(observer)
	}
	return log
}
