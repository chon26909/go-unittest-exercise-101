package service

import (
	"context"
	"errors"
	"go-unit-test-101/exercise02/config"
	"go-unit-test-101/exercise02/model"
	"go-unit-test-101/exercise02/repository"
	"net/mail"
	"time"
)

var (
	ErrInvalidEmail = errors.New("email not valid")
	ErrAgeTooLow    = errors.New("age below minimum")
	ErrAgeTooHigh   = errors.New("age exceeds maximum")
)

type userService struct {
	config          config.Config
	userRepo        repository.IUserRepository
	featureFlagRepo repository.IFeatureFlagRepository
}

type IUserService interface {
	AvailableRegistrationAiPassport(ctx context.Context) bool
	RegisterNewUser(ctx context.Context, email string, age int) error
}

func NewUserService(
	cfg config.Config,
	userRepo repository.IUserRepository,
	featureFlagRepo repository.IFeatureFlagRepository,
) IUserService {
	return &userService{
		config:          cfg,
		userRepo:        userRepo,
		featureFlagRepo: featureFlagRepo,
	}
}

func (s *userService) AvailableRegistrationAiPassport(ctx context.Context) bool {
	now := time.Now()

	from, err := time.Parse("15:04", s.config.UserRegistationDaily.AvailableFrom)
	if err != nil {
		return false
	}

	to, err := time.Parse("15:04", s.config.UserRegistationDaily.AvailableTo)
	if err != nil {
		return false
	}

	start := time.Date(
		now.Year(), now.Month(), now.Day(),
		from.Hour(), from.Minute(), 0, 0,
		now.Location(),
	)

	end := time.Date(
		now.Year(), now.Month(), now.Day(),
		to.Hour(), to.Minute(), 0, 0,
		now.Location(),
	)

	return now.Equal(start) || (now.After(start) && now.Before(end))
}

func (s *userService) RegisterNewUser(ctx context.Context, email string, age int) error {
	if !isValidEmail(email) {
		return ErrInvalidEmail
	}

	if err := validateAge(s.config.UserAge.MinimumAge, s.config.UserAge.MaximumAge, age); err != nil {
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

	user := model.User{Email: email, Age: age}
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
