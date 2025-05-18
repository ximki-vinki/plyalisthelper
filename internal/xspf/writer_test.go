package xspf

import (
	"os"
	"plyalisthelper/internal/logger"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSavePlaylist(t *testing.T) {
	factory := NewTestFactory(t.Name())

	trackPaths := factory.CreateTracksWithCommonPath()
	playlist := factory.CreatePlaylist(trackPaths)

	filePath, err := factory.CreateXSPFFile(playlist)
	assert.NoError(t, err)

	nullLogger := logger.GetNullLogger()

	resultPlaylist, err := ReadPlaylist(filePath, nullLogger)
	assert.NoError(t, err)

	err = SavePlaylist(resultPlaylist)
	assert.NoError(t, err)

	_, err = os.Stat(filePath)
	assert.NoError(t, err)
}
