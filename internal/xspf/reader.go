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
func ReadPlaylist(filePath string, log ...logger.Logger) (*models.Playlist, error) {
	playlist := &models.Playlist{
		FilePath: filePath,
	}

	playlist.AddLog(models.LogLevelInfo, "Начало чтения плейлиста: "+filePath)

	_, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		playlist.AddLog(models.LogLevelError, "Файл не найден: "+filePath)
		return nil, err
	}

	dataPlaylist, err := os.ReadFile(filePath)
	if err != nil {
		playlist.AddLog(models.LogLevelError, "Ошибка чтения файла: "+err.Error())
		return nil, err
	}

	var xspfPlaylist Playlist

	err = xml.Unmarshal(dataPlaylist, &xspfPlaylist)
	if err != nil {
		playlist.AddLog(models.LogLevelError, "Ошибка разбора XML: "+err.Error())
		return nil, err
	}

	playlist.AddLog(models.LogLevelInfo, "XML успешно разобран, найдено треков: "+fmt.Sprintf("%d", len(xspfPlaylist.Tracks)))

	trackLocations := make([]string, len(xspfPlaylist.Tracks))
	for i, track := range xspfPlaylist.Tracks {
		trackLocations[i], _ = url.QueryUnescape(track.Location)
	}

	workingDir := FindCommonPath(trackLocations)

	tracks := make([]*models.Track, len(trackLocations))

	// Определяем логгер для использования
	var externalLogger logger.Logger
	if len(log) > 0 && log[0] != nil {
		externalLogger = log[0]
	}

	// Всегда создаем логгер плейлиста для записи логов в сам плейлист
	playlistLogger := logger.NewPlaylistLogger(playlist)

	// Если есть внешний логгер, создаем комбинированный логгер
	var trackLogger logger.Logger
	if externalLogger != nil {
		trackLogger = logger.NewCombinedLogger(playlistLogger, externalLogger)
	} else {
		trackLogger = playlistLogger
	}

	for i, location := range trackLocations {
		playlist.AddLog(models.LogLevelInfo, fmt.Sprintf("Чтение трека %d из %d: %s", i+1, len(trackLocations), location))

		track, err := metadata.ReadTrackMetadata(location, trackLogger)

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
	playlist.WorkingDir = workingDir

	playlist.AddLog(models.LogLevelInfo, "Плейлист успешно загружен, треков: "+fmt.Sprintf("%d", len(tracks)))

	return playlist, nil
}
