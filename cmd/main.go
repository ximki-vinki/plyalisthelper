package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"plyalisthelper/internal/models"
	"plyalisthelper/internal/xspf"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Укажите путь к XSPF-файлу в качестве аргумента")
		fmt.Println("Пример: go run cmd/main.go example.xspf")
		return
	}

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

// printPlaylistInfo выводит информацию о плейлисте
func printPlaylistInfo(playlist *models.Playlist) {
	fmt.Println("Playlist Information:")
	fmt.Printf("Title: %s\n", playlist.Title)
	fmt.Printf("File Path: %s\n", playlist.FilePath)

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
		if playlist.WorkingDir != models.NoCommonPathMessage {
			fmt.Printf("     Относительный путь: %s\n", track.GetRelativePath(playlist.WorkingDir))
		}
	}
}
