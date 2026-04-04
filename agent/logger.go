package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogLevel represents the severity of a log message
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ParseLogLevel converts a string to LogLevel
func ParseLogLevel(s string) LogLevel {
	switch s {
	case "debug":
		return DEBUG
	case "info":
		return INFO
	case "warn":
		return WARN
	case "error":
		return ERROR
	default:
		return INFO
	}
}

var (
	loggerInstance *Logger
	loggerOnce     sync.Once
	currentLevel   LogLevel = INFO
)

// Logger provides structured logging
type Logger struct {
	logDir   string
	mainFile string
	mu       sync.Mutex
}

// InitLogger initializes the global logger
func InitLogger(level LogLevel) error {
	currentLevel = level
	var err error
	loggerOnce.Do(func() {
		logsPath, logsErr := GetLogsPath()
		if logsErr != nil {
			err = logsErr
			return
		}
		if mkErr := os.MkdirAll(logsPath, 0755); mkErr != nil {
			err = mkErr
			return
		}
		loggerInstance = &Logger{
			logDir:   logsPath,
			mainFile: filepath.Join(logsPath, "secondmem.log"),
		}
	})
	return err
}

// GetLogger returns the global logger instance
func GetLogger() *Logger {
	if loggerInstance == nil {
		_ = InitLogger(INFO)
	}
	return loggerInstance
}

// SetLogLevel changes the current log level
func SetLogLevel(level LogLevel) {
	currentLevel = level
}

// Log writes a structured log entry
func Log(level LogLevel, component, message string, fields map[string]string) {
	if level < currentLevel {
		return
	}

	logger := GetLogger()
	if logger == nil {
		return
	}

	logger.mu.Lock()
	defer logger.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("[%s] [%s] [%s] %s", timestamp, level.String(), component, message)

	if len(fields) > 0 {
		for k, v := range fields {
			entry += fmt.Sprintf(" %s=%s", k, v)
		}
	}
	entry += "\n"

	// Write to main log
	f, err := os.OpenFile(logger.mainFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		f.WriteString(entry)
		f.Close()
	}

	// Also print to stdout for INFO and above
	if level >= INFO {
		fmt.Print(entry)
	}
}

// Debug logs at DEBUG level
func Debug(component, message string, fields ...map[string]string) {
	var f map[string]string
	if len(fields) > 0 {
		f = fields[0]
	}
	Log(DEBUG, component, message, f)
}

// Info logs at INFO level
func Info(component, message string, fields ...map[string]string) {
	var f map[string]string
	if len(fields) > 0 {
		f = fields[0]
	}
	Log(INFO, component, message, f)
}

// Warn logs at WARN level
func Warn(component, message string, fields ...map[string]string) {
	var f map[string]string
	if len(fields) > 0 {
		f = fields[0]
	}
	Log(WARN, component, message, f)
}

// Error logs at ERROR level
func Error(component, message string, fields ...map[string]string) {
	var f map[string]string
	if len(fields) > 0 {
		f = fields[0]
	}
	Log(ERROR, component, message, f)
}

// LogOperation writes to an operation-specific log file
func LogOperation(operation, message string) {
	logger := GetLogger()
	if logger == nil {
		return
	}

	logger.mu.Lock()
	defer logger.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	entry := fmt.Sprintf("%s | %s | %s\n", timestamp, operation, message)

	logFile := filepath.Join(logger.logDir, operation+".log")
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		f.WriteString(entry)
		f.Close()
	}
}
