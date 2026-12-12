// internal/user/service.go
package user

import (
	"context"
	"github.com/google/uuid"
)

type Service struct {
	repo repository
}

type repository interface {
	GetUsers(ctx context.Context) ([]User, error)
	GetUser(ctx context.Context, uid uuid.UUID) (User, error)
	CreateUser(ctx context.Context) (User, error)
}

func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.GetUsers(ctx)
}

func (s *Service) Create(ctx context.Context) (User, error) {
	return s.repo.CreateUser(ctx)
}

func (s *Service) Get(ctx context.Context, uid uuid.UUID) (User, error) {
	return s.repo.GetUser(ctx, uid)
}
