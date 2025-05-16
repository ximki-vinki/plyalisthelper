package xspf

import (
	"fmt"
	"os"
	"plyalisthelper/internal/models"
)

func SavePlaylist(playlist *models.Playlist) error {
	playlist.AddLog(models.LogLevelInfo, "Начало сохранения плейлиста: "+playlist.FilePath)

	xmlData, err := ConvertPlaylistToXMLBytes(playlist)
	if err != nil {
		playlist.AddLog(models.LogLevelError, "Ошибка преобразования плейлиста в XML: "+err.Error())
		return err
	}

	err = os.WriteFile(playlist.FilePath, xmlData, 0644)
	if err != nil {
		playlist.AddLog(models.LogLevelError, "Ошибка записи файла: "+err.Error())
		return err
	}

	playlist.AddLog(models.LogLevelInfo, "Плейлист успешно сохранен, треков: "+fmt.Sprintf("%d", len(playlist.Tracks)))

	return nil
}
