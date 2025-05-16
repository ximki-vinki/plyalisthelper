package xspf

import (
	"encoding/xml"
	"net/url"
	"plyalisthelper/internal/models"
)

func CreatePlaylistFromModel(playlist *models.Playlist) Playlist {
	xspfPlaylist := Playlist{
		Version: "1",
		XMLNS:   "http://xspf.org/ns/0/",
		Title:   playlist.Title,
	}

	tracks := make([]Track, len(playlist.Tracks))
	for i, track := range playlist.Tracks {
		tracks[i] = Track{
			Location: url.QueryEscape(track.FilePath),
		}
	}

	xspfPlaylist.Tracks = tracks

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
