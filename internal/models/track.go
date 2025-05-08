package models

import (
	"path/filepath"
)

// Track represents a single audio track in a playlist.
//
// Fields:
//   - FilePath: The absolute path to the audio file.
//   - Title: The title of the track (from metadata).
//   - Artist: The artist name (from metadata).
//   - Album: The album name (from metadata).
type Track struct {
	FilePath string
	Title    string
	Artist   string
	Album    string
}

// GetFileName returns the filename portion of the track's path without the directory.
func (t *Track) GetFileName() string {
	return filepath.Base(t.FilePath)
}

// GetRelativePath returns the path to the track relative to the working directory.
// If working directory is empty or not a parent of the track path, returns the full path.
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
