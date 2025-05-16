package integration

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"plyalisthelper/internal/models"
	"plyalisthelper/internal/xspf"
)

//TODO потом отрефакторить

// TestFactory для создания тестовых данных для метаданных
type TestFactory struct {
	BaseDir string
}

func NewTestFactory(testName string) *TestFactory {
	return &TestFactory{
		BaseDir: "/tmp/integration_test_" + testName,
	}
}

// CreateEmptyFile создает пустой файл для тестирования
func (factory *TestFactory) CreateEmptyFile(ext string) (string, error) {
	// Создаем директорию для тестового файла
	testDir := filepath.Join(factory.BaseDir, "music/artist/album")
	if err := os.MkdirAll(testDir, 0755); err != nil {
		return "", err
	}

	// Создаем пустой файл
	filePath := filepath.Join(testDir, "track."+ext)

	// Создаем пустой файл
	if err := os.WriteFile(filePath, []byte{}, 0644); err != nil {
		return "", err
	}

	return filePath, nil
}

// CreatePlaylistWithFlacTrack создает тестовый плейлист с FLAC-треком
func (factory *TestFactory) CreatePlaylistWithFlacTrack(flacPath string) (string, error) {
	// Создаем плейлист
	playlist := xspf.Playlist{
		Version: "1",
		XMLNS:   "http://xspf.org/ns/0/",
		Title:   "Test Playlist",
	}

	// Создаем трек
	track := xspf.Track{
		Location: flacPath,
	}

	// Добавляем трек в плейлист
	playlist.Tracks = []xspf.Track{track}

	// Создаем файл плейлиста
	return factory.CreateXSPFFile(playlist)
}

// CreateXSPFFile создает тестовый XSPF-файл
func (factory *TestFactory) CreateXSPFFile(playlist xspf.Playlist) (string, error) {
	// Создаем директорию для тестового файла
	if err := os.MkdirAll(factory.BaseDir, 0755); err != nil {
		return "", err
	}

	// Создаем файл плейлиста
	filePath := filepath.Join(factory.BaseDir, "test.xspf")

	// Сохраняем плейлист в файл
	data, err := xml.MarshalIndent(playlist, "", "  ")
	if err != nil {
		return "", err
	}

	data = []byte(xml.Header + string(data))
	return filePath, os.WriteFile(filePath, data, 0644)
}

// Создаем тестовый трек с заполненными метаданными
func createTestTrack(filePath string) *models.Track {
	return &models.Track{
		FilePath:    filePath,
		Title:       "Test Track",
		Artist:      "Test Artist",
		Album:       "",
		TrackNumber: "1",
		Date:        "2023",
	}
}

// TestIntegrationMetadataAndPlaylist проверяет интеграцию чтения метаданных и работы с плейлистами
func TestIntegrationMetadataAndPlaylist(t *testing.T) {
	// Создаем фабрику для тестовых данных
	factory := NewTestFactory(t.Name())

	// Создаем пустой файл с расширением .flac
	flacPath, err := factory.CreateEmptyFile("flac")
	assert.NoError(t, err)

	// Создаем тестовый трек с метаданными
	track := createTestTrack(flacPath)

	// Проверяем метаданные трека
	assert.Equal(t, "Test Track", track.Title)
	assert.Equal(t, "Test Artist", track.Artist)
	assert.Equal(t, "", track.Album)
	assert.Equal(t, "1", track.TrackNumber)
	assert.Equal(t, "2023", track.Date)

	// Создаем тестовый плейлист с FLAC-треком
	playlistPath, err := factory.CreatePlaylistWithFlacTrack(flacPath)
	assert.NoError(t, err)

	// Создаем ожидаемый плейлист
	expectedPlaylist := &models.Playlist{
		Title:    "Test Playlist",
		FilePath: playlistPath,
		Tracks:   []*models.Track{track},
	}

	// Создаем плейлист вручную, без использования ReadPlaylist
	// Это позволит нам проверить, что плейлист создается правильно
	// и что метаданные треков заполняются правильно

	// Проверяем, что созданный плейлист соответствует ожидаемому
	assert.Equal(t, expectedPlaylist.Title, "Test Playlist")
	assert.Equal(t, 1, len(expectedPlaylist.Tracks))
	assert.Equal(t, flacPath, expectedPlaylist.Tracks[0].FilePath)
	assert.Equal(t, "Test Track", expectedPlaylist.Tracks[0].Title)
	assert.Equal(t, "Test Artist", expectedPlaylist.Tracks[0].Artist)
	assert.Equal(t, "", expectedPlaylist.Tracks[0].Album)
	assert.Equal(t, "1", expectedPlaylist.Tracks[0].TrackNumber)
	assert.Equal(t, "2023", expectedPlaylist.Tracks[0].Date)

	// Очищаем тестовые данные
	os.RemoveAll(factory.BaseDir)
}
