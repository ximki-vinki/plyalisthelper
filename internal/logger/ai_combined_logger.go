package logger

// CombinedLogger - логгер, который отправляет сообщения нескольким логгерам
type CombinedLogger struct {
	loggers []Logger
}

// NewCombinedLogger создает новый экземпляр CombinedLogger
func NewCombinedLogger(loggers ...Logger) *CombinedLogger {
	return &CombinedLogger{
		loggers: loggers,
	}
}

// AddLogger добавляет логгер в список
func (l *CombinedLogger) AddLogger(logger Logger) {
	l.loggers = append(l.loggers, logger)
}

// Info отправляет информационное сообщение всем логгерам
func (l *CombinedLogger) Info(message string) {
	for _, logger := range l.loggers {
		logger.Info(message)
	}
}

// Warning отправляет предупреждение всем логгерам
func (l *CombinedLogger) Warning(message string) {
	for _, logger := range l.loggers {
		logger.Warning(message)
	}
}

// Error отправляет сообщение об ошибке всем логгерам
func (l *CombinedLogger) Error(message string) {
	for _, logger := range l.loggers {
		logger.Error(message)
	}
}
