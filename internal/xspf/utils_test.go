package xspf

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"plyalisthelper/internal/models"
)

func TestFindCommonPath_SameDirectory(t *testing.T) {
	paths := []string{
		"/media/music/track1.mp3",
		"/media/music/track2.mp3",
		"/media/music/track3.mp3",
	}
	assert.Equal(t, "/media/music", FindCommonPath(paths))
}

func TestFindCommonPath_CommonRoot(t *testing.T) {
	paths := []string{
		"/media/music1/track1.mp3",
		"/media/music2/track2.mp3",
		"/media/music3/track3.mp3",
	}
	assert.Equal(t, "/media", FindCommonPath(paths))
}

func TestFindCommonPath_DifferentRoots(t *testing.T) {
	paths := []string{
		"/media/music/track1.mp3",
		"/home/user/music/track2.mp3",
	}
	assert.Equal(t, models.NoCommonPathMessage, FindCommonPath(paths))
}

func TestFindCommonPath_EmptyList(t *testing.T) {
	paths := []string{}
	assert.Equal(t, models.NoCommonPathMessage, FindCommonPath(paths))
}
