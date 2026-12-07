package sdk

import (
	"testing"

	"github.com/fletcharoo/tarn/internal/frontend"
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
		"block_eval": {
			input: `
					2 + (3 * 4)
				`,
			expected: float64(14),
		},
		"bool_true": {
			input: `
				true
				`,
			expected: true,
		},
		"bool_false": {
			input: `
				false
				`,
			expected: false,
		},
		"variable_bool": {
			input: `
				alive = true
				alive
				`,
			expected: true,
		},
		"variable_bool_mutable": {
			input: `
				alive mutable = true
				alive = false
				alive
				`,
			expected: false,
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

func Test_Run_Error(t *testing.T) {

	testCases := map[string]struct {
		input    string
		expected error
	}{
		"empty": {
			input:    ``,
			expected: frontend.ErrEmptyBlock,
		},
		"unexpected_token": {
			input:    `~`,
			expected: frontend.ErrInvalidRune,
		},
		"unexpected_eof": {
			input:    `"hello`,
			expected: frontend.ErrUnexpectedEOF,
		},
		"number_has_decimal": {
			input:    `123.456.789`,
			expected: frontend.ErrNumberHasDecimal,
		},
		"variable_not_defined": {
			input: `
					x = 10
					y
				`,
			expected: frontend.ErrVariableNotDefined,
		},
		"variable_destroyed": {
			input: `
					( width = 10 )
					width
				`,
			expected: frontend.ErrVariableNotDefined,
		},
		"variable_not_mutable": {
			input: `
					x = 10
					x = 20
				`,
			expected: frontend.ErrVariableNotMutable,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Run(tc.input)
			require.ErrorIs(t, err, tc.expected)
		})
	}
}
