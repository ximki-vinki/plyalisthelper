package xspf

import (
	"os"
	"plyalisthelper/internal/models"
)

func SavePlaylist(playlist *models.Playlist) error {
	xmlData, err := ConvertPlaylistToXMLBytes(playlist)
	if err != nil {
		return err
	}

	return os.WriteFile(playlist.FilePath, xmlData, 0644)
}
