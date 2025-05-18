package xspf

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"os"
	"plyalisthelper/internal/logger"
	"plyalisthelper/internal/metadata"
	"plyalisthelper/internal/models"
)

// ReadPlaylist reads an XSPF playlist file and returns a Playlist struct.
//
// Parameters:
//   - filePath: Path to the XSPF file.
//   - log: Logger to use for logging. If nil, a new logger will be created.
//
// Returns:
//   - *models.Playlist: The parsed playlist.
//   - error: An error if the file cannot be read or parsed.
func ReadPlaylist(filePath string, log logger.Logger) (*models.Playlist, error) {
	playlist := models.NewPlaylist(filePath)

	log.Info("Начало чтения плейлиста")

	_, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		log.Error("Файл не найден")
		return nil, err
	}

	dataPlaylist, err := os.ReadFile(filePath)
	if err != nil {
		log.Error("Ошибка чтения файла")
		return nil, err
	}

	var xspfPlaylist Playlist

	err = xml.Unmarshal(dataPlaylist, &xspfPlaylist)
	if err != nil {
		log.Error("Ошибка разбора XML")
		return nil, err
	}

	playlist.AddLog(models.LogLevelInfo, "XML успешно разобран, найдено треков: "+fmt.Sprintf("%d", len(xspfPlaylist.Tracks)))

	trackLocations := make([]string, len(xspfPlaylist.Tracks))
	for i, track := range xspfPlaylist.Tracks {
		trackLocations[i], _ = url.QueryUnescape(track.Location)
	}

	tracks := make([]*models.Track, len(trackLocations))

	for i, location := range trackLocations {
		playlist.AddLog(models.LogLevelInfo, fmt.Sprintf("Чтение трека %d из %d: %s", i+1, len(trackLocations), location))

		track, err := metadata.ReadTrackMetadata(location, log)

		if err != nil {
			playlist.AddLog(models.LogLevelError, fmt.Sprintf("Ошибка чтения метаданных трека: %s", err.Error()))
			track = &models.Track{
				FilePath: location,
			}
		} else {
			playlist.AddLog(models.LogLevelInfo, fmt.Sprintf("Успешно прочитан трек: %s - %s", track.Artist, track.Title))
		}

		tracks[i] = track
	}

	playlist.Title = xspfPlaylist.Title
	playlist.Tracks = tracks
	playlist.WorkingDir = FindCommonPath(trackLocations)

	playlist.AddLog(models.LogLevelInfo, "Плейлист успешно загружен, треков: "+fmt.Sprintf("%d", len(tracks)))

	return playlist, nil
}
