package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/davidaaronburns/voidcore/build"
	"github.com/davidaaronburns/voidcore/cmd/authserver/config"
	authserver "github.com/davidaaronburns/voidcore/cmd/authserver/server"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/davidaaronburns/voidcore/internal/server"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	conf, err := config.LoadConfig("./authserver.conf.toml")
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	println("Setting logging level: ", conf.Logging.Level)
	log, err := logger.NewLogger(conf.Logging.Level)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}

	build := build.NewBuildInfo()

	log.Info("Voidcore Auth Server")
	log.Infof("Version: %v", build.String())

	server := server.NewServer(ctx, log)
	defer server.Shutdown()

	auth := authserver.NewAuthServer(conf, ctx, log)
	if err = auth.Initialize(); err != nil {
		log.Fatalf("Failed to initialize server: %v", err)
	}

	go func() {
		host := fmt.Sprintf("%s:%d", conf.Host.Host, conf.Host.Port)
		if err := server.Start(host, ctx, auth.HandlePacket); err != nil {
			log.Errorf("Failed to start server: %v", err)
		}
	}()

	<-ctx.Done()
	if err := auth.Shutdown(); err != nil {
		log.Errorf("Failed to shutdown server gracefully: %v", err)
	}
}
