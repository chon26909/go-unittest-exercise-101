package repository

import (
	"context"
	"go-unit-test-101/exercise05/model"
)

type IUserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	CreateUser(ctx context.Context, user model.User) error
}
