package models

import (
	"errors"
	"strings"
	"time"
)

// NoCommonPathMessage is a message used when it's not possible to determine a common path for tracks
const NoCommonPathMessage = "Не удалось определить общий путь"

// Predefined errors for playlist operations
var (
	// ErrNoCommonPath is returned when tracks are located in different directories
	ErrNoCommonPath = errors.New("невозможно установить рабочую директорию: треки находятся в разных директориях")

	// ErrTracksOutsideDir is returned when not all tracks are located in the specified directory
	ErrTracksOutsideDir = errors.New("невозможно установить рабочую директорию: не все треки находятся в этой директории")
)

// Playlist represents information about a playlist, including its title,
// list of tracks, the playlist file path, and the working directory for files.
//
// Fields:
//   - Title: The title of the playlist.
//   - Tracks: A list of Track objects representing audio tracks in the playlist.
//   - FilePath: The path to the playlist file.
//   - WorkingDir: The common working directory for all tracks, if one exists.
type Playlist struct {
	Title      string
	Tracks     []*Track
	FilePath   string
	WorkingDir string
	Logs       []LogEntry
}

func (p *Playlist) SetWorkingDir(newWorkingDir string) error {
	if strings.Contains(p.WorkingDir, NoCommonPathMessage) {
		p.AddLog(LogLevelError, "Невозможно установить рабочую директорию: треки находятся в разных директориях")
		return ErrNoCommonPath
	}

	for i := range p.Tracks {
		p.Tracks[i].UpdateFilePath(p.WorkingDir, newWorkingDir)
	}

	p.WorkingDir = newWorkingDir
	p.AddLog(LogLevelInfo, "Установлена новая рабочая директория: "+newWorkingDir)

	return nil
}

func (p *Playlist) AddLog(level LogLevel, message string) {
	logEntry := LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
	}

	p.Logs = append(p.Logs, logEntry)
}

func (p *Playlist) GetLogsAsStrings() []string {
	result := make([]string, len(p.Logs))

	for i, entry := range p.Logs {
		result[i] = formatLogEntry(entry)
	}

	return result
}

func formatLogEntry(entry LogEntry) string {
	return entry.Timestamp.Format("2006-01-02 15:04:05") + " [" + string(entry.Level) + "] " + entry.Message
}
