package common

import (
	"fmt"
	"log/slog"

	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	LogFile = "/var/log/orion_runtime.log"
	// LogLevel DEBUG INFO WARN ERROR
	LogLevel = slog.LevelInfo.String()
	// NvidiaCTKPath = "/usr/bin/nvidia-ctk"
	NvidiaCTKPath = "/usr/bin/orion-container-runtime-hook"
	OrionHookPath = "/usr/bin/orion-container-runtime-hook"
)

func SetLogger() error {
	r := &lumberjack.Logger{
		Filename:   LogFile,
		MaxSize:    100, // megabytes
		MaxBackups: 3,
		MaxAge:     30,   // days
		Compress:   true, // disabled by default
	}

	var lvl slog.LevelVar
	if err := lvl.UnmarshalText([]byte(LogLevel)); err != nil {
		return fmt.Errorf("failed to set slog level: %w", err)
	}
	logger := slog.New(slog.NewTextHandler(r, &slog.HandlerOptions{
		Level: &lvl,
	}))
	slog.SetDefault(logger)
	return nil
}
