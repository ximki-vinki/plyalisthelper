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

	// Create directory if it doesn't exist
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	xspfPlaylist := CreatePlaylistFromModel(playlist)

	data, err := xml.MarshalIndent(xspfPlaylist, "", "  ")
	if err != nil {
		return err
	}

	xmlData := []byte(xml.Header + string(data))

	return os.WriteFile(filePath, xmlData, 0644)
}

func CreatePlaylistFromModel(playlist *models.Playlist) Playlist {
	xspfPlaylist := Playlist{
		Version: "1",
		XMLNS:   "http://xspf.org/ns/0/",
		Title:   playlist.Title,
	}

	// Создаем сразу массив нужного размера и заполняем его
	locations := make([]string, len(playlist.Tracks))
	for i, track := range playlist.Tracks {
		locations[i] = track.FilePath
	}

	xspfPlaylist.TrackList.Locations = locations
	return xspfPlaylist
}
