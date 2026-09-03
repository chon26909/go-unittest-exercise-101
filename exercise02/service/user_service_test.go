package service_test

import (
	"errors"
	"go-unit-test-101/exercise02/service"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ----------------------------------------------------------------
// isValidEmail — เขียน test ให้ครบ 2 กรณี (และจับ edge case)
// ----------------------------------------------------------------
func TestIsValidEmail(t *testing.T) {
	t.Run("valid email", func(t *testing.T) {
		// Arrange
		email := "test@mail.com"
		expected := true

		// Act
		actual := service.IsValidEmail(email)

		// Assert
		assert.Equal(t, expected, actual)
	})

	t.Run("invalid email", func(t *testing.T) {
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
func TestValidateAge(t *testing.T) {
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
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			minimumAge := 18
			maximumAge := 50

			// Act
			err := service.ValidateAge(minimumAge, maximumAge, tc.input.age)

			// Assert
			assert.ErrorIs(t, err, tc.expected.err)
		})
	}
}
