package metadata

import (
	"github.com/go-flac/flacvorbis"
	"github.com/go-flac/go-flac"
	"plyalisthelper/internal/models"
)

type FlacReader struct{}

func (r *FlacReader) ReadMetadata(filePath string) (*models.Track, error) {

	file, err := flac.ParseFile(filePath)
	if err != nil {
		return nil, err
	}

	track := &models.Track{
		FilePath: filePath,
	}

	for _, meta := range file.Meta {
		if meta.Type == flac.VorbisComment {
			comments, err := flacvorbis.ParseFromMetaDataBlock(*meta)
			if err != nil {
				track.Title = "Error reading metadata"
				track.Artist = "Error reading metadata"
				track.Album = "Error reading metadata"
				continue
			}

			titles, _ := comments.Get("TITLE")
			var titleStr string
			if len(titles) > 0 {
				titleStr = titles[0]
			} else {
				titleStr = ""
			}
			track.Title = titleStr

			artists, _ := comments.Get("ARTIST")
			var artistStr string
			if len(artists) > 0 {
				artistStr = artists[0]
			} else {
				artistStr = ""
			}
			track.Artist = artistStr

			albums, _ := comments.Get("ALBUM")
			var albumStr string
			if len(albums) > 0 {
				albumStr = albums[0]
			} else {
				albumStr = ""
			}
			track.Album = albumStr

			break
		}
	}

	return track, nil
}
