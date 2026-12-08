// main.go
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"slatch/user-service/internal/model"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})

	http.HandleFunc("/db", func(w http.ResponseWriter, r *http.Request) {
		addr := net.JoinHostPort(os.Getenv("DB_HOST"), os.Getenv("DB_PORT"))
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			http.Error(w, "db unreachable: "+err.Error(), http.StatusServiceUnavailable)
			return
		}
		conn.Close()
		fmt.Fprintln(w, "db reachable at", addr)
	})

	http.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, model.GetUsers())
	})

	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}