package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"plyalisthelper/internal/logger"
	"plyalisthelper/internal/metadata"
	"plyalisthelper/internal/models"
	"plyalisthelper/internal/xspf"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	// Создаем лог-файл с текущей датой в имени
	logFileName := "playlist_log_" + time.Now().Format("2006-01-02_15-04-05") + ".log"
	fileLogger, err := logger.NewFileLogger(logFileName)
	if err != nil {
		log.Printf("Ошибка создания лог-файла: %v", err)
	} else {
		defer fileLogger.Close()
		log.Printf("Логи будут сохранены в файл: %s", logFileName)
	}

	// Выбор функциональности для тестирования
	switch os.Args[1] {
	case "workingdir":
		// Тестирование изменения рабочей директории
		testWorkingDir()
	case "tracks":
		// Тестирование работы с треками
		testTracks()
	case "metadata":
		// Тестирование чтения метаданных
		testMetadata()
	case "metadata-observer":
		// Тестирование чтения плейлиста с использованием обсервера
		testPlaylistWithObserver()
	default:
		// Если команда не указана, используем первый аргумент как путь к файлу
		filePath := os.Args[1]

		// Создаем обсервер для логирования в терминал
		terminalObserver := logger.NewUniversalObserver(
			nil,  // Не нужен обработчик для новых логов
			nil,  // Не нужен обработчик для обновления статистики
			true, // Включаем вывод в консоль
		)

		// Создаем обсервабл логгер
		observableLogger := logger.NewObservableLogger()

		// Добавляем обсервер к логгеру
		observableLogger.AddObserver(terminalObserver)

		// Создаем комбинированный логгер
		combinedLogger := logger.NewCombinedLogger(fileLogger, observableLogger)

		// Читаем плейлист с использованием логгера
		playlist, err := readPlaylistWithLogging(filePath, combinedLogger)
		if err != nil {
			log.Fatalf("Ошибка при чтении файла: %v", err)
		}

		// Если рабочая директория не установлена и есть треки,
		// пытаемся установить рабочую директорию из директории плейлиста
		if playlist.WorkingDir == "" && len(playlist.Tracks) > 0 {
			playlistDir := filepath.Dir(playlist.FilePath)
			err = playlist.SetWorkingDir(playlistDir)
			if err != nil {
				// Если не удалось установить директорию плейлиста как рабочую,
				// пробуем использовать директорию первого трека
				if len(playlist.Tracks) > 0 {
					trackDir := filepath.Dir(playlist.Tracks[0].FilePath)
					err = playlist.SetWorkingDir(trackDir)
					if err != nil {
						fmt.Printf("Предупреждение: не удалось установить рабочую директорию: %v\n", err)
					}
				}
			}
		}

		// Показываем информацию о плейлисте
		printPlaylistInfo(playlist)

		// Если рабочая директория не установлена и есть треки,
		// пытаемся установить рабочую директорию из директории плейлиста
		if playlist.WorkingDir == "" && len(playlist.Tracks) > 0 {
			playlistDir := filepath.Dir(playlist.FilePath)
			err = playlist.SetWorkingDir(playlistDir)
			if err != nil {
				// Если не удалось установить директорию плейлиста как рабочую,
				// пробуем использовать директорию первого трека
				if len(playlist.Tracks) > 0 {
					trackDir := filepath.Dir(playlist.Tracks[0].FilePath)
					err = playlist.SetWorkingDir(trackDir)
					if err != nil {
						fmt.Printf("Предупреждение: не удалось установить рабочую директорию: %v\n", err)
					}
				}
			}
		}

		// Показываем информацию о плейлисте
		printPlaylistInfo(playlist)
	}
}

