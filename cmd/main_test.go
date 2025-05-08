package main

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"plyalisthelper/internal/xspf"
)

func TestMainWithTestFactory(t *testing.T) {
	factory := xspf.NewTestFactory(t.Name())

	trackPaths := factory.CreateTracksWithCommonPath()
	playlist := factory.CreateXSPFPlaylist(trackPaths)

	filePath, err := factory.WriteXMLFile(playlist)
	assert.NoError(t, err)

	cmd := exec.Command("go", "run", "main.go", filePath)
	cmd.Dir, err = os.Getwd()
	assert.NoError(t, err)

	output, err := cmd.CombinedOutput()
	assert.NoError(t, err)

	outputStr := string(output)
	assert.Contains(t, outputStr, "Playlist Information:")
	assert.Contains(t, outputStr, "Title: Test Playlist")
	assert.Contains(t, outputStr, "Working Directory:")
	assert.Contains(t, outputStr, "Track Directories:")
}
