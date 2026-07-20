package logger

import (
	"log"
	"os"
)

// Logger is a simple wrapper for centralized logging
type Logger struct {
	*log.Logger
}

// NewLogger initializes a new logger instance
func NewLogger() *Logger {
	return &Logger{
		Logger: log.New(os.Stdout, "[NOVA] ", log.Ldate|log.Ltime|log.Lshortfile),
	}
}

// Info logs informational messages
func (l *Logger) Info(format string, v ...interface{}) {
	l.Printf("INFO: "+format, v...)
}

// Error logs error messages
func (l *Logger) Error(format string, v ...interface{}) {
	l.Printf("ERROR: "+format, v...)
}

// Debug logs debug messages if environment is development
func (l *Logger) Debug(format string, v ...interface{}) {
	if os.Getenv("APP_ENV") == "development" {
		l.Printf("DEBUG: "+format, v...)
	}
}

// Fatal logs fatal errors and exits the application
func (l *Logger) Fatal(format string, v ...interface{}) {
	l.Fatalf("FATAL: "+format, v...)
}
