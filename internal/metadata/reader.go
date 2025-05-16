package metadata

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"plyalisthelper/internal/logger"
	"plyalisthelper/internal/models"
)

type MetadataReader interface {
	ReadMetadata(filePath string, log logger.Logger) (*models.Track, error)
}

var (
	ErrUnsupportedFormat = errors.New("неподдерживаемый формат файла")
	ErrFileNotFound      = errors.New("файл не найден")
)

func NewReader(filePath string) (MetadataReader, error) {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".flac":
		return &FlacReader{}, nil
	// Здесь можно добавить поддержку других форматов
	// case ".mp3":
	//     return &MP3Reader{}, nil
	// case ".ogg":
	//     return &OggReader{}, nil
	// case ".wav":
	//     return &WavReader{}, nil
	// case ".wv":
	//     return &WvReader{}, nil
	default:
		return nil, ErrUnsupportedFormat
	}
}

func ReadTrackMetadata(filePath string, log logger.Logger) (*models.Track, error) {
	if log == nil {
		log = logger.GetNullLogger()
	}

	log.Info("Начало чтения метаданных: " + filePath)

	track := &models.Track{
		FilePath: filePath,
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		log.Error("Файл не найден: " + filePath)
		return nil, ErrFileNotFound
	}

	reader, err := NewReader(filePath)
	if err != nil {
		log.Warning("Неподдерживаемый формат файла: " + filePath)
		return track, nil
	}

	trackWithMetadata, err := reader.ReadMetadata(filePath, log)
	if err != nil {
		log.Warning("Ошибка чтения метаданных: " + err.Error())
		return track, nil
	}

	log.Info("Успешно прочитаны метаданные: " + filePath)
	return trackWithMetadata, nil
}
