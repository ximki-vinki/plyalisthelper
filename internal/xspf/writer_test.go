package xspf

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSavePlaylist(t *testing.T) {
	// Создаем тестовую фабрику
	factory := NewTestFactory(t.Name())

	// Создаем тестовый плейлист
	trackPaths := factory.CreateTracksWithCommonPath()
	playlist := factory.CreatePlaylist(trackPaths)

	// Сначала записываем плейлист через фабрику
	filePath, err := factory.WriteXMLFile(playlist)
	assert.NoError(t, err)

	// Читаем плейлист
	resultPlaylist, err := ReadPlaylist(filePath)
	assert.NoError(t, err)

	// Создаем новый путь для сохранения
	newFilePath := filepath.Join(factory.BaseDir, "saved_playlist.xspf")

	// Сохраняем плейлист в новый файл
	err = SavePlaylist(resultPlaylist, newFilePath)
	assert.NoError(t, err)

	// Проверяем, что файл существует
	_, err = os.Stat(newFilePath)
	assert.NoError(t, err)

	// Читаем сохраненный плейлист
	savedPlaylist, err := ReadPlaylist(newFilePath)
	assert.NoError(t, err)

	// Проверяем, что данные сохранились корректно
	assert.Equal(t, resultPlaylist.Title, savedPlaylist.Title)
	assert.Equal(t, len(resultPlaylist.Tracks), len(savedPlaylist.Tracks))
	assert.Equal(t, resultPlaylist.WorkingDir, savedPlaylist.WorkingDir)

	// Проверяем треки
	for i, track := range resultPlaylist.Tracks {
		assert.Equal(t, track.FilePath, savedPlaylist.Tracks[i].FilePath)
	}
}

func TestSavePlaylist_NewDirectory(t *testing.T) {
	// Создаем тестовую фабрику
	factory := NewTestFactory(t.Name())

	// Создаем тестовый плейлист
	trackPaths := factory.CreateTracksWithCommonPath()
	playlist := factory.CreatePlaylist(trackPaths)

	// Сначала записываем плейлист через фабрику
	filePath, err := factory.WriteXMLFile(playlist)
	assert.NoError(t, err)

	// Читаем плейлист
	resultPlaylist, err := ReadPlaylist(filePath)
	assert.NoError(t, err)

	// Создаем новый путь для сохранения в несуществующую директорию
	newDir := filepath.Join(factory.BaseDir, "new_dir")
	newFilePath := filepath.Join(newDir, "saved_playlist.xspf")

	// Сохраняем плейлист в новый файл
	err = SavePlaylist(resultPlaylist, newFilePath)
	assert.NoError(t, err)

	// Проверяем, что файл существует
	_, err = os.Stat(newFilePath)
	assert.NoError(t, err)
}
