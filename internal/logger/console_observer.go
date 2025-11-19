package logger

import (
	"fmt"
	"plyalisthelper/internal/models"
	"time"
)

// ConsoleObserver реализует интерфейс LogObserver для вывода логов в консоль
type ConsoleObserver struct{}

// OnNewLog выводит новую запись лога в консоль
func (c *ConsoleObserver) OnNewLog(entry models.LogEntry) {
	fmt.Printf("[%s] %s: %s\n", entry.Timestamp.Format(time.RFC3339), entry.Level, entry.Message)
}

// OnStatsUpdate обрабатывает обновление статистики (в консольной версии не используется)
func (c *ConsoleObserver) OnStatsUpdate(stats LogStats) {
	// В консольной версии мы не отображаем статистику
	// Но можно раскомментировать этот код, если нужно отображать статистику
	// fmt.Printf("Статистика: Всего: %d, Успешно: %d, Ошибок: %d\n", stats.Total, stats.Completed, stats.Failed)
}
