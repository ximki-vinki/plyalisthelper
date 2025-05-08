package models

import (
	"errors"
	"strings"
)

// Playlist represents information about a playlist, including its title,
// list of tracks, the playlist file path, and the working directory for files.
//
// Fields:
//   - Title: The title of the playlist.
//   - Tracks: A list of Track objects representing audio tracks in the playlist.
//   - FilePath: The path to the playlist file.
//   - TracksDir: Array of directories containing track files.
//   - WorkingDir: The common working directory for all tracks, if one exists.
type Playlist struct {
	Title      string
	Tracks     []*Track
	FilePath   string
	TracksDir  []string
	WorkingDir string
}

func (p *Playlist) SetWorkingDir(newWorkingDir string) error {
	if strings.Contains(p.WorkingDir, "Не удалось определить") {
		return errors.New("невозможно установить рабочую директорию: треки находятся в разных директориях")
	}

	p.WorkingDir = newWorkingDir
	return nil
}
