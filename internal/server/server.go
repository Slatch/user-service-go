// internal/server/server.go
package server

import (
	"log"
	"net/http"
)

func Run(addr string, handler http.Handler) {
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
