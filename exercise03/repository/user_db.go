package repository

import (
	"context"
	"go-unit-test-101/exercise03/model"
)

// IUserRepository คือ interface ที่ Service ใช้ติดต่อกับฐานข้อมูล
type IUserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	CreateUser(ctx context.Context, user model.User) error
}
