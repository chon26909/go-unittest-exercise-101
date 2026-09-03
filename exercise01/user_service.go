// Package exercise01 จำลอง business logic ของ UserService
// เพื่อใช้ฝึกเขียน unit test (ดัดแปลงจาก app/service/user_service.go)
package exercise01

import (
	"context"
	"errors"
	"net/mail"
)

var (
	ErrInvalidEmail = errors.New("email not valid")
	ErrAgeTooLow    = errors.New("age below minimum")
	ErrAgeTooHigh   = errors.New("age exceeds maximum")
)

type Config struct {
	User UserConfig
}

type UserConfig struct {
	MinimumAge int
	MaximumAge int
}

type User struct {
	Email string
	Age   int
}

// IUserRepository คือ interface ที่ Service ใช้ติดต่อกับฐานข้อมูล
type IUserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	CreateUser(ctx context.Context, user User) error
}

type userService struct {
	config   Config
	userRepo IUserRepository
}

type IUserService interface {
	CreateUser(ctx context.Context, email string, age int) error
	Available(ctx context.Context) bool
}

func NewUserService(cfg Config, userRepo IUserRepository) IUserService {
	return &userService{
		config:   cfg,
		userRepo: userRepo,
	}
}

func (s *userService) Available(ctx context.Context) bool {
	return true
}

func (s *userService) CreateUser(ctx context.Context, email string, age int) error {
	if !isValidEmail(email) {
		return ErrInvalidEmail
	}

	if err := validateAge(s.config.User.MinimumAge, s.config.User.MaximumAge, age); err != nil {
		return err
	}

	// Query หา user ที่มี email นี้อยู่แล้ว
	userExist, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return err
	}

	// email ซ้ำ
	if userExist != nil {
		return errors.New("email already exist")
	}

	user := User{Email: email, Age: age}
	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		return err
	}

	return nil
}

func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return addr.Address == email
}

func validateAge(minimumAge int, maximumAge int, age int) error {
	if age < minimumAge {
		return ErrAgeTooLow
	}

	if age > maximumAge {
		return ErrAgeTooHigh
	}
	return nil
}
