package core_logger

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"Wishlist/internal/core/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
	file *os.File
}

type contextKey struct{}

func NewLogger(config core_config.LoggerConfig) (*Logger, error) {
	level, err := zapcore.ParseLevel(config.Level)
	if err != nil {
		return nil, fmt.Errorf("parse logger level: %w", err)
	}

	encoderConfig := zap.NewDevelopmentEncoderConfig()
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RFC3339Nano)
	encoder := zapcore.NewConsoleEncoder(encoderConfig)
	core := zapcore.NewCore(encoder, zapcore.Lock(os.Stdout), level)

	var file *os.File
	if config.Folder != "" {
		if err := os.MkdirAll(config.Folder, 0o750); err != nil {
			return nil, fmt.Errorf("create logger folder: %w", err)
		}
		fileName := time.Now().UTC().Format("2006-01-02T15-04-05.000000") + ".log"
		file, err = os.OpenFile(filepath.Join(config.Folder, fileName), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
		if err != nil {
			return nil, fmt.Errorf("open log file: %w", err)
		}
		fileCore := zapcore.NewCore(encoder.Clone(), zapcore.Lock(file), level)
		core = zapcore.NewTee(core, fileCore)
	}
	return &Logger{Logger: zap.New(core, zap.AddCaller()), file: file}, nil
}

func (logger *Logger) Close() error {
	err := logger.Sync()
	if errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.ENOTTY) {
		err = nil
	}
	if logger.file != nil {
		err = errors.Join(err, logger.file.Close())
	}
	return err
}

func CtxWithLogger(ctx context.Context, logger *zap.Logger) context.Context {
	return context.WithValue(ctx, contextKey{}, logger)
}

func FromContext(ctx context.Context) *zap.Logger {
	if logger, ok := ctx.Value(contextKey{}).(*zap.Logger); ok {
		return logger
	}
	return zap.L()
}
