package sdk

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Run(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected any
	}{
		"string_literal": {
			input:    `"hello world"`,
			expected: "hello world",
		},
		"number_literal": {
			input:    `123`,
			expected: float64(123),
		},
		"add": {
			input:    `1 + 2 + 3`,
			expected: float64(6),
		},
		"subtract": {
			input:    `7 - 4`,
			expected: float64(3),
		},
		"multiply": {
			input:    `7 * 4`,
			expected: float64(28),
		},
		"divide": {
			input:    `7 / 2`,
			expected: float64(3.5),
		},
		"multiple_arithmetic": {
			input:    `1 + 2 * 3 * 2 / 6`,
			expected: float64(3),
		},
		"concat": {
			input:    `"hello".." ".."world"`,
			expected: "hello world",
		},
		"variable_immutable": {
			input: `
					width = 10
					width
				`,
			expected: float64(10),
		},
		"variable_mutable": {
			input: `
					count mutable = 0
					count = count + 1
					count = count + 1
					count = count + 1
					count
				`,
			expected: float64(3),
		},
		"variable_assign_another_variable": {
			input: `
				x = 10
				y mutable = x
				y = y * 2
				y
				`,
			expected: float64(20),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			actual, err := Run(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}
