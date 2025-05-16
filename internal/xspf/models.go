package xspf

import "encoding/xml"

type Track struct {
	Location string `xml:"location"`
}

type Playlist struct {
	XMLName xml.Name `xml:"playlist"`
	Version string   `xml:"version,attr"`
	XMLNS   string   `xml:"xmlns,attr"`
	Title   string   `xml:"title"`
	Tracks  []Track  `xml:"trackList>track"`
}
