package xspf

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadXSPF(t *testing.T) {
	factory := NewTestFactory(t.Name())

	playlist := factory.CreateTestXSPFPlaylist()

	filePath, err := factory.WriteXMLFile(playlist)
	assert.NoError(t, err)

	resultPlaylist, err := ReadXSPF(filePath)
	assert.NoError(t, err)

	assert.Equal(t, "Test Playlist", resultPlaylist.Title)
	assert.Equal(t, filePath, resultPlaylist.FilePath)
	assert.Equal(t, 3, len(resultPlaylist.TracksDir))
}

func TestReadXSPF_FileNotFound(t *testing.T) {
	_, err := ReadXSPF("/path/to/nonexistent/file.xspf")
	assert.Error(t, err)
}
