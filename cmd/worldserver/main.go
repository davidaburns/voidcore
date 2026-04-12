package main

import (
	"github.com/davidaaronburns/voidcore/build"
	"github.com/davidaaronburns/voidcore/internal/logger"
)

func main() {
	log, err := logger.NewLogger("DEBUG")
	if err != nil {
		panic("Failed to initialize logger")
	}

	build := build.NewBuildInfo()

	log.Info("Void Core World Server")
	log.Infof("Version: %v", build.String())
}
