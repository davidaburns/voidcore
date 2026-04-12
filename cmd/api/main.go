package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os/signal"
	"syscall"
	"time"

	"github.com/davidaaronburns/voidcore/build"
	"github.com/davidaaronburns/voidcore/cmd/api/middleware"
	"github.com/davidaaronburns/voidcore/cmd/api/routes"
	"github.com/davidaaronburns/voidcore/internal/database"
	apidb "github.com/davidaaronburns/voidcore/internal/database/api"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/gin-gonic/gin"
	sloggin "github.com/samber/slog-gin"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	conf, err := LoadConfig("./api.conf.toml")
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}

	log, err := logger.NewLogger(conf.Logging.Level)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}

	build := build.NewBuildInfo()

	log.Info("Voidcore Rest API")
	log.Infof("Version: %v", build.String())

	log.Info("Loading configuration")


	db, err := setupDatabase(conf, log, ctx)
	router := setupRouter(log, db)

	addr := fmt.Sprintf("%s:%d", conf.Host.Host, conf.Host.Port)
	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: time.Second * 5,
	}

	go func() {
		log.Infof("Listening on %v, press Ctrl+C to stop server", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s", err)
		}
	}()

	<-ctx.Done()
	stop()

	log.Info("Shutting down gracefully, press Ctrl+C again to force shutdown")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Errorf("Server forced to shutdown: %v", err)
	}

	log.Info("Server stopping")
}

func setupDatabase(config *Config, log *logger.Logger, ctx context.Context) (*database.DatabaseClient, error) {
	log.Info("Initializing database connection")
	dbUrl, err := url.Parse(config.Database.Server)
	if err != nil {
		return nil, err
	}

	log.Info("Attempting to connect to database")
	db, err := database.OpenDatabaseClient(dbUrl.String(), ctx, log)
	if err != nil {
		return nil, err
	}

	log.Info("Preparing query statements")
	db.PrepareStatementMany(apidb.QueryPaths, apidb.Queries)
	return db, nil
}

func setupRouter(log *logger.Logger, db *database.DatabaseClient) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	router := gin.New()

	log.Info("Setting up router middleware")
	router.Use(sloggin.New(log.Logger()))
	router.Use(middleware.RecoveryMiddleware(log))
	router.Use(middleware.CorsMiddleware())

	log.Info("Setting up controller routes")
	routes.SetupRoutes(router, log, db)

	return router
}
