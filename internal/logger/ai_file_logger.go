package logger

import (
	"fmt"
	"os"
	"time"
)

// FileLogger - реализация Logger для записи логов в файл
type FileLogger struct {
	filePath string
	file     *os.File
}

// NewFileLogger создает новый экземпляр FileLogger
func NewFileLogger(filePath string) (*FileLogger, error) {
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &FileLogger{
		filePath: filePath,
		file:     file,
	}, nil
}

// Close закрывает файл логов
func (l *FileLogger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// Info записывает информационное сообщение в файл
func (l *FileLogger) Info(message string) {
	l.writeLog("INFO", message)
}

// Warning записывает предупреждение в файл
func (l *FileLogger) Warning(message string) {
	l.writeLog("WARNING", message)
}

// Error записывает сообщение об ошибке в файл
func (l *FileLogger) Error(message string) {
	l.writeLog("ERROR", message)
}

// writeLog записывает сообщение в файл с указанным уровнем
func (l *FileLogger) writeLog(level, message string) {
	if l.file == nil {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logMessage := fmt.Sprintf("%s [%s] %s\n", timestamp, level, message)

	_, err := l.file.WriteString(logMessage)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка записи в лог-файл: %v\n", err)
	}
}
