// Package mock_repository contains the manual mock exercise skeleton, without code generation.
package mock_repository

import (
	"context"
	"go-unit-test-101/exercise06/model"
	"go-unit-test-101/exercise06/repository"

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
	// TODO: call m.Called(ctx, email) and extract the user and error.
	// Check for nil before asserting the returned value to *model.User.
	panic("TODO: implement userRepositoryMock.GetUserByEmail")
}

func (m *userRepositoryMock) CreateUser(ctx context.Context, user model.User) error {
	// TODO: call m.Called(ctx, user) and extract the error.
	panic("TODO: implement userRepositoryMock.CreateUser")
}
