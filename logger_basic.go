// logger_basic.go
package logger

import (
	"fmt"
	"time"
)

// Level — уровень логирования
type Level int

// Константы уровней через iota
const (
	DEBUG Level = iota
	INFO
	WARNING
	ERROR
	FATAL
)

// String возвращает строковое представление уровня
func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARNING:
		return "WARNING"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Глобальная переменная для минимального уровня
var minLevel = DEBUG

// SetMinLevel устанавливает минимальный уровень логирования
func SetMinLevel(level Level) {
	minLevel = level
}

// Log — основная функция логирования
func Log(level Level, msg string, args ...any) {
	// Фильтрация по уровню
	if level < minLevel {
		return
	}

	// Формируем сообщение: msg + args через пробелы
	allArgs := append([]any{msg}, args...)
	message := fmt.Sprintln(allArgs...) // добавляет пробелы и \n
	message = message[:len(message)-1]  // убираем \n

	// Формат: <timestamp> [LEVEL] <message>
	timestamp := time.Now().UTC().Format(time.RFC3339)
	fmt.Printf("%s [%s] %s\n", timestamp, level.String(), message)
}

// Обёртки для каждого уровня
func Debug(msg string, args ...any) {
	Log(DEBUG, msg, args...)
}

func Info(msg string, args ...any) {
	Log(INFO, msg, args...)
}

func Warning(msg string, args ...any) {
	Log(WARNING, msg, args...)
}

func Error(msg string, args ...any) {
	Log(ERROR, msg, args...)
}

// Fatal — логирует, затем паникует с msg (без args)
func Fatal(msg string, args ...any) {
	Log(FATAL, msg, args...)
	panic(msg)
}