// printHelp выводит справку по использованию программы
// testMetadata тестирует чтение метаданных из аудиофайлов
func testMetadata() {
	if len(os.Args) < 3 {
		fmt.Println("Укажите путь к аудиофайлу в качестве аргумента")
		fmt.Println("Пример: go run cmd/main.go metadata /path/to/file.flac")
		return
	}

	filePath := os.Args[2]

	// Проверяем существование файла
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Printf("Ошибка: файл %s не существует\n", filePath)
		return
	}

	// Получаем метаданные из файла, используя NullLogger, так как у нас нет плейлиста
	nullLogger := logger.GetNullLogger()
	track, err := metadata.ReadTrackMetadata(filePath, nullLogger)
	if err != nil {
		fmt.Printf("Ошибка при чтении метаданных: %v\n", err)
		return
	}

	// Выводим информацию о треке
	fmt.Println("===== МЕТАДАННЫЕ ТРЕКА =====")
	fmt.Printf("Файл: %s\n", filePath)
	fmt.Printf("Название: %s\n", track.Title)
	fmt.Printf("Исполнитель: %s\n", track.Artist)
	fmt.Printf("Альбом: %s\n", track.Album)
	fmt.Printf("Номер трека: %s\n", track.TrackNumber)
	fmt.Printf("Дата: %s\n", track.Date)

	fmt.Printf("Формат: %s\n", filepath.Ext(filePath))
}

func printHelp() {
	fmt.Println("Использование:")
	fmt.Println("  go run cmd/main.go [команда] [аргументы]")
	fmt.Println("")
	fmt.Println("Доступные команды:")
	fmt.Println("  workingdir       - Тестирование изменения рабочей директории")
	fmt.Println("  tracks           - Тестирование работы с треками")
	fmt.Println("  metadata         - Тестирование чтения метаданных")
	fmt.Println("  metadata-observer - Тестирование чтения плейлиста с использованием обсервера")
	fmt.Println("")
	fmt.Println("Примеры:")
	fmt.Println("  go run cmd/main.go workingdir /home/ximki-vinki/GolandProjects/plyalisthelper/test_data/5 stars.xspf")
	fmt.Println("  go run cmd/main.go tracks /home/ximki-vinki/GolandProjects/plyalisthelper/test_data/5 stars.xspf")
	fmt.Println("  go run cmd/main.go metadata /path/to/file.flac")
	fmt.Println("  go run cmd/main.go metadata-observer test_playlist.xspf")
	fmt.Println("  go run cmd/main.go example.xspf")
}

// testWorkingDir тестирует функциональность изменения рабочей директории плейлиста
func testWorkingDir() {
	if len(os.Args) < 3 {
		fmt.Println("Укажите путь к XSPF-файлу в качестве аргумента")
		fmt.Println("Пример: go run cmd/main.go workingdir example.xspf")
		return
	}

	filePath := os.Args[2]

	playlist, err := xspf.ReadPlaylist(filePath)
	if err != nil {
		log.Fatalf("Ошибка при чтении файла: %v", err)
	}

	// 1. Показываем текущую информацию о плейлисте
	fmt.Println("===== ИСХОДНАЯ ИНФОРМАЦИЯ О ПЛЕЙЛИСТЕ =====")
	printPlaylistInfo(playlist)

	// 2. Меняем рабочую директорию на новую
	newDir := "/tmp/new_music_dir"
	fmt.Printf("\n\n===== ИЗМЕНЕНИЕ РАБОЧЕЙ ДИРЕКТОРИИ НА %s =====\n", newDir)
	err = playlist.SetWorkingDir(newDir)
	if err != nil {
		fmt.Printf("Ошибка при изменении рабочей директории: %v\n", err)
	} else {
		// 3. Показываем обновленную информацию
		fmt.Println("\n===== ИНФОРМАЦИЯ О ПЛЕЙЛИСТЕ ПОСЛЕ ИЗМЕНЕНИЯ ДИРЕКТОРИИ =====")
		printPlaylistInfo(playlist)

		// 4. Возвращаем директорию к значению по умолчанию
		defaultDir := "/media/ximki-vinki/C487EA472D10D620/music"
		fmt.Printf("\n\n===== ВОЗВРАТ К ДИРЕКТОРИИ ПО УМОЛЧАНИЮ %s =====\n", defaultDir)
		err = playlist.SetWorkingDir(defaultDir)
		if err != nil {
			fmt.Printf("Ошибка при возврате к директории по умолчанию: %v\n", err)
		} else {
			fmt.Println("\n===== ИНФОРМАЦИЯ О ПЛЕЙЛИСТЕ ПОСЛЕ ВОЗВРАТА К ДИРЕКТОРИИ ПО УМОЛЧАНИЮ =====")
			printPlaylistInfo(playlist)
		}
	}
}

