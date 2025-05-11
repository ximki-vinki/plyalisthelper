package xspf

import "encoding/xml"

type Playlist struct {
	XMLName   xml.Name `xml:"playlist"`
	Version   string   `xml:"version,attr"`
	XMLNS     string   `xml:"xmlns,attr"`
	Title     string   `xml:"title"`
	TrackList struct {
		Locations []string `xml:"track>location"`
	} `xml:"trackList"`
}

func (playlist *Playlist) GetTrackLocations() []string {
	return playlist.TrackList.Locations
}
