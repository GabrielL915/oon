package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const maxLogSize = 10 * 1024 * 1024

var (
	mu     sync.Mutex
	file   *os.File
	logger *log.Logger
)

func Init(appDataDir string) error {
	logDir := filepath.Join(appDataDir, "logs")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return err
	}
	path := filepath.Join(logDir, "app.log")

	if info, err := os.Stat(path); err == nil && info.Size() > maxLogSize {
		_ = os.Remove(path)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	file = f
	logger = log.New(io.MultiWriter(f, os.Stderr), "", 0)
	return nil
}

func Info(msg string, args ...interface{}) {
	logf("INFO", msg, args...)
}

func Error(msg string, args ...interface{}) {
	logf("ERROR", msg, args...)
}

func logf(level, msg string, args ...interface{}) {
	mu.Lock()
	defer mu.Unlock()
	if logger == nil {
		return
	}
	ts := time.Now().Format("2006-01-02 15:04:05")
	formatted := fmt.Sprintf(msg, args...)
	logger.Printf("%s %s %s", ts, level, formatted)
}

func Close() {
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		_ = file.Close()
		file = nil
	}
}
