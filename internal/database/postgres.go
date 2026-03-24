package database

import (
        "context"
        "fmt"
        "os"

        "github.com/golang-migrate/migrate/v4"
        _ "github.com/golang-migrate/migrate/v4/database/postgres"
        _ "github.com/golang-migrate/migrate/v4/source/file"
        "github.com/jackc/pgx/v5/pgxpool"
        "github.com/rs/zerolog/log"
)

var Pool *pgxpool.Pool

func InitDB() {
        dbUser := os.Getenv("DB_USER")
        dbPass := os.Getenv("DB_PASSWORD")
        dbName := os.Getenv("DB_NAME")
        dbHost := os.Getenv("DB_HOST")
        if dbHost == "" {
                dbHost = "localhost"
        }
        dbPort := os.Getenv("DB_PORT")
        if dbPort == "" {
                dbPort = "5432"
        }

        dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
                dbUser, dbPass, dbHost, dbPort, dbName)

        var err error
        Pool, err = pgxpool.New(context.Background(), dsn)
        if err != nil {
                log.Fatal().Err(err).Msg("failed to create connection pool")
        }
        log.Info().Msg("database connection established")

        // Run migrations
        runMigrations(dsn)
}

func runMigrations(dsn string) {
        m, err := migrate.New("file://migrations", dsn)
        if err != nil {
                log.Fatal().Err(err).Msg("failed to create migration instance")
        }

        if err := m.Up(); err != nil && err != migrate.ErrNoChange {
                log.Fatal().Err(err).Msg("failed to run migrations")
        }

        log.Info().Msg("database migrations applied successfully")
}
