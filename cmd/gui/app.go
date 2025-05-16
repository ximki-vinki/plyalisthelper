package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"plyalisthelper/internal/models"
	"plyalisthelper/internal/xspf"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx             context.Context
	currentPlaylist *models.Playlist
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Привет %s, начинаем работу!", name)
}

// OpenXSPFFile открывает диалог выбора файла и загружает XSPF плейлист
func (a *App) OpenXSPFFile() (*models.Playlist, error) {
	// Открываем диалог выбора файла
	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите XSPF плейлист",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "XSPF плейлисты (*.xspf)",
				Pattern:     "*.xspf",
			},
		},
	})

	if err != nil {
		return nil, err
	}

	// Если пользователь отменил выбор файла
	if filePath == "" {
		return nil, nil
	}

	// Загружаем плейлист
	playlist, err := xspf.ReadPlaylist(filePath)
	if err != nil {
		return nil, err
	}

	// Сохраняем текущий плейлист
	a.currentPlaylist = playlist

	return playlist, nil
}

// GetCurrentPlaylist возвращает текущий загруженный плейлист
func (a *App) GetCurrentPlaylist() *models.Playlist {
	return a.currentPlaylist
}

// SelectWorkingDirectory открывает диалог выбора директории и устанавливает её как рабочую директорию для плейлиста
func (a *App) SelectWorkingDirectory() (*models.Playlist, error) {
	// Проверяем, загружен ли плейлист
	if a.currentPlaylist == nil {
		return nil, fmt.Errorf("сначала необходимо открыть плейлист")
	}

	// Открываем диалог выбора директории
	dirPath, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите рабочую директорию для плейлиста",
	})

	if err != nil {
		return nil, err
	}

	// Если пользователь отменил выбор директории
	if dirPath == "" {
		return a.currentPlaylist, nil
	}

	// Устанавливаем новую рабочую директорию
	err = a.currentPlaylist.SetWorkingDir(dirPath)
	if err != nil {
		return nil, err
	}

	return a.currentPlaylist, nil
}

// SavePlaylist сохраняет текущий плейлист в файл
func (a *App) SavePlaylist() error {
	// Проверяем, загружен ли плейлист
	if a.currentPlaylist == nil {
		return fmt.Errorf("нет загруженного плейлиста для сохранения")
	}

	// Проверяем существование директории
	dir := filepath.Dir(a.currentPlaylist.FilePath)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		// Создаем директорию, если она не существует
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("ошибка при создании директории: %w", err)
		}
	}

	// Используем существующую функцию для сохранения плейлиста
	err := xspf.SavePlaylist(a.currentPlaylist)
	if err != nil {
		return fmt.Errorf("ошибка при сохранении плейлиста: %w", err)
	}

	return nil
}
