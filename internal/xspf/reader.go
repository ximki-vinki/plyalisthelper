package xspf

import (
	"encoding/xml"
	"os"
	"plyalisthelper/internal/models"
)

// ReadXSPF reads an XSPF playlist file and returns a Playlist struct.
//
// Parameters:
//   - filePath: Path to the XSPF file.
//
// Returns:
//   - *models.Playlist: The parsed playlist.
//   - error: An error if the file cannot be read or parsed.
func ReadXSPF(filePath string) (*models.Playlist, error) {
	_, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return nil, err
	}

	dataPlaylist, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var xspfPlaylist XSPFPlaylist

	err = xml.Unmarshal(dataPlaylist, &xspfPlaylist)
	if err != nil {
		return nil, err
	}

	trackLocations := xspfPlaylist.GetTrackLocations()
	workingDir := FindCommonPath(trackLocations)

	tracks := make([]*models.Track, 0, len(xspfPlaylist.TrackList.Tracks))
	for _, xspfTrack := range xspfPlaylist.TrackList.Tracks {
		// TODO потом добавить чтение метаданных из аудиофайлов
		track := &models.Track{
			FilePath: xspfTrack.Location,
		}
		tracks = append(tracks, track)
	}

	playlist := &models.Playlist{
		Title:      xspfPlaylist.Title,
		FilePath:   filePath,
		Tracks:     tracks,
		TracksDir:  trackLocations,
		WorkingDir: workingDir,
	}

	return playlist, nil
}
