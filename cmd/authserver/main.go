package main

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/davidaaronburns/voidcore/build"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/davidaaronburns/voidcore/internal/server"
)

func main() {
	log := logger.NewLogger(slog.LevelDebug)
	build := build.NewBuildInfo()

	log.Info("Voidcore Auth Server")
	log.Infof("Version: %v", build.String())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	server := server.NewServer(ctx, log)
	defer server.Shutdown()

	auth := NewAuthServer(log)
	go func() {
		if err := server.Start(":3724", ctx, auth.HandlePacket); err != nil {
			log.Errorf("Failed to start server: %v", err)
		}
	}()

	<-ctx.Done()
}
