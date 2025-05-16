package metadata

import (
	"github.com/go-flac/flacvorbis"
	"github.com/go-flac/go-flac"
	"plyalisthelper/internal/logger"
	"plyalisthelper/internal/models"
)

type FlacReader struct{}

func (r *FlacReader) ReadMetadata(filePath string, log logger.Logger) (*models.Track, error) {
	if log == nil {
		log = logger.GetNullLogger()
	}

	log.Info("Чтение FLAC файла: " + filePath)

	file, err := flac.ParseFile(filePath)
	if err != nil {
		log.Error("Ошибка чтения FLAC файла: " + err.Error())
		return nil, err
	}

	track := &models.Track{
		FilePath: filePath,
	}

	log.Info("Поиск метаданных в FLAC файле")
	metadataFound := false

	for _, meta := range file.Meta {
		if meta.Type == flac.VorbisComment {
			log.Info("Найдены Vorbis комментарии")
			comments, err := flacvorbis.ParseFromMetaDataBlock(*meta)
			if err != nil {
				log.Warning("Ошибка разбора Vorbis комментариев: " + err.Error())
				continue
			}

			metadataFound = true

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

	if !metadataFound {
		log.Warning("Метаданные не найдены в FLAC файле")
	}

	return track, nil
}
