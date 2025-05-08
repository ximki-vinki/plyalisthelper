package xspf

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
)

type TestFactory struct {
	BaseDir string
}

func NewTestFactory(baseDir string) *TestFactory {
	return &TestFactory{
		BaseDir: baseDir,
	}
}

func (factory *TestFactory) CreateTestTracks() []string {
	return []string{
		filepath.Join(factory.BaseDir, "music", "artist1", "album1", "track1.mp3"),
		filepath.Join(factory.BaseDir, "music", "artist2", "album2", "track2.flac"),
		filepath.Join(factory.BaseDir, "music", "artist3", "album3", "track3.wv"),
	}
}

func (factory *TestFactory) WriteXMLFile(fileName string, data []byte) (string, error) {
	if err := os.MkdirAll(factory.BaseDir, 0755); err != nil {
		return "", err
	}

	filePath := filepath.Join(factory.BaseDir, fileName)

	return filePath, os.WriteFile(filePath, data, 0644)
}

func (factory *TestFactory) CreateTestXSPFPlaylist() (string, error) {
	fileName := "test.xspf"
	title := "Test Playlist"

	playlist := XSPFPlaylist{
		Version: "1",
		XMLNS:   "http://xspf.org/ns/0/",
		Title:   title,
	}

	trackPaths := factory.CreateTestTracks()

	for _, path := range trackPaths {
		track := struct {
			Location string `xml:"location"`
		}{
			Location: path,
		}
		playlist.TrackList.Tracks = append(playlist.TrackList.Tracks, track)
	}

	data, err := xml.MarshalIndent(playlist, "", "  ")
	if err != nil {
		return "", err
	}

	xmlData := []byte(xml.Header + string(data))
	fmt.Println(string(xmlData))
	return factory.WriteXMLFile(fileName, xmlData)
}
