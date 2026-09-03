//go:generate mockgen -source=./user_db.go -destination=./mock_repository/user_db.go -package=mock_repository
package repository

import (
	"context"
	"go-unit-test-101/exercise05/model"
)

type IUserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	CreateUser(ctx context.Context, user model.User) error
}
