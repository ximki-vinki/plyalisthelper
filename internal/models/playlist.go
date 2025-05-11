package models

import (
	"errors"
	"strings"
)

// NoCommonPathMessage is a message used when it's not possible to determine a common path for tracks
const NoCommonPathMessage = "Не удалось определить общий путь"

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
	if strings.Contains(p.WorkingDir, NoCommonPathMessage) {
		return errors.New("невозможно установить рабочую директорию: треки находятся в разных директориях")
	}

	// TODO это не должно быть.
	for _, track := range p.Tracks {
		if !strings.HasPrefix(track.FilePath, newWorkingDir) {
			return errors.New("невозможно установить рабочую директорию: не все треки находятся в этой директории")
		}
	}

	p.WorkingDir = newWorkingDir
	return nil
}
