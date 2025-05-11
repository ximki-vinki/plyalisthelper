package main

import (
	"fmt"
	"log"
	"os"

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

	printPlaylistInfo(playlist)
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
	for i, dir := range playlist.TracksDir {
		fmt.Printf("  %d. %s\n", i+1, dir)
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
