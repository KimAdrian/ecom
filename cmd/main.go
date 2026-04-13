package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/KimAdrian/ecom/internal/env"
	"github.com/jackc/pgx/v5"
)

func main() {
	
	ctx := context.Background()

	cfg := config{
		addr: ":8080",
		db:   dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost port=5433 user=postgres password=postgres dbname=ecom sslmode=disable"),
		},
	}

	//logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Database
	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		log.Fatalf("Database connection failed %s", err)
	}
	defer conn.Close(ctx)

	logger.Info("Database connection successful", "dsn", cfg.db.dsn)

	api := application{
		config: cfg,
		db: conn,
	}

	err = api.run(api.mount())
	if err != nil {
		slog.Error("Server has failed to start", "error", err)
		os.Exit(1)
	}
}
