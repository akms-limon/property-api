package database

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func Connect() error {

	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		return errors.New("DATABASE_URL is missing")
	}

	config, err := pgxpool.ParseConfig(databaseURL)

	if err != nil {
		return errors.New("invalid database configuration")
	}

	config.MaxConns = 10
	config.MinConns = 0
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 5 * time.Minute

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		return errors.New("database pool creation failed")
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return errors.New("database connection failed")
	}

	DB = pool

	return nil
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}
