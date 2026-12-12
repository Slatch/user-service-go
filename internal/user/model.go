// internal/user/model.go
package user

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	ID        uint64
	UUID      uuid.UUID
	CreatedAt time.Time
}

type UserResponse struct {
	UUID      uuid.UUID `json:"uuid"`
	CreatedAt time.Time `json:"created_at"`
}
