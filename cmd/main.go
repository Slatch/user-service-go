// main.go
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"
//	"github.com/gin-gonic/gin"
//	"models"
)

func main() {
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	http.HandleFunc("/db", func(w http.ResponseWriter, r *http.Request) {
		addr := net.JoinHostPort(os.Getenv("DB_HOST"), os.Getenv("DB_PORT"))
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			http.Error(w, "db unreachable: "+err.Error(), http.StatusServiceUnavailable)
			return
		}
		conn.Close()
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "db reachable at", addr)
	})



//	router := gin.Default()
//    router.GET("/users", models.GetUsers)
//    router.Run("localhost:8080")

	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}