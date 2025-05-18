package main

import (
	"context"
	"fmt"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"os"
	"path/filepath"
	"plyalisthelper/internal/logger"
	"plyalisthelper/internal/models"
	"plyalisthelper/internal/xspf"
)

// App struct
type App struct {
	ctx             context.Context
	currentPlaylist *models.Playlist
	logger          logger.Logger
}

// NewApp creates a new App application struct
func NewApp() *App {
	app := &App{}
	return app
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	playlist := &models.Playlist{}
	playlistLogger := logger.NewPlaylistLogger(playlist)

	guiObserver := logger.NewGUIObserver(a.ctx)

	playlistLogger.AddObserver(guiObserver)

	a.logger = playlistLogger
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Привет %s, начинаем работу!", name)
}

// OpenXSPFFile открывает диалог выбора файла и загружает XSPF плейлист
func (a *App) OpenXSPFFile() (*models.Playlist, error) {
	// Открываем диалог выбора файла
	filePath, _ := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите XSPF плейлист",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "XSPF плейлисты (*.xspf)",
				Pattern:     "*.xspf",
			},
		},
	})

	// Проверяем, был ли выбран файл
	if filePath == "" {
		a.logger.Info("Отменено открытие XSPF файла")
		return nil, nil // Или можно вернуть ошибку, если открытие файла обязательно
	}

	// Используем логгер приложения для чтения плейлиста
	playlist, err := xspf.ReadPlaylist(filePath, a.logger)
	if err != nil {
		a.logger.Error(fmt.Sprintf("Ошибка при чтении XSPF файла: %s", err))
		return nil, err
	}

	// Сохраняем текущий плейлист
	a.currentPlaylist = playlist

	a.logger.Info(fmt.Sprintf("XSPF файл успешно открыт: %s", filePath))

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

// LogInfo добавляет информационное сообщение в лог
func (a *App) LogInfo(message string) {
	if a.logger != nil {
		a.logger.Info(message)
	}
}

// LogWarning добавляет предупреждение в лог
func (a *App) LogWarning(message string) {
	if a.logger != nil {
		a.logger.Warning(message)
	}
}

// LogError добавляет сообщение об ошибке в лог
func (a *App) LogError(message string) {
	if a.logger != nil {
		a.logger.Error(message)
	}
}
