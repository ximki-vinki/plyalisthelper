package xspf

import "encoding/xml"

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

func (playlist *XSPFPlaylist) GetTrackLocations() []string {
	locations := make([]string, 0, len(playlist.TrackList.Tracks))

	for _, track := range playlist.TrackList.Tracks {
		locations = append(locations, track.Location)
	}

	return locations
}
