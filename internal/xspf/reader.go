package xspf

import (
	"encoding/xml"
	"os"
	"plyalisthelper/internal/metadata"
	"plyalisthelper/internal/models"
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
	_, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return nil, err
	}

	dataPlaylist, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var xspfPlaylist Playlist

	err = xml.Unmarshal(dataPlaylist, &xspfPlaylist)
	if err != nil {
		return nil, err
	}

	trackLocations := xspfPlaylist.TrackList.Locations
	workingDir := FindCommonPath(trackLocations)

	tracks := make([]*models.Track, 0, len(trackLocations))
	for _, location := range trackLocations {
		// Читаем метаданные из аудиофайла
		track, err := metadata.ReadTrackMetadata(location)
		if err != nil {
			// Если произошла ошибка, создаем трек только с путем
			track = &models.Track{
				FilePath: location,
			}
		}
		tracks = append(tracks, track)
	}

	playlist := &models.Playlist{
		Title:      xspfPlaylist.Title,
		FilePath:   filePath,
		Tracks:     tracks,
		WorkingDir: workingDir,
	}

	return playlist, nil
}
