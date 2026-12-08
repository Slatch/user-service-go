// main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"encoding/json"

	"slatch/user-service/internal/model"
	"slatch/user-service/internal/db"
	"slatch/user-service/internal/api/v1/users/usecase"
)

func registerUserRoutes(mux *http.ServeMux, userRepository *model.UserRepository) {
	mux.HandleFunc("GET /api/v1/users", func(w http.ResponseWriter, r *http.Request) {
		users, err := userRepository.GetUsers(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	})

	mux.HandleFunc("POST /api/v1/users", func(w http.ResponseWriter, r *http.Request) {
		user, err := usecase.CreateUser(r.Context(), userRepository)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)
	})
}

func registerHealthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
}

func main() {

	conn, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	userRepository := model.NewUserRepository(conn)

	mux := http.NewServeMux()
	registerHealthRoutes(mux)
	registerUserRoutes(mux, userRepository)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}