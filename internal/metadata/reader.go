package metadata

import (
	"errors"
	"path/filepath"
	"strings"

	"plyalisthelper/internal/models"
)

// MetadataReader интерфейс для чтения метаданных из аудиофайлов
type MetadataReader interface {
	// ReadMetadata читает метаданные из файла
	ReadMetadata(filePath string) (*models.Track, error)
	// GetDuration возвращает длительность аудиофайла в секундах
	GetDuration(filePath string) (float64, error)
}

// Ошибки, которые могут возникнуть при чтении метаданных
var (
	ErrUnsupportedFormat = errors.New("неподдерживаемый формат файла")
	ErrFileNotFound      = errors.New("файл не найден")
)

// NewReader создает новый обработчик метаданных в зависимости от расширения файла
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

// ReadTrackMetadata читает метаданные из файла и возвращает трек
func ReadTrackMetadata(filePath string) (*models.Track, error) {
	reader, err := NewReader(filePath)
	if err != nil {
		return nil, err
	}

	return reader.ReadMetadata(filePath)
}

// GetTrackDuration возвращает длительность аудиофайла в секундах
func GetTrackDuration(filePath string) (float64, error) {
	reader, err := NewReader(filePath)
	if err != nil {
		return 0, err
	}

	return reader.GetDuration(filePath)
}
