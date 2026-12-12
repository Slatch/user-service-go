// internal/user/repository.go
package user

import (
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetUsers(ctx context.Context) ([]User, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, uuid, created_at FROM users ORDER BY id`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.UUID, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *Repository) GetUser(ctx context.Context, uid uuid.UUID) (User, error) {
	var u User

	err := r.db.QueryRowContext(ctx, `SELECT id, uuid, created_at FROM users WHERE uuid = ?`, uid[:]).Scan(&u.ID, &u.UUID, &u.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}
	return u, nil
}

func (r *Repository) CreateUser(ctx context.Context) (User, error) {
	u := User{
		UUID:      uuid.New(),
		CreatedAt: time.Now().UTC().Truncate(time.Second),
	}

	// uuid.UUID.Value() returns a 36-char string, so we pass raw bytes for BINARY(16)
	res, err := r.db.ExecContext(ctx, `INSERT INTO users (uuid, created_at) VALUES (?, ?)`, u.UUID[:], u.CreatedAt)

	if err != nil {
		return User{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return User{}, err
	}

	u.ID = uint64(id)

	return u, nil
}
