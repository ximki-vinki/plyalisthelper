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

	playlist := &models.Playlist{
		Title:      xspfPlaylist.Title,
		FilePath:   filePath,
		Tracks:     nil,
		TracksDir:  trackLocations,
		WorkingDir: FindCommonPath(trackLocations),
	}

	return playlist, nil
}
