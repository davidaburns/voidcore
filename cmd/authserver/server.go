package main

import (
	"context"
	"fmt"
	"net/url"

	"github.com/davidaaronburns/voidcore/internal/database"
	"github.com/davidaaronburns/voidcore/internal/logger"
	"github.com/davidaaronburns/voidcore/internal/server"
)

type AuthServer struct {
	config *Config
	db     *database.DatabaseClient
	ctx    context.Context
	log    *logger.Logger
}

func NewAuthServer(config *Config, ctx context.Context, log *logger.Logger) *AuthServer {
	return &AuthServer{
		config: config,
		ctx:    ctx,
		log:    log,
	}
}

func (as *AuthServer) Initialize() error {
	if err := as.initializeDatabase(); err != nil {
		return fmt.Errorf("failed to initialize database: %v", err)
	}

	return nil
}

func (as *AuthServer) initializeDatabase() error {
	as.log.Infof("Initializing database connection")
	dbUrl, err := url.Parse(as.config.Database.Server)
	if err != nil {
		return fmt.Errorf("failed to parse database url: %v", err)
	}

	as.log.Infof("Checking if database exists")
	exists, err := database.DatabaseExists(as.ctx, dbUrl.String(), as.log)
	if err != nil {
		return fmt.Errorf("failed to check if database exists: %v", err)
	}
	if !exists {
		as.log.Infof("Database does not exist, creating now")
		if err = database.CreateDatabase(as.ctx, dbUrl.String(), as.log); err != nil {
			return fmt.Errorf("failed to create database: %v", err)
		}
	}

	as.log.Infof("Connecting to database")
	as.db, err = database.OpenDatabaseClient(dbUrl.String(), as.ctx, as.log)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %v", err)
	}

	as.log.Infof("Performing any needed database migrations")
	if err = as.db.PerformMigrations(migrations); err != nil {
		return fmt.Errorf("failed to perform database migrations: %v", err)
	}

	as.log.Infof("Preparing queries")
	if err = as.db.PrepareStatementMany(queryPaths, queries); err != nil {
		return fmt.Errorf("failed to prepare queries: %v", err)
	}

	return nil
}

func (as *AuthServer) HandlePacket(bytes []byte, ctx *server.ServerContext) error {
	// Just for testing purposes currently for testing how our packet handling infrastructure for
	// custom server packet handlers
	as.log.Infof("Handling packet of bytes from session %v: %v", ctx.Client.Id, bytes)
	ctx.Client.Write(bytes)
	return nil
}
