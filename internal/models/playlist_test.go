package models

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetWorkingDir(t *testing.T) {
	factory := NewPlaylistFactory(t.Name())

	playlist := factory.CreatePlaylist(true)

	originalPaths := make([]string, len(playlist.Tracks))
	for i, track := range playlist.Tracks {
		originalPaths[i] = track.FilePath
	}

	newWorkingDir := "newdir"

	err := playlist.SetWorkingDir(newWorkingDir)
	assert.NoError(t, err)

	assert.Equal(t, newWorkingDir, playlist.WorkingDir)

	for _, track := range playlist.Tracks {
		assert.True(t, strings.HasPrefix(track.FilePath, newWorkingDir))
	}
}

func TestSetWorkingDirWithNoCommonPath(t *testing.T) {
	factory := NewPlaylistFactory(t.Name())
	playlist := factory.CreatePlaylist(false)

	newWorkingDir := "newdir"
	err := playlist.SetWorkingDir(newWorkingDir)

	assert.Equal(t, ErrNoCommonPath, err)
}
