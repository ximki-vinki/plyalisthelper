package main

import (
	"context"
	"fmt"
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
