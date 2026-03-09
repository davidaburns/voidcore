package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	"github.com/davidaaronburns/voidcore/internal/logger"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type DatabaseClient struct {
	DB  *sqlx.DB
	log *logger.Logger
	ctx context.Context
}

func OpenDatabaseClient(
	dsn string,
	ctx context.Context,
	log *logger.Logger,
) (*DatabaseClient, error) {
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &DatabaseClient{
		DB:  db,
		log: log,
		ctx: ctx,
	}, nil
}

func (dc *DatabaseClient) QueryRaw(dest any, query string, args ...any) error {
	return dc.DB.SelectContext(dc.ctx, dest, query, args...)
}

func (dc *DatabaseClient) QueryRawSingle(dest any, query string, args ...any) error {
	return dc.DB.GetContext(dc.ctx, dest, query, args...)
}

func (dc *DatabaseClient) QueryScalar(query string, args ...any) (any, error) {
	var result any
	err := dc.DB.GetContext(dc.ctx, &result, query, args...)
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (dc *DatabaseClient) ExecuteRaw(query string, args ...any) (int64, error) {
	res, err := dc.DB.Exec(query, args...)
	if err != nil {
		return -1, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return -1, err
	}

	return affected, nil
}

func DatabaseExists(ctx context.Context, dsn string, log *logger.Logger) (bool, error) {
	url, err := url.Parse(dsn)
	if err != nil {
		return false, fmt.Errorf("failed to parse database url: %v", err)
	}

	dbName := url.Path
	if len(dbName) > 1 {
		dbName = dbName[1:]
	} else {
		dbName = ""
	}

	url.Path = "postgres"
	db, err := OpenDatabaseClient(url.String(), ctx, log)
	if err != nil {
		return false, err
	}

	res, err := db.QueryScalar("SELECT 1 AS exists FROM pg_database WHERE datname=$1", dbName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}

		return false, err
	}

	return (res.(int64) != 0), nil
}

func CreateDatabase(ctx context.Context, dsn string, log *logger.Logger) error {
	url, err := url.Parse(dsn)
	if err != nil {
		return fmt.Errorf("failed to parse database url: %v", err)
	}

	dbName := url.Path
	if len(dbName) > 1 {
		dbName = dbName[1:]
	} else {
		dbName = ""
	}

	url.Path = "postgres"
	db, err := OpenDatabaseClient(url.String(), ctx, log)
	if err != nil {
		return err
	}

	query := fmt.Sprintf("CREATE DATABASE %s;", dbName)
	_, err = db.ExecuteRaw(query)

	return err
}
