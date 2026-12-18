package service_test

import (
	"context"
	"errors"
	"go-unit-test-101/exercise06/config"
	"go-unit-test-101/exercise06/model"
	"go-unit-test-101/exercise06/service"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserServiceTestSuite struct {
	suite.Suite
	ctx    context.Context
	config config.Config
}

func (s *UserServiceTestSuite) SetupSuite() {
	s.ctx = context.Background()
	s.config = config.Config{
		UserRegistationDaily: config.UserRegistationDaily{
			AvailableFrom: "09:00:00",
			AvailableTo:   "10:00:00",
		},
		UserAge: config.UserAge{
			MinimumAge: 18,
			MaximumAge: 50,
		},
	}
}

func TestUserServiceTestSuite(t *testing.T) {
	suite.Run(t, new(UserServiceTestSuite))
}

func (s *UserServiceTestSuite) TestIsValidEmail() {
	s.T().Run("valid email", func(t *testing.T) {
		// Arrange
		email := "test@mail.com"
		expected := true

		// Act
		actual := service.IsValidEmail(email)

		// Assert
		assert.Equal(t, expected, actual)
	})

	s.T().Run("invalid email", func(t *testing.T) {
		// Arrange
		email := "test@"
		expected := false

		// Act
		actual := service.IsValidEmail(email)

		// Assert
		assert.Equal(t, expected, actual)
	})
}

func (s *UserServiceTestSuite) TestValidateAge() {
	type input struct {
		age int
	}

	type expected struct {
		err error
	}

	type testCase struct {
		name     string
		input    input
		expected expected
	}

	testCases := []testCase{
		{
			name: "อยู่ในช่วงอายุ",
			input: input{
				age: 20,
			},
			expected: expected{
				err: nil,
			},
		},
		{
			name: "อายุต่ำกว่าขั้นต่ำ",
			input: input{
				age: 17,
			},
			expected: expected{
				err: errors.New("age below minimum"),
			},
		},
		{
			name: "อายุเท่ากับขั้นต่ำ",
			input: input{
				age: 18,
			},
			expected: expected{
				err: nil,
			},
		},
		{
			name: "อายุเท่ากับขั้นสูงสุด",
			input: input{
				age: 50,
			},
			expected: expected{
				err: nil,
			},
		},
		{
			name: "อายุสูงกว่าขั้นสูงสุด",
			input: input{
				age: 51,
			},
			expected: expected{
				err: errors.New("age exceeds maximum"),
			},
		},
	}

	for _, tc := range testCases {
		s.T().Run(tc.name, func(t *testing.T) {
			// Act
			err := service.ValidateAge(s.config.UserAge.MinimumAge, s.config.UserAge.MaximumAge, tc.input.age)

			// Assert
			if tc.expected.err == nil {
				s.NoError(err)
				return
			}

			s.EqualError(err, tc.expected.err.Error())
		})
	}
}

type DummyUserRepository struct{}

func (DummyUserRepository) GetUserByEmail(
	ctx context.Context,
	email string,
) (*model.User, error) {
	return &model.User{}, nil
}

func (DummyUserRepository) CreateUser(
	ctx context.Context,
	user model.User,
) error {
	return nil
}

func (s *UserServiceTestSuite) TestAvailableRegistrationAiPassport() {
	type input struct {
		now time.Time
	}

	type expected struct {
		available bool
		err       error
	}

	type testCase struct {
		name     string
		input    input
		expected expected
	}

	testCases := []testCase{
		{
			name: "available register user",
			input: input{
				now: time.Date(2026, 9, 1, 9, 30, 0, 0, time.Local),
			},
			expected: expected{
				available: true,
				err:       nil,
			},
		},
		{
			name: "unavailable register user",
			input: input{
				now: time.Date(2026, 9, 1, 8, 59, 59, 59, time.Local),
			},
			expected: expected{
				available: false,
			},
		},
	}

	for _, tc := range testCases {
		s.T().Run(tc.name, func(t *testing.T) {
			userRepo := DummyUserRepository{}
			svc := service.NewUserService(s.config, userRepo)
			s.T().Log("s.config", s.config)
			available, err := svc.AvailableRegistrationAiPassport(context.Background(), tc.input.now)
			s.Assert().Equal(tc.expected.available, available)
			s.Assert().Equal(tc.expected.err, err)
		})
	}
}

func (s *UserServiceTestSuite) TestAvailableRegistrationAiPassport_ParseAvailableFromError() {
	s.T().Run("parse available from error", func(t *testing.T) {
		// Arrange
		cfg := s.config
		cfg.UserRegistationDaily.AvailableFrom = "09.00.00"

		userRepo := DummyUserRepository{}
		svc := service.NewUserService(cfg, userRepo)

		// Act
		available, err := svc.AvailableRegistrationAiPassport(context.Background(), time.Now())

		// Assert
		s.False(available)
		s.ErrorContains(err, "cannot parse")
	})
}

func (s *UserServiceTestSuite) TestAvailableRegistrationAiPassport_ParseAvailableToError() {
	s.T().Run("parse available to error", func(t *testing.T) {
		// Arrange
		cfg := s.config
		cfg.UserRegistationDaily.AvailableTo = "09.00.00"

		userRepo := DummyUserRepository{}
		svc := service.NewUserService(cfg, userRepo)

		// Act
		available, err := svc.AvailableRegistrationAiPassport(context.Background(), time.Now())

		// Assert
		s.False(available)
		s.ErrorContains(err, "cannot parse")
	})
}

type StubUserRepository struct{}

func (StubUserRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	return &model.User{}, nil
}

func (StubUserRepository) CreateUser(ctx context.Context, user model.User) error {
	return nil
}

func (s *UserServiceTestSuite) TestRegisterUser_Success() {
	type input struct {
		email string
		age   int
	}

	type expected struct {
		err error
	}

	type testCase struct {
		name     string
		input    input
		expected expected
	}

	testCases := []testCase{
		{
			name: "create user success",
			input: input{
				email: "test@mail.com",
				age:   20,
			},
			expected: expected{
				err: nil,
			},
		},
	}

	for _, tc := range testCases {
		s.T().Run(tc.name, func(t *testing.T) {
			// Arrange
			userRepo := StubUserRepository{}
			svc := service.NewUserService(s.config, userRepo)

			// Act
			err := svc.RegisterUser(s.ctx, tc.input.email, tc.input.age)

			// Assert
			s.Assert().ErrorIs(err, tc.expected.err)
		})
	}
}

type StubDuplicateEmailRepository struct{}

func (StubDuplicateEmailRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	return &model.User{Email: email, Age: 20}, nil
}

func (StubDuplicateEmailRepository) CreateUser(ctx context.Context, user model.User) error {
	return nil
}

func (s *UserServiceTestSuite) TestRegisterUser_DuplicateEmail() {
	s.T().Run("duplicate email", func(t *testing.T) {
		// Arrange
		userRepo := StubDuplicateEmailRepository{}
		svc := service.NewUserService(s.config, userRepo)

		// Act
		err := svc.RegisterUser(s.ctx, "test@mail.com", 20)

		// Assert
		assert.EqualError(t, err, "email already exist")
	})
}

// Configurable stub supplies return values. Replace it with a manual mock.
type RegistrationStub struct {
	Found     *model.User
	LookupErr error
	CreateErr error
}

func (s *RegistrationStub) GetUserByEmail(context.Context, string) (*model.User, error) {
	return s.Found, s.LookupErr
}
func (s *RegistrationStub) CreateUser(context.Context, model.User) error {
	return s.CreateErr
}
func TestRegisterUser_HandwrittenMock(t *testing.T) {
	t.Skip("TODO: replace stub with a manual testify/mock and verify interactions; see README")
}

type registrationCase struct {
	name        string
	email       string
	age         int
	found       *model.User
	lookupErr   error
	createErr   error
	wantErr     error
	wantMessage string
	lookupCalls int
	createCalls int
}

func TestRegisterUser_Contract(t *testing.T) {
	lookupErr := errors.New("lookup failed")
	createErr := errors.New("create failed")
	cases := []registrationCase{
		{name: "invalid email", email: "invalid", age: 20, wantErr: service.ErrInvalidEmail},
		{name: "age too low", email: "test@mail.com", age: 17, wantErr: service.ErrAgeTooLow},
		{name: "age too high", email: "test@mail.com", age: 51, wantErr: service.ErrAgeTooHigh},
		{name: "lookup error", email: "test@mail.com", age: 20, lookupErr: lookupErr, wantErr: lookupErr, lookupCalls: 1},
		{name: "duplicate email", email: "test@mail.com", age: 20, found: &model.User{Email: "test@mail.com"}, wantMessage: "email already exist", lookupCalls: 1},
		{name: "success", email: "test@mail.com", age: 20, lookupCalls: 1, createCalls: 1},
		{name: "minimum age", email: "test@mail.com", age: 18, lookupCalls: 1, createCalls: 1},
		{name: "maximum age", email: "test@mail.com", age: 50, lookupCalls: 1, createCalls: 1},
		{name: "create error", email: "test@mail.com", age: 20, createErr: createErr, wantErr: createErr, lookupCalls: 1, createCalls: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// A successful lookup always returns a non-nil user; empty Email means not found.
			if tc.found == nil && tc.lookupErr == nil {
				tc.found = &model.User{}
			}
			ctx := context.Background()
			repo := &RegistrationStub{Found: tc.found, LookupErr: tc.lookupErr, CreateErr: tc.createErr}
			cfg := config.Config{UserAge: config.UserAge{MinimumAge: 18, MaximumAge: 50}}
			svc := service.NewUserService(cfg, repo)
			err := svc.RegisterUser(ctx, tc.email, tc.age)
			if tc.wantMessage != "" {
				assert.EqualError(t, err, tc.wantMessage)
			} else if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
