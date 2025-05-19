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

	// Создаем пустой плейлист для логгера
	playlist := &models.Playlist{}

	// Создаем логгер
	playlistLogger := logger.NewPlaylistLogger(playlist)

	// Сохраняем логгер в приложении
	a.logger = playlistLogger

	// Создаем GUI обсервер и добавляем его к логгеру
	// Важно делать это после сохранения логгера в приложении
	guiObserver := logger.NewGUIObserver(a.ctx)
	playlistLogger.AddObserver(guiObserver)

	// Отправляем тестовое сообщение, чтобы убедиться, что логгер работает
	a.logger.Info("Приложение запущено и готово к работе")
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Привет %s, начинаем работу!", name)
}

// OpenXSPFFile открывает диалог выбора файла и загружает XSPF плейлист
func (a *App) OpenXSPFFile() (*models.Playlist, error) {
	// Начинаем загрузку плейлиста
	fmt.Println("OpenXSPFFile: Начинаем загрузку плейлиста...")
	a.logger.Info("Начинаем загрузку плейлиста...")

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
		fmt.Println("OpenXSPFFile: Ошибка при открытии диалога выбора файла:", err)
		a.logger.Error(fmt.Sprintf("Ошибка при открытии диалога выбора файла: %v", err))
		return nil, err
	}

	// Если пользователь отменил выбор файла
	if filePath == "" {
		fmt.Println("OpenXSPFFile: Выбор файла отменен пользователем")
		a.logger.Info("Выбор файла отменен пользователем")
		return nil, nil
	}

	fmt.Println("OpenXSPFFile: Выбран файл:", filePath)
	a.logger.Info(fmt.Sprintf("Выбран файл: %s", filePath))

	// Подготавливаем логгер для загрузки плейлиста

	// Загружаем плейлист
	fmt.Println("OpenXSPFFile: Загружаем плейлист...")
	a.logger.Info("Загружаем плейлист...")

	// Читаем плейлист, передавая наш логгер для отображения прогресса в реальном времени
	playlist, err := xspf.ReadPlaylist(filePath, a.logger)
	if err != nil {
		fmt.Println("OpenXSPFFile: Ошибка при загрузке плейлиста:", err)
		a.logger.Error(fmt.Sprintf("Ошибка при загрузке плейлиста: %v", err))
		return nil, err
	}

	// Сохраняем текущий плейлист
	fmt.Println("OpenXSPFFile: Сохраняем текущий плейлист")
	a.currentPlaylist = playlist

	// Проверяем данные плейлиста перед возвратом
	fmt.Printf("OpenXSPFFile: Плейлист успешно загружен: %s (%d треков)\n", playlist.Title, len(playlist.Tracks))
	fmt.Printf("OpenXSPFFile: Данные плейлиста: Title=%s, FilePath=%s, WorkingDir=%s, Tracks=%d\n",
		playlist.Title, playlist.FilePath, playlist.WorkingDir, len(playlist.Tracks))

	a.logger.Info(fmt.Sprintf("Плейлист успешно загружен: %s (%d треков)", playlist.Title, len(playlist.Tracks)))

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

// GetLogEntries возвращает все записи логов
func (a *App) GetLogEntries() []models.LogEntry {
	// Для PlaylistLogger мы можем получить логи через приведение типов
	if playlistLogger, ok := a.logger.(*logger.PlaylistLogger); ok {
		return playlistLogger.GetLogs()
	}
	return []models.LogEntry{}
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
