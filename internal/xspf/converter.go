package xspf

import (
	"encoding/xml"
	"plyalisthelper/internal/models"
)

func CreatePlaylistFromModel(playlist *models.Playlist) Playlist {
	xspfPlaylist := Playlist{
		Version: "1",
		XMLNS:   "http://xspf.org/ns/0/",
		Title:   playlist.Title,
	}

	locations := make([]string, len(playlist.Tracks))
	for i, track := range playlist.Tracks {
		locations[i] = track.FilePath
	}

	xspfPlaylist.TrackList.Locations = locations
	return xspfPlaylist
}

func ConvertPlaylistToXMLBytes(playlist *models.Playlist) ([]byte, error) {
	xspfPlaylist := CreatePlaylistFromModel(playlist)

	data, err := xml.MarshalIndent(xspfPlaylist, "", "  ")
	if err != nil {
		return nil, err
	}

	xmlData := []byte(xml.Header + string(data))
	return xmlData, nil
}
