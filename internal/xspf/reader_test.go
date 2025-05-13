package xspf

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"plyalisthelper/internal/models"
)

func TestReadPlaylist(t *testing.T) {
	title := "Test Playlist"
	countTracks := 3
	factory := NewTestFactory(t.Name())

	trackPaths := factory.CreateTracksWithCommonPath()
	playlist := factory.CreatePlaylist(trackPaths)

	filePath, err := factory.CreateXSPFFile(playlist)
	assert.NoError(t, err)

	resultPlaylist, err := ReadPlaylist(filePath)
	assert.NoError(t, err)

	assert.Equal(t, title, resultPlaylist.Title)
	assert.Equal(t, filePath, resultPlaylist.FilePath)
	assert.Equal(t, countTracks, len(resultPlaylist.TracksDir))

	expectedWorkingDir := filepath.Join(factory.BaseDir, "music")
	assert.Equal(t, expectedWorkingDir, resultPlaylist.WorkingDir)
}

func TestReadPlaylist_FileNotFound(t *testing.T) {
	_, err := ReadPlaylist("/path/to/nonexistent/file.xspf")
	assert.Error(t, err)
}

func TestReadPlaylist_WithDifferentPaths(t *testing.T) {
	factory := NewTestFactory(t.Name())

	trackPaths := factory.CreateTracksWithDifferentPaths()
	playlist := factory.CreatePlaylist(trackPaths)

	filePath, err := factory.CreateXSPFFile(playlist)
	assert.NoError(t, err)

	resultPlaylist, err := ReadPlaylist(filePath)
	assert.NoError(t, err)

	assert.Equal(t, models.NoCommonPathMessage, resultPlaylist.WorkingDir)
}
