package database

import (
	"context"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"time"
)

func NewPostgresPool(dbURL string) (*pgxpool.Pool, error) {
	ctx := context.Background()
	connURL := dbURL

	var pool *pgxpool.Pool
	var err error

	maxAttempts := 10

	for i := 0; i < maxAttempts; i++ {
		ctx, cancel := context.WithTimeout(ctx, time.Second*5)

		pool, err = pgxpool.New(ctx, connURL)
		if err == nil {
			err = pool.Ping(ctx)
		}
		cancel()
		if err == nil {
			log.Printf("Successfully connected to %s", connURL)
			return pool, nil
		}
		if pool != nil {
			pool.Close()
		}
		log.Printf("DB not ready %s", connURL)
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("Failed to connect to DB: %s", err)
}

func RunMigrations(dbURL string) error {
	m, err := migrate.New(
		"file://migrations",
		dbURL,
	)
	if err != nil {
		return err
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	fmt.Println("Successfully applied all migrations")
	return nil
}
