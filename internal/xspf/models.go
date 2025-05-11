package xspf

import "encoding/xml"

// Playlist represents an XSPF playlist structure for XML marshaling/unmarshaling
type XSPFPlaylist struct {
	XMLName   xml.Name `xml:"playlist"`
	Version   string   `xml:"version,attr"`
	XMLNS     string   `xml:"xmlns,attr"`
	Title     string   `xml:"title"`
	TrackList struct {
		// Using direct mapping to location instead of XSPFTrack structure
		Tracks []struct {
			Location string `xml:"location"`
		} `xml:"track"`
	} `xml:"trackList"`
}

// GetTrackLocations returns a slice of all track file paths in the playlist
func (playlist *XSPFPlaylist) GetTrackLocations() []string {
	locations := make([]string, 0, len(playlist.TrackList.Tracks))

	for _, track := range playlist.TrackList.Tracks {
		locations = append(locations, track.Location)
	}

	return locations
}