// testTracks тестирует функциональность работы с треками плейлиста
func testTracks() {
	if len(os.Args) < 3 {
		fmt.Println("Укажите путь к XSPF-файлу в качестве аргумента")
		fmt.Println("Пример: go run cmd/main.go tracks example.xspf")
		return
	}

	filePath := os.Args[2]

	playlist, err := xspf.ReadPlaylist(filePath)
	if err != nil {
		log.Fatalf("Ошибка при чтении файла: %v", err)
	}

	fmt.Println("===== ИНФОРМАЦИЯ О ТРЕКАХ ПЛЕЙЛИСТА =====")

	// Выводим информацию о каждом треке
	fmt.Printf("Всего треков: %d\n\n", len(playlist.Tracks))

	for i, track := range playlist.Tracks {
		fmt.Printf("Трек #%d:\n", i+1)
		fmt.Printf("  Имя файла: %s\n", track.GetFileName())
		fmt.Printf("  Полный путь: %s\n", track.FilePath)

		if track.Title != "" {
			fmt.Printf("  Название: %s\n", track.Title)
		}

		if track.Artist != "" {
			fmt.Printf("  Исполнитель: %s\n", track.Artist)
		}

		if track.Album != "" {
			fmt.Printf("  Альбом: %s\n", track.Album)
		}

		// Получаем расширение файла
		ext := filepath.Ext(track.FilePath)
		fmt.Printf("  Формат: %s\n", ext)

		// Получаем размер директории
		dir := filepath.Dir(track.FilePath)
		fmt.Printf("  Директория: %s\n", dir)

		// Если есть рабочая директория, показываем относительный путь
		if playlist.WorkingDir != models.NoCommonPathMessage {
			relPath := track.GetRelativePath(playlist.WorkingDir)
			fmt.Printf("  Относительный путь: %s\n", relPath)
		}

		fmt.Println()
	}

	// Статистика по форматам файлов
	fmt.Println("===== СТАТИСТИКА ПО ФОРМАТАМ =====")
	formats := make(map[string]int)
	for _, track := range playlist.Tracks {
		ext := filepath.Ext(track.FilePath)
		formats[ext]++
	}

	for format, count := range formats {
		fmt.Printf("%s: %d файлов\n", format, count)
	}
}

// readPlaylistWithLogging читает плейлист с использованием логгера
func readPlaylistWithLogging(filePath string, log logger.Logger) (*models.Playlist, error) {
	// Читаем плейлист
	playlist, err := xspf.ReadPlaylist(filePath)
	if err != nil {
		log.Error("Ошибка при чтении плейлиста: " + err.Error())
		return nil, err
	}

	// Добавляем логгер плейлиста в комбинированный логгер, если это CombinedLogger
	if combinedLogger, ok := log.(*logger.CombinedLogger); ok {
		playlistLogger := logger.NewPlaylistLogger(playlist)
		combinedLogger.AddLogger(playlistLogger)
	}

	// Если это ObservableLogger, добавляем логи плейлиста в него
	if observableLogger, ok := log.(*logger.ObservableLogger); ok {
		for _, logEntry := range playlist.Logs {
			switch logEntry.Level {
			case models.LogLevelInfo:
				observableLogger.Info(logEntry.Message)
			case models.LogLevelWarning:
				observableLogger.Warning(logEntry.Message)
			case models.LogLevelError:
				observableLogger.Error(logEntry.Message)
			}
		}
	}

	// Выводим информацию о логах
	log.Info("Всего записей в логе плейлиста: " + fmt.Sprintf("%d", len(playlist.Logs)))

	// Копируем все логи из плейлиста в файловый логгер
	for _, logEntry := range playlist.Logs {
		switch logEntry.Level {
		case models.LogLevelInfo:
			log.Info(logEntry.Message)
		case models.LogLevelWarning:
			log.Warning(logEntry.Message)
		case models.LogLevelError:
			log.Error(logEntry.Message)
		}
	}

	// Выводим логи в консоль
	fmt.Println("\n===== ЛОГИ ПЛЕЙЛИСТА =====")
	for _, logStr := range playlist.GetLogsAsStrings() {
		fmt.Println(logStr)
	}

	return playlist, nil
}

