package main

import (
	"fmt"
	"log"
	"os"

	"plyalisthelper/internal/xspf"
)

func main() {
	// Проверяем, указан ли путь к файлу в аргументах командной строки
	if len(os.Args) < 2 {
		fmt.Println("Укажите путь к XSPF-файлу в качестве аргумента")
		fmt.Println("Пример: go run cmd/main.go example.xspf")
		return
	}

	// Получаем путь к файлу из аргументов
	filePath := os.Args[1]

	// Читаем XSPF-файл
	playlist, err := xspf.ReadXSPF(filePath)
	if err != nil {
		log.Fatalf("Ошибка при чтении файла: %v", err)
	}

	fmt.Println("Playlist Information:")
	fmt.Printf("Title: %s\n", playlist.Title)
	fmt.Printf("File Path: %s\n", playlist.FilePath)

	if playlist.WorkingDir != xspf.NoCommonPathMessage {
		fmt.Printf("Working Directory: %s\n", playlist.WorkingDir)
	} else {
		fmt.Println("Working Directory: Общий путь не найден")
	}

	fmt.Println("Track Directories:")
	for i, dir := range playlist.TracksDir {
		fmt.Printf("  %d. %s\n", i+1, dir)
	}
}
