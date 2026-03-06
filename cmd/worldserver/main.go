package main

import (
	"log/slog"

	"github.com/davidaaronburns/voidcore/build"
	"github.com/davidaaronburns/voidcore/internal/logger"
)

func main() {
	log := logger.NewLogger(slog.LevelDebug)
	build := build.NewBuildInfo()

	log.Info("Void Core World Server")
	log.Infof("Version: %v", build.String())
}