func printPlaylistInfo(playlist *models.Playlist) {
	// Сначала выводим логи
	fmt.Println("\n===== ЛОГИ ПЛЕЙЛИСТА =====")
	for _, logStr := range playlist.GetLogsAsStrings() {
		fmt.Println(logStr)
	}

	fmt.Fprintln(os.Stderr, "\nPlaylist Information:")
	fmt.Fprintf(os.Stderr, "Title: %s\n", playlist.Title)
	fmt.Fprintf(os.Stderr, "File Path: %s\n", playlist.FilePath)

	if playlist.WorkingDir != models.NoCommonPathMessage {
		fmt.Printf("Working Directory: %s\n", playlist.WorkingDir)
	} else {
		fmt.Println("Working Directory: Общий путь не найден")
	}

	fmt.Println("Track Directories:")
	// Получаем уникальные директории из треков
	dirsMap := make(map[string]struct{})
	for _, track := range playlist.Tracks {
		dir := filepath.Dir(track.FilePath)
		dirsMap[dir] = struct{}{}
	}

	// Выводим директории
	i := 1
	for dir := range dirsMap {
		fmt.Printf("  %d. %s\n", i, dir)
		i++
	}

	fmt.Printf("\nТреки (%d):\n", len(playlist.Tracks))
	// Ограничиваем вывод первыми 10 треками
	maxTracks := 10
	if len(playlist.Tracks) < maxTracks {
		maxTracks = len(playlist.Tracks)
	}

	for i := 0; i < maxTracks; i++ {
		track := playlist.Tracks[i]
		fmt.Printf("  %d. %s\n", i+1, track.GetFileName())
		if track.Title != "" {
			fmt.Printf("     Название: %s\n", track.Title)
		}
		if track.Artist != "" {
			fmt.Printf("     Исполнитель: %s\n", track.Artist)
		}
		if track.Album != "" {
			fmt.Printf("     Альбом: %s\n", track.Album)
		}
		if track.TrackNumber != "" {
			fmt.Printf("     Номер трека: %s\n", track.TrackNumber)
		}
		if track.Date != "" {
			fmt.Printf("     Дата: %s\n", track.Date)
		}
		if playlist.WorkingDir != models.NoCommonPathMessage {
			fmt.Printf("     Относительный путь: %s\n", track.GetRelativePath(playlist.WorkingDir))
		}
	}

	// Если треков больше, чем мы показали
	if len(playlist.Tracks) > maxTracks {
		fmt.Printf("\n... и еще %d треков (показаны только первые %d)\n", len(playlist.Tracks)-maxTracks, maxTracks)
	}
}

