package logger

import (
	"fmt"
	"plyalisthelper/internal/models"
)

// UniversalObserver - универсальный обсервер для логирования
// Может использоваться как для GUI, так и для терминала
type UniversalObserver struct {
	onNewLog      func(entry models.LogEntry)
	onStatsUpdate func(stats LogStats)
	useConsole    bool // Флаг для вывода в консоль
}

// NewUniversalObserver создает новый универсальный обсервер
func NewUniversalObserver(onNewLog func(entry models.LogEntry), onStatsUpdate func(stats LogStats), useConsole bool) *UniversalObserver {
	return &UniversalObserver{
		onNewLog:      onNewLog,
		onStatsUpdate: onStatsUpdate,
		useConsole:    useConsole,
	}
}

// OnNewLog обрабатывает новую запись лога
func (o *UniversalObserver) OnNewLog(entry models.LogEntry) {
	// Вызываем обработчик, если он задан
	if o.onNewLog != nil {
		o.onNewLog(entry)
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

// OnStatsUpdate обрабатывает обновление статистики
func (o *UniversalObserver) OnStatsUpdate(stats LogStats) {
	// Вызываем обработчик, если он задан
	if o.onStatsUpdate != nil {
		o.onStatsUpdate(stats)
	}

	// Если включен вывод в консоль, выводим статистику
	if o.useConsole {
		fmt.Printf("Статистика логов: Всего: %d, Успешно: %d, Ошибок: %d\n",
			stats.Total, stats.Completed, stats.Failed)
	}
}
