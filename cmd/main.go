package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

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
	default:
		// Если команда не указана, используем первый аргумент как путь к файлу
		filePath := os.Args[1]
		playlist, err := xspf.ReadPlaylist(filePath)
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
	fmt.Println("  workingdir   - Тестирование изменения рабочей директории")
	fmt.Println("  tracks       - Тестирование работы с треками")
	fmt.Println("  metadata     - Тестирование чтения метаданных")
	fmt.Println("")
	fmt.Println("Примеры:")
	fmt.Println("  go run cmd/main.go workingdir /home/ximki-vinki/GolandProjects/plyalisthelper/test_data/5 stars.xspf")
	fmt.Println("  go run cmd/main.go tracks /home/ximki-vinki/GolandProjects/plyalisthelper/test_data/5 stars.xspf")
	fmt.Println("  go run cmd/main.go metadata /path/to/file.flac")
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

// printPlaylistInfo выводит информацию о плейлисте
func printPlaylistInfo(playlist *models.Playlist) {
	fmt.Fprintln(os.Stderr, "Playlist Information:")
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
	for i, track := range playlist.Tracks {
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
}
