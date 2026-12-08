package usecase

import (
	"context"
	"slatch/user-service/internal/model"
)

func CreateUser(ctx context.Context, userRepository *model.UserRepository) (*model.User, error) {
	user, err := userRepository.CreateUser(ctx)
	if err != nil {
		return nil, err
	}
	return &user, nil
}