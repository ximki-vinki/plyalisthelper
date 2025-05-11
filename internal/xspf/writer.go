package xspf

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"plyalisthelper/internal/models"
)

func SavePlaylist(playlist *models.Playlist, filePath string) error {
	if filePath == "" {
		filePath = playlist.FilePath
	}

	// Создаем директорию, если она не существует
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	xspfPlaylist := CreateXSPFPlaylistFromModel(playlist)

	data, err := xml.MarshalIndent(xspfPlaylist, "", "  ")
	if err != nil {
		return err
	}

	xmlData := []byte(xml.Header + string(data))

	return os.WriteFile(filePath, xmlData, 0644)
}

func CreateXSPFPlaylistFromModel(playlist *models.Playlist) XSPFPlaylist {
	xspfPlaylist := XSPFPlaylist{
		Version: "1",
		XMLNS:   "http://xspf.org/ns/0/",
		Title:   playlist.Title,
	}

	for _, track := range playlist.Tracks {
		// Создаем анонимную структуру с полем Location вместо XSPFTrack
		xspfTrack := struct {
			Location string `xml:"location"`
		}{
			Location: track.FilePath,
		}
		xspfPlaylist.TrackList.Tracks = append(xspfPlaylist.TrackList.Tracks, xspfTrack)
	}

	return xspfPlaylist
}
