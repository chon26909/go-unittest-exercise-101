// Package mock_repository contains the manual mock solution from Exercise 06.
package mock_repository

import (
	"context"
	"go-unit-test-101/exercise07/model"
	"go-unit-test-101/exercise07/repository"

	testifymock "github.com/stretchr/testify/mock"
)

type userRepositoryMock struct {
	testifymock.Mock
}

func NewUserRepositoryMock() *userRepositoryMock {
	return &userRepositoryMock{}
}

var _ repository.IUserRepository = (*userRepositoryMock)(nil)

func (m *userRepositoryMock) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	var user *model.User
	if args.Get(0) != nil {
		user = args.Get(0).(*model.User)
	}
	return user, args.Error(1)
}

func (m *userRepositoryMock) CreateUser(ctx context.Context, user model.User) error {
	return m.Called(ctx, user).Error(0)
}
