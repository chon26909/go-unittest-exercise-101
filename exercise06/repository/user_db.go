package repository

import (
	"context"
	"go-unit-test-101/exercise06/model"
)

// GetUserByEmail returns a non-nil empty user when no user exists and err is nil.
// A matching Email means the email is already registered.
type IUserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	CreateUser(ctx context.Context, user model.User) error
}
