package main

import (
	"github.com/davidaaronburns/voidcore/build"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/rs/zerolog"
)

func main() {
	log := logger.NewLogger(zerolog.DebugLevel)
	build := build.NewBuildInfo()

	log.Info().Msg("Void Core World Server")
	log.Info().Msgf("Version: %v", build.String())
}
