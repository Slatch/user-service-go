package model

import (
	"time"
	"github.com/google/uuid"
)

type User struct {
	ID			uint64		`json:"id"`
	UUID		uuid.UUID	`json:"uuid"`
	CreatedAt	time.Time	`json:"created_at"`
}
