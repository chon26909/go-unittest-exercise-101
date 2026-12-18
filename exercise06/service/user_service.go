package service

import (
	"context"
	"errors"
	"go-unit-test-101/exercise06/config"
	"go-unit-test-101/exercise06/model"
	"go-unit-test-101/exercise06/repository"
	"net/mail"
	"time"
)

var (
	ErrInvalidEmail = errors.New("email not valid")
	ErrAgeTooLow    = errors.New("age below minimum")
	ErrAgeTooHigh   = errors.New("age exceeds maximum")
)

type userService struct {
	config   config.Config
	userRepo repository.IUserRepository
}

type IUserService interface {
	AvailableRegistrationAiPassport(ctx context.Context, now time.Time) (bool, error)
	RegisterUser(ctx context.Context, email string, age int) error
}

func NewUserService(
	cfg config.Config,
	userRepo repository.IUserRepository,

) IUserService {
	return &userService{
		config:   cfg,
		userRepo: userRepo,
	}
}

func (s *userService) AvailableRegistrationAiPassport(ctx context.Context, now time.Time) (bool, error) {
	from, err := time.Parse(time.TimeOnly, s.config.UserRegistationDaily.AvailableFrom)
	if err != nil {
		return false, err
	}

	to, err := time.Parse(time.TimeOnly, s.config.UserRegistationDaily.AvailableTo)
	if err != nil {
		return false, err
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

	if now.Equal(start) || (now.After(start) && now.Before(end)) {
		return true, nil
	}
	return false, nil
}

func (s *userService) RegisterUser(ctx context.Context, email string, age int) error {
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
	if userExist.Email == email {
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
