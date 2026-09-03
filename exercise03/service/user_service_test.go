package service_test

import (
	"errors"
	"go-unit-test-101/exercise03/config"
	"go-unit-test-101/exercise03/service"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type UserServiceTestSuite struct {
	suite.Suite
	config config.Config
}

func (s *UserServiceTestSuite) SetupSuite() {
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

// ----------------------------------------------------------------
// isValidEmail — เขียน test ให้ครบ 2 กรณี (และจับ edge case)
// ----------------------------------------------------------------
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

// ----------------------------------------------------------------
// validateAge — table-driven test
// ----------------------------------------------------------------
// signature: validateAge(minimumAge int, maximumAge int, age int) error
//
// กฎ:
//
//	age < minimumAge                    -> ErrAgeTooLow   (errors.New("age below minimum"))
//	age > maximumAge                    -> ErrAgeTooHigh  (errors.New("age exceeds maximum"))
//	minimumAge <= age <= maximumAge     -> nil
//
// อย่าลืม boundary: อายุเท่ากับขั้นต่ำ/สูงสุดพอดีต้องผ่าน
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

func (s *UserServiceTestSuite) TestAvailableRegistrationAiPassport() {
	type input struct {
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
			name:  "available register user",
			input: input{},
			expected: expected{
				available: true,
			},
		},
	}

	for _, tc := range testCases {
		s.T().Run(tc.name, func(t *testing.T) {
			// Arrange
			// svc := service.NewUserService()

			// Act

			// Assert
		})
	}
}
