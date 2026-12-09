// internal/user/model.go
package user

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	ID        uint64    `json:"id"`
	UUID      uuid.UUID `json:"uuid"`
	CreatedAt time.Time `json:"created_at"`
}
