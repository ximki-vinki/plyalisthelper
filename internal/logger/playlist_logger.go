package logger

import "plyalisthelper/internal/models"

type PlaylistLogger struct {
	Playlist *models.Playlist
}

func NewPlaylistLogger(playlist *models.Playlist) *PlaylistLogger {
	return &PlaylistLogger{Playlist: playlist}
}

func (l *PlaylistLogger) Info(message string) {
	if l.Playlist != nil {
		l.Playlist.AddLog(models.LogLevelInfo, message)
	}
}

func (l *PlaylistLogger) Warning(message string) {
	if l.Playlist != nil {
		l.Playlist.AddLog(models.LogLevelWarning, message)
	}
}

func (l *PlaylistLogger) Error(message string) {
	if l.Playlist != nil {
		l.Playlist.AddLog(models.LogLevelError, message)
	}
}
