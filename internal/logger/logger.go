package logger

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

var (
	currentLevel = INFO
	logger       = log.New(os.Stdout, "", 0)
)

// SetLevel 设置日志级别
func SetLevel(level LogLevel) {
	currentLevel = level
}

// formatMessage 格式化日志消息
func formatMessage(level LogLevel, format string, args ...interface{}) string {
	// 获取调用者信息
	_, file, line, ok := runtime.Caller(2)
	if !ok {
		file = "unknown"
		line = 0
	}

	// 提取文件名
	parts := strings.Split(file, "/")
	filename := parts[len(parts)-1]

	// 格式化时间
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")

	// 格式化消息
	message := fmt.Sprintf(format, args...)

	// 组合最终格式
	levelStr := getLevelString(level)
	return fmt.Sprintf("[%s] %s %s:%d - %s", timestamp, levelStr, filename, line, message)
}

// getLevelString 获取日志级别字符串
func getLevelString(level LogLevel) string {
	switch level {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// shouldLog 检查是否应该记录日志
func shouldLog(level LogLevel) bool {
	return level >= currentLevel
}

// Debug 记录调试日志
func Debug(format string, args ...interface{}) {
	if shouldLog(DEBUG) {
		logger.Println(formatMessage(DEBUG, format, args...))
	}
}

// Info 记录信息日志
func Info(format string, args ...interface{}) {
	if shouldLog(INFO) {
		logger.Println(formatMessage(INFO, format, args...))
	}
}

// Warn 记录警告日志
func Warn(format string, args ...interface{}) {
	if shouldLog(WARN) {
		logger.Println(formatMessage(WARN, format, args...))
	}
}

// Error 记录错误日志
func Error(format string, args ...interface{}) {
	if shouldLog(ERROR) {
		logger.Println(formatMessage(ERROR, format, args...))
	}
}

// Fatal 记录致命错误日志并退出
func Fatal(format string, args ...interface{}) {
	if shouldLog(FATAL) {
		message := formatMessage(FATAL, format, args...)
		logger.Println(message)
		os.Exit(1)
	}
}

// ErrorWithStack 记录错误日志并包含堆栈信息
func ErrorWithStack(format string, args ...interface{}) {
	if shouldLog(ERROR) {
		message := formatMessage(ERROR, format, args...)
		
		// 获取堆栈信息
		buf := make([]byte, 4096)
		n := runtime.Stack(buf, false)
		stack := string(buf[:n])
		
		logger.Printf("%s\nStack trace:\n%s", message, stack)
	}
}