// cmd/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"slatch/user-service/internal/config"
	"slatch/user-service/internal/db"
	"slatch/user-service/internal/health"
	"slatch/user-service/internal/server"
	"slatch/user-service/internal/user"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	conn, err := db.Connect(cfg.Db)

	if err != nil {
		return err
	}

	defer conn.Close()

	mux := http.NewServeMux()
	user.NewHandler(user.NewService(user.NewRepository(conn))).RegisterRoutes(mux)
	health.RegisterRoutes(mux)

	return server.Run(ctx, cfg.HTTPAddr, mux)
}
