package logger

// Logger представляет интерфейс для логирования
type Logger interface {
	Info(message string)
	Warning(message string)
	Error(message string)
}

// NullLogger - реализация Logger, которая ничего не делает
// Используется, когда логгер не предоставлен
type NullLogger struct{}

func (l *NullLogger) Info(_ string)    {}
func (l *NullLogger) Warning(_ string) {}
func (l *NullLogger) Error(_ string)   {}

// GetNullLogger возвращает экземпляр NullLogger
func GetNullLogger() Logger {
	return &NullLogger{}
}
