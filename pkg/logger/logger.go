package logger

import (
	"io"
	"log/slog"
	"os"
)

// Init 初始化全局日志（JSON格式、DEBUG级别，同时输出到控制台和文件）
func Init() {
	logFile, err := os.OpenFile("logs/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		slog.Error("failed to open log file", "error", err)
		return
	}

	writer := io.MultiWriter(os.Stdout, logFile)
	handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	slog.SetDefault(slog.New(handler))
}