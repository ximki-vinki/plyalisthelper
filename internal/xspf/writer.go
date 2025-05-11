package xspf

import (
	"errors"
	"os"
	"path/filepath"
	"plyalisthelper/internal/models"
)

func SavePlaylist(playlist *models.Playlist, filePath string) error {
	if filePath == "" {
		filePath = playlist.FilePath
	}

	dir := filepath.Dir(filePath)
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return errors.New("директория для сохранения не существует: " + dir)
		}
		return err
	}

	if !info.IsDir() {
		return errors.New("путь не является директорией: " + dir)
	}

	xmlData, err := ConvertPlaylistToXMLBytes(playlist)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, xmlData, 0644)
}
