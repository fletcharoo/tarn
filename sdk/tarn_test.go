package sdk

import (
	"testing"

	"github.com/fletcharoo/tarn/internal/frontend"
	"github.com/fletcharoo/tarn/internal/ir"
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
		"list_number": {
			input: `
				nums = {2, 4, 6}
				nums
				`,
			expected: []any{float64(2), float64(4), float64(6)},
		},
		"list_number_maths": {
			input: `
				nums = {2, 4, 6*2}
				nums
				`,
			expected: []any{float64(2), float64(4), float64(12)},
		},
		"list_string": {
			input: `
				nums = {"hello", "world"}
				nums
				`,
			expected: []any{"hello", "world"},
		},
		"list_string_concat": {
			input: `
				nums = {"hello", "world", "this".." ".."is".." ".."a".." ".."list"}
				nums
				`,
			expected: []any{"hello", "world", "this is a list"},
		},
		"list_of_lists": {
			input: `
				nameLists = {{"Picard", "Kirk"}, {"Janeway"}}
				`,
			expected: []any{[]any{"Picard", "Kirk"}, []any{"Janeway"}},
		},
		"list_literal_index": {
			input: `
				{"hello", "world", "something"}.(1)
				`,
			expected: "world",
		},
		"list_variable_index": {
			input: `
				l = {"hello", "world", "something"}
				l.(1)
				`,
			expected: "world",
		},
		"list_index_with_variable": {
			input: `
				l = {"hello", "world", "something"}
				i = 1
				l.(i)
				`,
			expected: "world",
		},
		"list_index_arithmetic": {
			input: `
				l = {"hello", "world", "something"}
				l.(1+1)
				`,
			expected: "something",
		},
		"list_index_leading_arithmetic": {
			input: `
				l = {1, 2, 3, 4, 5, 6}
				l.(1+1)*2
				`,
			expected: float64(6),
		},
		"list_index_leading_concat": {
			input: `
				l = {"hello", " ", "world"}
				l.(0)..l.(1)..l.(2)
				`,
			expected: "hello world",
		},
		"list_set_index": {
			input: `
				names mutable = {"Picard", "Kirk", "Janeway"}
				names.(1) = "Spock"
				`,
			expected: []any{"Picard", "Spock", "Janeway"},
		},
		"list_set_index_variable": {
			input: `
				index = 2
				names mutable = {"Picard", "Kirk", "Janeway"}
				names.(index) = "Spock"
				`,
			expected: []any{"Picard", "Kirk", "Spock"},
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
		"list_empty": {
			input: `
					l = {}
				`,
			expected: frontend.ErrUnexpectedToken,
		},
		"list_mixed_kinds": {
			input: `
					l = {1, 2, "hello world"}
				`,
			expected: frontend.ErrListMixedKinds,
		},
		"list_missing_expr": {
			input: `
					l = {1, 2,}
				`,
			expected: frontend.ErrUnexpectedToken,
		},
		"list_of_mixed_list": {
			input: `
					l = {{1, 2, 3}, {"hello world"}}
				`,
			expected: frontend.ErrListMixedKinds,
		},
		"list_index_not_number": {
			input: `
				{1, 2, 3}.("hello world")
				`,
			expected: ir.ErrRegisterNotNumber,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Run(tc.input)
			require.ErrorIs(t, err, tc.expected)
		})
	}
}
