package xspf

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadXSPF(testData *testing.T) {
	factory := NewTestFactory(testData.Name())

	playlist := factory.CreateTestXSPFPlaylist()

	filePath, err := factory.WriteXMLFile(playlist)
	assert.NoError(testData, err)

	resultPlaylist, err := ReadXSPF(filePath)
	assert.NoError(testData, err)

	assert.Equal(testData, "Test Playlist", resultPlaylist.Title)
	assert.Equal(testData, filePath, resultPlaylist.FilePath)
	assert.Equal(testData, 3, len(resultPlaylist.TracksDir))
}

func TestReadXSPF_FileNotFound(t *testing.T) {
	_, err := ReadXSPF("/path/to/nonexistent/file.xspf")
	assert.Error(t, err)
}
