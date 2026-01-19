package logger

import (
	"io"
	"log"
	"os"
)

// Logger provides logging functionality
type Logger struct {
	filename string
	logger   *log.Logger
	file     *os.File
}

// New creates a new logger that writes to both stdout and a file
func New(filename string) (*Logger, error) {
	logFile, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		return nil, err
	}

	multiWriter := io.MultiWriter(os.Stdout, logFile)
	logger := log.New(multiWriter, "", log.Ldate|log.Ltime|log.Lshortfile)

	return &Logger{
		filename: filename,
		logger:   logger,
		file:     logFile,
	}, nil
}

// Info logs an informational message
func (l *Logger) Info(message string) {
	l.logger.SetPrefix("[INFO] ")
	l.logger.Println(message)
}

// Warn logs a warning message
func (l *Logger) Warn(message string) {
	l.logger.SetPrefix("[WARN] ")
	l.logger.Println(message)
}

// Error logs an error message
func (l *Logger) Error(message string) {
	l.logger.SetPrefix("[ERROR] ")
	l.logger.Println(message)
}

// Close closes the log file
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}
