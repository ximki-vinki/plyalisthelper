package xspf

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"plyalisthelper/internal/models"
)

func TestReadXSPF(t *testing.T) {
	factory := NewTestFactory(t.Name())

	trackPaths := factory.CreateTracksWithCommonPath()
	playlist := factory.CreateXSPFPlaylist(trackPaths)

	filePath, err := factory.WriteXMLFile(playlist)
	assert.NoError(t, err)

	resultPlaylist, err := ReadXSPF(filePath)
	assert.NoError(t, err)

	assert.Equal(t, "Test Playlist", resultPlaylist.Title)
	assert.Equal(t, filePath, resultPlaylist.FilePath)
	assert.Equal(t, 3, len(resultPlaylist.TracksDir))

	expectedWorkingDir := filepath.Join(factory.BaseDir, "music")
	assert.Equal(t, expectedWorkingDir, resultPlaylist.WorkingDir)
}

func TestReadXSPF_FileNotFound(t *testing.T) {
	_, err := ReadXSPF("/path/to/nonexistent/file.xspf")
	assert.Error(t, err)
}

func TestReadXSPF_WithDifferentPaths(t *testing.T) {
	factory := NewTestFactory(t.Name())

	trackPaths := factory.CreateTracksWithDifferentPaths()
	playlist := factory.CreateXSPFPlaylist(trackPaths)

	filePath, err := factory.WriteXMLFile(playlist)
	assert.NoError(t, err)

	resultPlaylist, err := ReadXSPF(filePath)
	assert.NoError(t, err)

	assert.Equal(t, models.NoCommonPathMessage, resultPlaylist.WorkingDir)
}
