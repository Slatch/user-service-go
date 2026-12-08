package models

import (
	"time"
	"github.com/gin-gonic/gin"
	"net/http"
)

type User struct {
	ID       uint8    `json:"id"`
	Uuid     string    `json:"uuid"`
	CreatedAt time.Time `json:"created_at"`
}


var users = []User{
    {ID: 1, Uuid: "d1f76e71-9800-432c-8529-1bb3ae2a019e", CreatedAt: time.Now()},
    {ID: 2, Uuid: "ef8ce6c3-cf0d-4b59-a5c0-848fa0987219", CreatedAt: time.Now()},
    {ID: 3, Uuid: "7d534484-c979-4dcd-945e-f072ca0af429", CreatedAt: time.Now()},
}

// getUsers responds with the list of all users as JSON.
func getUsers(c *gin.Context) {
    c.IndentedJSON(http.StatusOK, users)
}