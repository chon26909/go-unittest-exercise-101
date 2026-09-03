package exercise01_test

import (
	"testing"
)

// ----------------------------------------------------------------
// 1) isValidEmail — เขียน test ให้ครบ 2 กรณี (และจับ edge case)
// ----------------------------------------------------------------
func TestIsValidEmail(t *testing.T) {
	t.Run("valid email", func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})

	t.Run("invalid email", func(t *testing.T) {
		// Arrange
		// Act
		// Assert
	})
}

// ----------------------------------------------------------------
// 2) validateAge — table-driven test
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

	// TODO(student): ตรวจว่าระบบใช้ minimumAge: 18, maximumAge: 50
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
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			// Act
			// Assert
		})
	}
}
