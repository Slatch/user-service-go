// internal/user/repository.go
package user

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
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

func (r *Repository) CreateUser(ctx context.Context) (User, error) {
	u := User{UUID: uuid.New()}
	res, err := r.db.ExecContext(ctx, `INSERT INTO users (uuid) VALUES (?)`, u.UUID[:])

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
