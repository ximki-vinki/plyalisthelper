package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"plyalisthelper/internal/logger"
	"plyalisthelper/internal/models"
	"plyalisthelper/internal/xspf"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx             context.Context
	currentPlaylist *models.Playlist
	logger          *logger.ObservableLogger
}

// NewApp creates a new App application struct
func NewApp() *App {
	app := &App{}
	// Создаем логгер
	app.logger = logger.NewObservableLogger()
	return app
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Инициализируем универсального наблюдателя для GUI
	uniObserver := logger.NewUniversalObserver(
		func(entry models.LogEntry) {
			// Отправляем лог в фронтенд через событие
			runtime.EventsEmit(a.ctx, "log_entry", entry)
		},
		func(stats logger.LogStats) {
			// Отправляем статистику в фронтенд через событие
			runtime.EventsEmit(a.ctx, "log_stats", stats)
		},
		false, // Не выводим в консоль, так как это GUI
	)

	// Добавляем наблюдателя к логгеру
	a.logger.AddObserver(uniObserver)
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Привет %s, начинаем работу!", name)
}

// OpenXSPFFile открывает диалог выбора файла и загружает XSPF плейлист
func (a *App) OpenXSPFFile() (*models.Playlist, error) {
	// Сбрасываем статистику логов перед загрузкой нового плейлиста
	a.ClearLogs() // Очищаем все логи и сбрасываем статистику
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
		a.logger.Error(fmt.Sprintf("Ошибка при открытии диалога выбора файла: %v", err))
		return nil, err
	}

	// Если пользователь отменил выбор файла
	if filePath == "" {
		a.logger.Info("Выбор файла отменен пользователем")
		return nil, nil
	}

	a.logger.Info(fmt.Sprintf("Выбран файл: %s", filePath))

	// Подготавливаем логгер для загрузки плейлиста

	// Загружаем плейлист
	a.logger.Info("Загружаем плейлист...")

	// Читаем плейлист, передавая наш логгер для отображения прогресса в реальном времени
	playlist, err := xspf.ReadPlaylist(filePath, a.logger)
	if err != nil {
		a.logger.Error(fmt.Sprintf("Ошибка при загрузке плейлиста: %v", err))
		return nil, err
	}

	// Сохраняем текущий плейлист
	a.currentPlaylist = playlist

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
	if a.logger == nil {
		return []models.LogEntry{}
	}
	return a.logger.GetLogs()
}

// GetLogStats возвращает статистику логирования
func (a *App) GetLogStats() logger.LogStats {
	if a.logger == nil {
		return logger.LogStats{}
	}
	return a.logger.GetStats()
}

// SaveLogsToFile сохраняет логи в файл
func (a *App) SaveLogsToFile() (string, error) {
	if a.logger == nil {
		return "", fmt.Errorf("логгер не инициализирован")
	}

	// Создаем имя файла на основе текущей даты и времени
	timeStr := time.Now().Format("2006-01-02_15-04-05")
	fileName := fmt.Sprintf("playlist_log_%s.log", timeStr)

	// Определяем путь к файлу в текущей директории
	workingDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("ошибка при получении текущей директории: %w", err)
	}

	filePath := filepath.Join(workingDir, fileName)

	// Сохраняем логи в файл
	err = a.logger.SaveLogsToFile(filePath)
	if err != nil {
		return "", fmt.Errorf("ошибка при сохранении логов в файл: %w", err)
	}

	return filePath, nil
}

// ClearLogs очищает все логи
func (a *App) ClearLogs() {
	if a.logger != nil {
		a.logger.ClearLogs()
		a.logger.ResetStats()
	}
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
