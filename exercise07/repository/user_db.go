//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -source=user_db.go -destination=mock_repository/user_db.go -package=mock_repository
package repository

import (
	"context"
	"go-unit-test-101/exercise07/model"
)

// GetUserByEmail returns a non-nil empty user when no user exists and err is nil.
// A matching Email means the email is already registered.
type IUserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	CreateUser(ctx context.Context, user model.User) error
}
