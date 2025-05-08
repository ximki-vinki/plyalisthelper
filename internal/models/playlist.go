package models

import (
	"errors"
	"path/filepath"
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

// SetWorkingDir sets a new working directory for the playlist.
// Returns an error if the working directory is not valid or cannot be set.
func (p *Playlist) SetWorkingDir(newWorkingDir string) error {
	// Check if the current WorkingDir is a special message indicating no common path
	if strings.Contains(p.WorkingDir, "не удалось определить") {
		return errors.New("невозможно установить рабочую директорию: треки находятся в разных директориях")
	}

	// Validate that the new working directory is a valid directory
	for _, track := range p.Tracks {
		// Check if the track path starts with the new working directory
		if !strings.HasPrefix(track.FilePath, newWorkingDir) {
			return errors.New("невозможно установить рабочую директорию: не все треки находятся в этой директории")
		}
	}

	// Update the working directory
	p.WorkingDir = newWorkingDir

	// Update the TracksDir array
	p.TracksDir = make([]string, 0, len(p.Tracks))
	for _, track := range p.Tracks {
		dir := filepath.Dir(track.FilePath)
		p.TracksDir = append(p.TracksDir, dir)
	}

	return nil
}
