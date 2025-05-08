package xspf

import (
	"encoding/xml"
	"io/ioutil"
	"os"
	"path/filepath"

	"plyalisthelper/internal/models"
)

// XSPFPlaylist представляет структуру XSPF-плейлиста для XML-десериализации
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

// ReadXSPF reads an XSPF playlist file and returns a Playlist struct.
//
// Parameters:
//   - filePath: Path to the XSPF file.
//
// Returns:
//   - *models.Playlist: The parsed playlist.
//   - error: An error if the file cannot be read or parsed.
func ReadXSPF(filePath string) (*models.Playlist, error) {
	// Проверяем, существует ли файл
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, err
	}

	// Читаем содержимое файла
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	// Создаем структуру для XML-десериализации
	var xspf XSPFPlaylist

	// Десериализуем XML в структуру
	err = xml.Unmarshal(data, &xspf)
	if err != nil {
		return nil, err
	}

	// Создаем плейлист
	playlist := &models.Playlist{
		Title:      xspf.Title,
		FilePath:   filePath,
		Tracks:     nil,               // Пока nil, как вы просили
		TracksDir:  make([]string, 0), // Создаем пустой слайс для директорий
		WorkingDir: "",                // Пока пустая
	}

	// Собираем уникальные директории из путей к трекам
	dirMap := make(map[string]bool)
	for _, track := range xspf.TrackList.Tracks {
		dir := filepath.Dir(track.Location)
		if _, exists := dirMap[dir]; !exists {
			dirMap[dir] = true
			playlist.TracksDir = append(playlist.TracksDir, dir)
		}
	}

	return playlist, nil
}
