package models

import (
	"os"
	"path/filepath"
)

type TrackFactory struct {
	BaseDir string
}

func (f *TrackFactory) CreateTracksWithCommonPath() []*Track {
	baseMusicDir := filepath.Join(f.BaseDir, "music")

	tracks := []*Track{
		{
			FilePath: filepath.Join(baseMusicDir, "artist1/album1/track1.mp3"),
			Title:    "Track 1",
			Artist:   "Artist 1",
			Album:    "Album 1",
		},
		{
			FilePath: filepath.Join(baseMusicDir, "artist2/album2/track2.flac"),
			Title:    "Track 2",
			Artist:   "Artist 2",
			Album:    "Album 2",
		},
		{
			FilePath: filepath.Join(baseMusicDir, "artist3/album3/track3.wv"),
			Title:    "Track 3",
			Artist:   "Artist 3",
			Album:    "Album 3",
		},
	}

	return tracks
}

func (f *TrackFactory) CreateTracksWithDifferentPaths() []*Track {
	tracks := []*Track{
		{
			FilePath: filepath.Join(f.BaseDir, "music1/artist1/album1/track1.mp3"),
			Title:    "Track 1",
			Artist:   "Artist 1",
			Album:    "Album 1",
		},
		{
			FilePath: filepath.Join(f.BaseDir, "music2/artist2/album2/track2.flac"),
			Title:    "Track 2",
			Artist:   "Artist 2",
			Album:    "Album 2",
		},
		{
			FilePath: filepath.Join(f.BaseDir, "music3/artist3/album3/track3.wv"),
			Title:    "Track 3",
			Artist:   "Artist 3",
			Album:    "Album 3",
		},
	}

	return tracks
}

type PlaylistFactory struct {
	BaseDir string
}

func NewPlaylistFactory(testName string) *PlaylistFactory {
	return &PlaylistFactory{
		BaseDir: filepath.Join(os.TempDir(), "playlist_test_"+testName),
	}
}

func (f *PlaylistFactory) CreatePlaylist(useCommonPath bool) *Playlist {
	trackFactory := &TrackFactory{
		BaseDir: f.BaseDir,
	}

	var tracks []*Track
	var workingDir string

	if useCommonPath {
		tracks = trackFactory.CreateTracksWithCommonPath()
		workingDir = filepath.Join(trackFactory.BaseDir, "music")
	} else {
		tracks = trackFactory.CreateTracksWithDifferentPaths()
		workingDir = NoCommonPathMessage
	}

	filePath := filepath.Join(f.BaseDir, "playlist.xspf")

	return &Playlist{
		Title:      "Test playlist",
		Tracks:     tracks,
		FilePath:   filePath,
		WorkingDir: workingDir,
	}
}
