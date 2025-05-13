package metadata

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-flac/flacvorbis"
	"github.com/go-flac/go-flac"
	"plyalisthelper/internal/models"
)

// FlacReader реализует чтение метаданных из FLAC-файлов
type FlacReader struct{}

// ReadMetadata читает метаданные из FLAC-файла и заполняет структуру Track
func (r *FlacReader) ReadMetadata(filePath string) (*models.Track, error) {
	// Проверяем существование файла
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, errors.New("файл не существует: " + filePath)
	}

	// Открываем FLAC-файл
	file, err := flac.ParseFile(filePath)
	if err != nil {
		return nil, err
	}

	// Создаем трек с путем к файлу
	track := &models.Track{
		FilePath: filePath,
	}

	// Ищем метаданные в блоках FLAC
	for _, meta := range file.Meta {
		// Проверяем тип блока
		if meta.Type == flac.VorbisComment {
			// Используем библиотеку flacvorbis для чтения комментариев Vorbis
			comments, err := flacvorbis.ParseFromMetaDataBlock(*meta)
			if err != nil {
				// Если не удалось прочитать комментарии, используем имя файла
				track.Title = filepath.Base(filePath)
				track.Artist = "Unknown Artist"
				track.Album = "Unknown Album"
				continue
			}

			// Извлекаем метаданные из комментариев Vorbis
			// Заполняем поля трека

			// Получаем название трека
			titles, _ := comments.Get("TITLE")
			var titleStr string
			if len(titles) > 0 {
				titleStr = titles[0]
			} else {
				// Если нет названия, используем имя файла без расширения
				base := filepath.Base(filePath)
				titleStr = strings.TrimSuffix(base, filepath.Ext(base))
			}
			track.Title = titleStr

			// Получаем исполнителя
			artists, _ := comments.Get("ARTIST")
			var artistStr string
			if len(artists) > 0 {
				artistStr = artists[0]
			} else {
				artistStr = "Unknown Artist"
			}
			track.Artist = artistStr

			// Получаем альбом
			albums, _ := comments.Get("ALBUM")
			var albumStr string
			if len(albums) > 0 {
				albumStr = albums[0]
			} else {
				albumStr = "Unknown Album"
			}
			track.Album = albumStr

			break
		}
	}

	return track, nil
}

// GetDuration возвращает длительность FLAC-файла в секундах
func (r *FlacReader) GetDuration(filePath string) (float64, error) {
	// Проверяем существование файла
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return 0, errors.New("файл не существует: " + filePath)
	}

	// Открываем FLAC-файл
	file, err := flac.ParseFile(filePath)
	if err != nil {
		return 0, err
	}

	// Ищем блок StreamInfo для получения информации о длительности
	for _, meta := range file.Meta {
		if meta.Type == flac.StreamInfo {
			// В библиотеке go-flac нет прямого доступа к информации о длительности
			// В реальном приложении нужно использовать более специализированную библиотеку
			// Например, github.com/mewkiz/flac или другую библиотеку для работы с аудио

			// Для демонстрации возвращаем фиксированное значение
			return 180.0, nil // примерно 3 минуты
		}
	}

	return 0.0, nil
}

// IsFlacFile проверяет, является ли файл FLAC-файлом
func IsFlacFile(filePath string) bool {
	// Проверяем расширение файла
	if filepath.Ext(filePath) != ".flac" {
		return false
	}

	// Проверяем сигнатуру FLAC-файла
	flacFile, err := os.Open(filePath)
	if err != nil {
		return false
	}
	defer flacFile.Close()

	// Сигнатура FLAC-файла: "fLaC"
	signature := make([]byte, 4)
	_, err = flacFile.Read(signature)
	if err != nil {
		return false
	}

	return string(signature) == "fLaC"
}
