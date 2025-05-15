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
				continue
			}

			titles, _ := comments.Get("TITLE")
			if len(titles) > 0 {
				track.Title = titles[0]
			}

			artists, _ := comments.Get("ARTIST")
			if len(artists) > 0 {
				track.Artist = artists[0]
			}

			albums, _ := comments.Get("ALBUM")
			if len(albums) > 0 {
				track.Album = albums[0]
			}

			trackNumbers, _ := comments.Get("TRACKNUMBER")
			if len(trackNumbers) > 0 {
				track.TrackNumber = trackNumbers[0]
			}

			dates, _ := comments.Get("DATE")
			if len(dates) > 0 {
				track.Date = dates[0]
			}

			break
		}
	}

	return track, nil
}
