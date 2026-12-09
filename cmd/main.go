// cmd/main.go
package main

import (
	"log"
	"net/http"

	"slatch/user-service/internal/config"
	"slatch/user-service/internal/db"
	"slatch/user-service/internal/health"
	"slatch/user-service/internal/server"
	"slatch/user-service/internal/user"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	conn, err := db.Connect(cfg.Db)

	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	mux := http.NewServeMux()
	user.NewHandler(user.NewService(user.NewRepository(conn))).RegisterRoutes(mux)
	health.RegisterRoutes(mux)

	server.Run(cfg.HTTPAddr, mux)
}
