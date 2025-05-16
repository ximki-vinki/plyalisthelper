package xspf

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"os"
	"plyalisthelper/internal/logger"
	"plyalisthelper/internal/metadata"
	"plyalisthelper/internal/models"
	"sync"
)

// ReadPlaylist reads an XSPF playlist file and returns a Playlist struct.
//
// Parameters:
//   - filePath: Path to the XSPF file.
//
// Returns:
//   - *models.Playlist: The parsed playlist.
//   - error: An error if the file cannot be read or parsed.
func ReadPlaylist(filePath string) (*models.Playlist, error) {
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

	var wg sync.WaitGroup

	maxConcurrent := 1
	semaphore := make(chan struct{}, maxConcurrent)

	for i, location := range trackLocations {
		wg.Add(1)

		go func(index int, filePath string) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// Создаем логгер для плейлиста
			playlistLogger := logger.NewPlaylistLogger(playlist)

			// Вызываем функцию чтения метаданных с логгером
			track, err := metadata.ReadTrackMetadata(filePath, playlistLogger)

			if err != nil {
				track = &models.Track{
					FilePath: filePath,
				}
			}

			tracks[index] = track

		}(i, location)
	}

	wg.Wait()

	playlist.Title = xspfPlaylist.Title
	playlist.Tracks = tracks
	playlist.WorkingDir = workingDir

	playlist.AddLog(models.LogLevelInfo, "Плейлист успешно загружен, треков: "+fmt.Sprintf("%d", len(tracks)))

	return playlist, nil
}
