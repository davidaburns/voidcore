package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/davidaaronburns/voidcore/build"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/gin-gonic/gin"
	sloggin "github.com/samber/slog-gin"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log := logger.NewLogger(slog.LevelDebug)
	log.SetAsGlobalDefault()

	build := build.NewBuildInfo()

	log.Info("Voidcore Rest API")
	log.Infof("Version: %v", build.String())

	conf, err := LoadConfig("./api.conf.toml")
	if err != nil {
		log.Fatalf("Failed to load config file: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)

	router := gin.New()
	router.Use(sloggin.New(log.Logger()))

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	server := &http.Server {
		Addr: fmt.Sprintf("%s:%d", conf.Host.Host, conf.Host.Port),
		Handler: router,
		ReadHeaderTimeout: time.Second * 5,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s", err)
		}
	}()

	<-ctx.Done()
	stop()

	log.Info("Shutting down gracefully, press Ctrl+C again to force shutdown")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second * 5)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Errorf("Server forced to shutdown: %v", err)
	}

	log.Info("Server stopping")
}
