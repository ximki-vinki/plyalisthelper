package xspf

import (
	"encoding/xml"
	"os"
	"path/filepath"
)

// TestFactory provides utilities for creating test data for XSPF playlists
type TestFactory struct {
	BaseDir string // Base directory for test files
}

// NewTestFactory creates a new test factory with a unique directory based on test name
func NewTestFactory(testName string) *TestFactory {
	return &TestFactory{
		BaseDir: "/tmp/xspf_test_" + testName,
	}
}

// CreateTracksWithCommonPath returns a list of track paths that share a common directory
func (factory *TestFactory) CreateTracksWithCommonPath() []string {
	baseMusicDir := filepath.Join(factory.BaseDir, "music")
	trackPaths := []string{
		filepath.Join(baseMusicDir, "artist1/album1/track1.mp3"),
		filepath.Join(baseMusicDir, "artist2/album2/track2.flac"),
		filepath.Join(baseMusicDir, "artist3/album3/track3.wv"),
	}
	return trackPaths
}

// CreateTracksWithDifferentPaths returns a list of track paths from different directories
func (factory *TestFactory) CreateTracksWithDifferentPaths() []string {
	trackPaths := []string{
		"/media/music1/artist1/album1/track1.mp3",
		"/home/user/music2/artist2/album2/track2.flac",
		"/tmp/music3/artist3/album3/track3.wv",
	}
	return trackPaths
}

// WriteXMLFile writes a playlist to an XML file and returns the file path
func (factory *TestFactory) WriteXMLFile(playlist Playlist) (string, error) {
	data, err := xml.MarshalIndent(playlist, "", "  ")
	if err != nil {
		return "", err
	}

	data = []byte(xml.Header + string(data))

	if err := os.MkdirAll(factory.BaseDir, 0755); err != nil {
		return "", err
	}

	fileName := "test.xspf"
	filePath := filepath.Join(factory.BaseDir, fileName)

	return filePath, os.WriteFile(filePath, data, 0644)
}

// CreateXSPFPlaylist creates a playlist with the given track paths
func (factory *TestFactory) CreateXSPFPlaylist(trackPaths []string) Playlist {
	title := "Test Playlist"
	playlist := Playlist{
		Version: "1",
		XMLNS:   "http://xspf.org/ns/0/",
		Title:   title,
	}

	// Добавляем пути к файлам треков
	playlist.TrackList.Locations = append(playlist.TrackList.Locations, trackPaths...)

	return playlist
}
