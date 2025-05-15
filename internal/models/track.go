package models

import (
	"path/filepath"
	"strings"
)

// Track represents a single audio track in a playlist.
//
// Fields:
//   - FilePath: The absolute path to the audio file.
//   - Title: The title of the track (from metadata).
//   - Artist: The artist name (from metadata).
//   - Album: The album name (from metadata).
//   - TrackNumber: The track number (from metadata).
//   - Date: The release date (from metadata).
type Track struct {
	FilePath    string
	Title       string
	Artist      string
	Album       string
	TrackNumber string
	Date        string
}

func (t *Track) UpdateFilePath(oldDir, newDir string) {
	if !strings.HasPrefix(t.FilePath, oldDir) {
		return
	}

	relPath, err := filepath.Rel(oldDir, t.FilePath)
	if err != nil {
		return
	}

	t.FilePath = filepath.Join(newDir, relPath)
}

func (t *Track) GetFileName() string {
	return filepath.Base(t.FilePath)
}

func (t *Track) GetRelativePath(workingDir string) string {
	if workingDir == "" {
		return t.FilePath
	}

	rel, err := filepath.Rel(workingDir, t.FilePath)
	if err != nil {
		return t.FilePath
	}

	return rel
}
