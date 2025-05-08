package xspf

import (
	"encoding/xml"
	"os"
	"plyalisthelper/internal/models"
)

type XSPFPlaylist struct {
	XMLName   xml.Name `xml:"playlist"`
	Version   string   `xml:"version,attr"`
	XMLNS     string   `xml:"xmlns,attr"`
	Title     string   `xml:"title"`
	TrackList struct {
		Tracks []struct {
			Location string `xml:"location"`
		} `xml:"track"`
	} `xml:"trackList"`
}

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

	playlist := &models.Playlist{
		Title:      xspfPlaylist.Title,
		FilePath:   filePath,
		Tracks:     nil,
		TracksDir:  make([]string, 0),
		WorkingDir: "",
	}

	for _, track := range xspfPlaylist.TrackList.Tracks {
		playlist.TracksDir = append(playlist.TracksDir, track.Location)
	}

	return playlist, nil
}
