package xspf

import (
	"encoding/xml"
	"os"
	"path/filepath"
)

type TestFactory struct {
	BaseDir string
}

func NewTestFactory(testName string) *TestFactory {
	return &TestFactory{
		BaseDir: "/tmp/xspf_test_" + testName,
	}
}

func (factory *TestFactory) CreateTracksWithCommonPath() []string {
	baseMusicDir := filepath.Join(factory.BaseDir, "music")
	trackPaths := []string{
		filepath.Join(baseMusicDir, "artist1/album1/track1.mp3"),
		filepath.Join(baseMusicDir, "artist2/album2/track2.flac"),
		filepath.Join(baseMusicDir, "artist3/album3/track3.wv"),
	}
	return trackPaths
}

func (factory *TestFactory) CreateTracksWithDifferentPaths() []string {
	trackPaths := []string{
		"/media/music1/artist1/album1/track1.mp3",
		"/home/user/music2/artist2/album2/track2.flac",
		"/tmp/music3/artist3/album3/track3.wv",
	}
	return trackPaths
}

func (factory *TestFactory) WriteXMLFile(playlist XSPFPlaylist) (string, error) {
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

func (factory *TestFactory) CreateXSPFPlaylist(trackPaths []string) XSPFPlaylist {
	title := "Test Playlist"
	playlist := XSPFPlaylist{
		Version: "1",
		XMLNS:   "http://xspf.org/ns/0/",
		Title:   title,
	}

	for i, path := range trackPaths {
		track := XSPFTrack{
			Location: path,
			Title:    "Test Track " + string(rune('A'+i)),
			Creator:  "Test Artist " + string(rune('A'+i)),
			Album:    "Test Album " + string(rune('A'+i)),
		}
		playlist.TrackList.Tracks = append(playlist.TrackList.Tracks, track)
	}

	return playlist
}
