package logger

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/lmittmann/tint"
)

type Logger struct {
	log *slog.Logger
}

func NewLogger(s string) (*Logger, error) {
	lvl, err := parseLogLevel(s)
	if err != nil {
		return nil, err
	}

	w := os.Stderr
	return &Logger{
		log: slog.New(tint.NewHandler(w, &tint.Options{
			Level: lvl,
		})),
	}, nil
}

func (l *Logger) SetAsGlobalDefault() {
	slog.SetDefault(l.log)
}

func (l *Logger) Logger() *slog.Logger {
	return l.log
}

func (l *Logger) Debug(msg string) {
	l.log.Debug(msg)
}

func (l *Logger) Debugf(msg string, args ...any) {
	l.log.Debug(fmt.Sprintf(msg, args...))
}

func (l *Logger) Info(msg string) {
	l.log.Info(msg)
}

func (l *Logger) Infof(msg string, args ...any) {
	l.log.Info(fmt.Sprintf(msg, args...))
}

func (l *Logger) Warn(msg string) {
	l.log.Warn(msg)
}

func (l *Logger) Warnf(msg string, args ...any) {
	l.log.Warn(fmt.Sprintf(msg, args...))
}

func (l *Logger) Error(msg string) {
	l.log.Error(msg)
}

func (l *Logger) Errorf(msg string, args ...any) {
	l.log.Error(fmt.Sprintf(msg, args...))
}

func (l *Logger) Fatal(msg string) {
	l.log.Error(msg)
	os.Exit(1)
}

func (l *Logger) Fatalf(msg string, args ...any) {
	l.log.Error(fmt.Sprintf(msg, args...))
	os.Exit(1)
}

func parseLogLevel(s string) (slog.Level, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(s)); err != nil {
		return -1, err
	}

	return level, nil
}
