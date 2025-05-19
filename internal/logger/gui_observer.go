package logger

import (
	"context"
	"fmt"
	"plyalisthelper/internal/models"
	"sync"
	"sync/atomic"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// GUIObserver наблюдатель для отправки логов в графический интерфейс
type GUIObserver struct {
	ctx        context.Context   // Контекст для отправки событий
	buffer     []models.LogEntry // Буфер для хранения логов
	mutex      sync.Mutex        // Мьютекс для безопасного доступа к буферу
	isReady    atomic.Bool       // Флаг, указывающий, готов ли фронтенд к приему событий
	useConsole bool              // Флаг для вывода в консоль
}

// NewGUIObserver создает новый наблюдатель для GUI
func NewGUIObserver(ctx context.Context, useConsole bool) *GUIObserver {
	return &GUIObserver{
		ctx:        ctx,
		buffer:     make([]models.LogEntry, 0),
		useConsole: useConsole,
	}
}

// SetReady устанавливает флаг готовности фронтенда
func (o *GUIObserver) SetReady(ready bool) {
	fmt.Printf("[DEBUG] GUIObserver.SetReady: Устанавливаем флаг готовности: %v\n", ready)
	o.isReady.Store(ready)
	fmt.Printf("[DEBUG] GUIObserver.SetReady: Флаг установлен, новое значение: %v\n", o.isReady.Load())
}

// OnNewLog обрабатывает новую запись лога
func (o *GUIObserver) OnNewLog(entry models.LogEntry) {
	fmt.Printf("[DEBUG] GUIObserver.OnNewLog: %s [%s] %s\n",
		entry.Timestamp.Format("15:04:05"), entry.Level, entry.Message)

	// Добавляем запись в буфер
	o.mutex.Lock()
	o.buffer = append(o.buffer, entry)
	o.mutex.Unlock()

	// Отправляем событие только если фронтенд готов
	isReady := o.isReady.Load()
	fmt.Printf("[DEBUG] GUIObserver: Флаг готовности фронтенда: %v\n", isReady)

	if isReady && o.ctx != nil {
		fmt.Println("[DEBUG] GUIObserver: Отправляем событие 'log_entry' во фронтенд")
		runtime.EventsEmit(o.ctx, "log_entry", entry)
	} else {
		fmt.Println("[DEBUG] GUIObserver: Событие не отправлено, фронтенд не готов")
	}

	// Если включен вывод в консоль, выводим сообщение
	if o.useConsole {
		levelStr := "INFO"
		switch entry.Level {
		case models.LogLevelWarning:
			levelStr = "WARNING"
		case models.LogLevelError:
			levelStr = "ERROR"
		}
		fmt.Printf("[%s] %s: %s\n", entry.Timestamp.Format("2006-01-02 15:04:05"), levelStr, entry.Message)
	}
}

// GetLogs возвращает все накопленные логи из буфера
func (o *GUIObserver) GetLogs() []models.LogEntry {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	// Создаем копию буфера, чтобы избежать гонок данных
	logs := make([]models.LogEntry, len(o.buffer))
	copy(logs, o.buffer)

	return logs
}

// LogObserver interface
type LogObserver interface {
	OnNewLog(entry models.LogEntry)
}