// testMetadataWithObserver тестирует чтение метаданных с использованием обсервера
func testMetadataWithObserver() {
	if len(os.Args) < 3 {
		fmt.Println("Укажите путь к аудиофайлу в качестве аргумента")
		return
	}

	filePath := os.Args[2]

	// Проверяем существование файла
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Printf("Файл не найден: %s\n", filePath)
		return
	}

	// Создаем обсервабл логгер
	observableLogger := logger.NewObservableLogger()

	// Создаем универсальный обсервер для терминала
	terminalObserver := logger.NewUniversalObserver(
		nil,  // Не нужен обработчик для новых логов
		nil,  // Не нужен обработчик для обновления статистики
		true, // Включаем вывод в консоль
	)

	// Добавляем обсервер к логгеру
	observableLogger.AddObserver(terminalObserver)

	// Логируем начало процесса
	observableLogger.Info(fmt.Sprintf("Начинаем чтение метаданных из файла: %s", filePath))

	// Читаем метаданные
	track, err := metadata.ReadTrackMetadata(filePath, observableLogger)
	if err != nil {
		observableLogger.Error(fmt.Sprintf("Ошибка при чтении метаданных: %v", err))
		return
	}

	// Логируем успешное чтение метаданных
	observableLogger.Info("Метаданные успешно прочитаны")

	// Логируем только основные метаданные, без вывода всех данных о треке
	if track.Title != "" {
		observableLogger.Info(fmt.Sprintf("Название: %s", track.Title))
	}
	if track.Artist != "" {
		observableLogger.Info(fmt.Sprintf("Исполнитель: %s", track.Artist))
	}
	if track.Album != "" {
		observableLogger.Info(fmt.Sprintf("Альбом: %s", track.Album))
	}

	// Выводим статистику логов
	stats := observableLogger.GetStats()
	fmt.Println("\nСтатистика логов:")
	fmt.Printf("Всего записей: %d\n", stats.Total)
	fmt.Printf("Успешных операций: %d\n", stats.Completed)
	fmt.Printf("Ошибок: %d\n", stats.Failed)

	// Сохраняем логи в файл
	logFileName := "metadata_log_" + time.Now().Format("2006-01-02_15-04-05") + ".log"
	err = observableLogger.SaveLogsToFile(logFileName)
	if err != nil {
		fmt.Printf("Ошибка при сохранении логов в файл: %v\n", err)
	} else {
		fmt.Printf("Логи сохранены в файл: %s\n", logFileName)
	}
}

// testPlaylistWithObserver тестирует чтение плейлиста с использованием обсервера
func testPlaylistWithObserver() {
	if len(os.Args) < 3 {
		fmt.Println("Укажите путь к XSPF-файлу в качестве аргумента")
		fmt.Println("Пример: go run cmd/main.go metadata-observer test_playlist.xspf")
		return
	}

	filePath := os.Args[2]

	// Проверяем существование файла
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Printf("Файл не найден: %s\n", filePath)
		return
	}

	// Создаем обсервабл логгер
	observableLogger := logger.NewObservableLogger()

	// Создаем универсальный обсервер для терминала
	terminalObserver := logger.NewUniversalObserver(
		nil,  // Не нужен обработчик для новых логов
		nil,  // Не нужен обработчик для обновления статистики
		true, // Включаем вывод в консоль
	)

	// Добавляем обсервер к логгеру
	observableLogger.AddObserver(terminalObserver)

	// Логируем начало процесса
	observableLogger.Info(fmt.Sprintf("Начинаем чтение плейлиста из файла: %s", filePath))

	// Читаем плейлист с использованием нашего логгера
	playlist, err := xspf.ReadPlaylist(filePath, observableLogger)
	if err != nil {
		observableLogger.Error(fmt.Sprintf("Ошибка при чтении плейлиста: %v", err))
		return
	}

	// Добавляем логи из плейлиста в наш логгер
	for _, entry := range playlist.Logs {
		switch entry.Level {
		case models.LogLevelInfo:
			observableLogger.Info(entry.Message)
		case models.LogLevelWarning:
			observableLogger.Warning(entry.Message)
		case models.LogLevelError:
			observableLogger.Error(entry.Message)
		}
	}

	// Логируем информацию о плейлисте
	observableLogger.Info(fmt.Sprintf("Плейлист успешно загружен: %s (%d треков)", playlist.Title, len(playlist.Tracks)))

	// Выводим статистику логов
	stats := observableLogger.GetStats()
	fmt.Println("\nСтатистика логов:")
	fmt.Printf("Всего записей: %d\n", stats.Total)
	fmt.Printf("Успешных операций: %d\n", stats.Completed)
	fmt.Printf("Ошибок: %d\n", stats.Failed)

	// Сохраняем логи в файл
	logFileName := "playlist_log_" + time.Now().Format("2006-01-02_15-04-05") + ".log"
	err = observableLogger.SaveLogsToFile(logFileName)
	if err != nil {
		fmt.Printf("Ошибка при сохранении логов в файл: %v\n", err)
	} else {
		fmt.Printf("Логи сохранены в файл: %s\n", logFileName)
	}
}
