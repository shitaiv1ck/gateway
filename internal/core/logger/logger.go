package logger

import (
	"context"
	"os"

	"github.com/shitaiv1ck/gateway/internal/core/utils"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
}

func NewLogger(config Config) (*Logger, error) {
	zapLvl := zap.NewAtomicLevel()
	if err := zapLvl.UnmarshalText([]byte(config.Level)); err != nil {
		return nil, err
	}

	zapConfig := zap.NewDevelopmentEncoderConfig()
	zapConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	zapEncoder := zapcore.NewConsoleEncoder(zapConfig)

	core := zapcore.NewCore(zapEncoder, os.Stdout, zapLvl)

	zapLogger := zap.New(core, zap.AddCaller())

	return &Logger{
		Logger: zapLogger,
	}, nil
}

func CtxWithLogger(ctx context.Context, log *Logger) context.Context {
	return context.WithValue(ctx, utils.LogKey, log)
}

func FromCtx(ctx context.Context) *Logger {
	return ctx.Value(utils.LogKey).(*Logger)
}

func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{
		Logger: l.Logger.With(fields...),
	}
}
