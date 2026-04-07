package utils

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/natefinch/lumberjack.v2"
)

// LogLevel 定义日志级别
type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
)

var (
	defaultLogWriter io.Writer
	currentLogLevel  LogLevel = LevelInfo
	logFilePath      string   = "/var/log/wryxai/wryxai.log"
)

func init() {
	// 创建日志目录
	if err := os.MkdirAll(filepath.Dir(logFilePath), 0755); err != nil {
		panic("无法创建日志目录: " + err.Error())
	}

	defaultLogWriter = InitLogging(logFilePath)
}

// SetLogLevel 设置全局日志级别
func SetLogLevel(level LogLevel) {
	currentLogLevel = level
}

// SetLogFilePath 设置自定义日志路径
func SetLogFilePath(path string) {
	logFilePath = path
	defaultLogWriter = InitLogging(logFilePath)
}

// InitLogging 初始化日志写入器
func InitLogging(logPath string) io.Writer {
	logFile := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    20, // MB
		MaxBackups: 10,
		MaxAge:     30,   // 天数
		Compress:   true, // 压缩旧日志
	}
	return io.MultiWriter(os.Stdout, logFile)
}

// Info 输出信息日志
func Info(format string, args ...interface{}) {
	if currentLogLevel > LevelInfo {
		return
	}
	writeLog("[INFO]", format, args...)
}

// Warn 输出警告日志
func Warn(format string, args ...interface{}) {
	if currentLogLevel > LevelWarn {
		return
	}
	writeLog("[WARN]", format, args...)
}

// Error 输出错误日志
func Error(format string, args ...interface{}) {
	if currentLogLevel > LevelError {
		return
	}
	writeLog("[ERROR]", format, args...)
}

// Debug 输出调试日志
func Debug(format string, args ...interface{}) {
	if currentLogLevel != LevelDebug {
		return
	}
	writeLog("[DEBUG]", format, args...)
}

// 内部方法：格式化并写入日志
func writeLog(level, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	fullMsg := fmt.Sprintf("%s %s %s\n",
		time.Now().Format("2006-01-02 15:04:05"), level, msg)
	_, _ = defaultLogWriter.Write([]byte(fullMsg))
}

// setupLogger 初始化日志模块
func SetupLogger(loglevel string, logpath string) {
	SetLogFilePath(logpath)
	switch loglevel {
	case "debug":
		SetLogLevel(LevelDebug)
	case "info":
		SetLogLevel(LevelInfo)
	case "warn":
		SetLogLevel(LevelWarn)
	case "error":
		SetLogLevel(LevelError)
	default:
		Warn("未知的日志级别，默认使用 info")
		SetLogLevel(LevelInfo)
	}
}
