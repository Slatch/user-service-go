// internal/user/service.go
package user

import (
	"context"
)

type Service struct {
	repo repository
}

type repository interface {
	GetUsers(ctx context.Context) ([]User, error)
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
