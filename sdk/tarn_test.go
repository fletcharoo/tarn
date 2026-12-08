package sdk

import (
	"testing"

	"github.com/fletcharoo/tarn/internal/frontend"
	"github.com/fletcharoo/tarn/internal/shared"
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
		"tuple_single_number": {
			input: `
				(55,)
				`,
			expected: []any{float64(55)},
		},
		"tuple_single_string": {
			input: `
				name = ("Picard",)
				name
				`,
			expected: []any{"Picard"},
		},
		"tuple_single_bool": {
			input: `
				(true,)
				`,
			expected: []any{true},
		},
		"tuple_two_values": {
			input: `
				person = ("Picard", 55)
				person
				`,
			expected: []any{"Picard", float64(55)},
		},
		"tuple_two_values_same_kind": {
			input: `
				(1, 2)
				`,
			expected: []any{float64(1), float64(2)},
		},
		"tuple_multiple_values": {
			input: `
				ship = ("Enterprise", 1701, "D", true, 5)
				ship
				`,
			expected: []any{"Enterprise", float64(1701), "D", true, float64(5)},
		},
		"tuple_all_kinds": {
			input: `
				("Picard", 55, false, {"Riker", "Data"}, ("Enterprise",))
				`,
			expected: []any{"Picard", float64(55), false, []any{"Riker", "Data"}, []any{"Enterprise"}},
		},
		"tuple_multiline": {
			input: `
				(
					"Picard",
					55,
					true
				)
				`,
			expected: []any{"Picard", float64(55), true},
		},
		"tuple_expressions": {
			input: `
				(1 + 2, "Jean".."-".."Luc", (3 * 4), {1, 2}.(1))
				`,
			expected: []any{float64(3), "Jean-Luc", float64(12), float64(2)},
		},
		"tuple_variables": {
			input: `
				name = "Picard"
				age = 55
				(name, age)
				`,
			expected: []any{"Picard", float64(55)},
		},
		"tuple_paren_without_comma_is_block": {
			input: `
				(1
				 2)
				`,
			expected: float64(2),
		},
		"tuple_of_tuples": {
			input: `
				crew = (("Picard", 55), ("Kirk", 34))
				crew
				`,
			expected: []any{[]any{"Picard", float64(55)}, []any{"Kirk", float64(34)}},
		},
		"tuple_nested_deep": {
			input: `
				(1, (2, (3, ("four",))))
				`,
			expected: []any{float64(1), []any{float64(2), []any{float64(3), []any{"four"}}}},
		},
		"tuple_containing_list": {
			input: `
				({1, 2, 3}, "nums")
				`,
			expected: []any{[]any{float64(1), float64(2), float64(3)}, "nums"},
		},
		"tuple_containing_list_of_tuples": {
			input: `
				("crew", {("Picard", 55), ("Kirk", 34)})
				`,
			expected: []any{"crew", []any{[]any{"Picard", float64(55)}, []any{"Kirk", float64(34)}}},
		},
		"list_of_tuples": {
			input: `
				{("Picard", 55), ("Kirk", 34), ("Janeway", 41)}
				`,
			expected: []any{
				[]any{"Picard", float64(55)},
				[]any{"Kirk", float64(34)},
				[]any{"Janeway", float64(41)},
			},
		},
		"tuple_variable_copy": {
			input: `
				a = ("Picard", 55)
				b = a
				b
				`,
			expected: []any{"Picard", float64(55)},
		},
		"tuple_reassign": {
			input: `
				person mutable = ("Picard", 55)
				person = ("Kirk", 34)
				person
				`,
			expected: []any{"Kirk", float64(34)},
		},
		"tuple_get_first": {
			input: `
				person = ("Picard", 55)
				person.(0)
				`,
			expected: "Picard",
		},
		"tuple_get_second": {
			input: `
				person = ("Picard", 55)
				person.(1)
				`,
			expected: float64(55),
		},
		"tuple_get_last_of_many": {
			input: `
				ship = ("Enterprise", 1701, "D", true, 5)
				ship.(4)
				`,
			expected: float64(5),
		},
		"tuple_get_bool": {
			input: `
				ship = ("Enterprise", 1701, "D", true, 5)
				ship.(3)
				`,
			expected: true,
		},
		"tuple_get_list": {
			input: `
				t = ({1, 2, 3}, "nums")
				t.(0)
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"tuple_get_single": {
			input: `
				name = ("Picard",)
				name.(0)
				`,
			expected: "Picard",
		},
		"tuple_get_literal": {
			input: `
				("Picard", 55).(1)
				`,
			expected: float64(55),
		},
		"tuple_get_arithmetic": {
			input: `
				person = ("Picard", 55)
				person.(1) + 1
				`,
			expected: float64(56),
		},
		"tuple_get_concat": {
			input: `
				name = ("Jean-Luc", "Picard")
				name.(0).." "..name.(1)
				`,
			expected: "Jean-Luc Picard",
		},
		"tuple_get_assign_variable": {
			input: `
				person = ("Picard", 55)
				age = person.(1)
				age
				`,
			expected: float64(55),
		},
		"tuple_get_into_tuple": {
			input: `
				person = ("Picard", 55)
				(person.(1), person.(0))
				`,
			expected: []any{float64(55), "Picard"},
		},
		"tuple_get_nested_tuple": {
			input: `
				crew = (("Picard", 55), ("Kirk", 34))
				crew.(1)
				`,
			expected: []any{"Kirk", float64(34)},
		},
		"tuple_get_nested_value": {
			input: `
				crew = (("Picard", 55), ("Kirk", 34))
				crew.(1).(0)
				`,
			expected: "Kirk",
		},
		"tuple_get_deep_nested_value": {
			input: `
				(1, (2, (3, ("four",)))).(1).(1).(1).(0)
				`,
			expected: "four",
		},
		"tuple_get_list_value": {
			input: `
				t = ({10, 20, 30}, "nums")
				t.(0).(2)
				`,
			expected: float64(30),
		},
		"list_of_tuples_get_value": {
			input: `
				crew = {("Picard", 55), ("Kirk", 34)}
				crew.(1).(0)
				`,
			expected: "Kirk",
		},
		"tuple_set_first": {
			input: `
				person mutable = ("Picard", 55)
				person.(0) = "Kirk"
				`,
			expected: []any{"Kirk", float64(55)},
		},
		"tuple_set_second": {
			input: `
				person mutable = ("Picard", 55)
				person.(1) = 34
				`,
			expected: []any{"Picard", float64(34)},
		},
		"tuple_set_single": {
			input: `
				name mutable = ("Picard",)
				name.(0) = "Kirk"
				`,
			expected: []any{"Kirk"},
		},
		"tuple_set_bool": {
			input: `
				ship mutable = ("Enterprise", true)
				ship.(1) = false
				`,
			expected: []any{"Enterprise", false},
		},
		"tuple_set_list": {
			input: `
				t mutable = ({1, 2}, "nums")
				t.(0) = {3, 4, 5}
				`,
			expected: []any{[]any{float64(3), float64(4), float64(5)}, "nums"},
		},
		"tuple_set_then_get": {
			input: `
				person mutable = ("Picard", 55)
				person.(0) = "Kirk"
				person.(0)
				`,
			expected: "Kirk",
		},
		"tuple_set_all": {
			input: `
				person mutable = ("Picard", 55)
				person.(0) = "Kirk"
				person.(1) = 34
				person
				`,
			expected: []any{"Kirk", float64(34)},
		},
		"tuple_set_overwrite": {
			input: `
				person mutable = ("Picard", 55)
				person.(0) = "Kirk"
				person.(0) = "Janeway"
				person
				`,
			expected: []any{"Janeway", float64(55)},
		},
		"tuple_set_expression": {
			input: `
				person mutable = ("Picard", 55)
				person.(1) = person.(1) + 1
				person
				`,
			expected: []any{"Picard", float64(56)},
		},
		"tuple_set_variable": {
			input: `
				name = "Kirk"
				person mutable = ("Picard", 55)
				person.(0) = name
				`,
			expected: []any{"Kirk", float64(55)},
		},
		"tuple_set_nested_tuple": {
			input: `
				crew mutable = (("Picard", 55), ("Kirk", 34))
				crew.(1) = ("Janeway", 41)
				`,
			expected: []any{[]any{"Picard", float64(55)}, []any{"Janeway", float64(41)}},
		},
		"tuple_set_nested_value": {
			input: `
				crew mutable = (("Picard", 55), ("Kirk", 34))
				crew.(1).(0) = "Janeway"
				crew
				`,
			expected: []any{[]any{"Picard", float64(55)}, []any{"Janeway", float64(34)}},
		},
		"tuple_set_deep_nested_value": {
			input: `
				t mutable = (1, (2, (3, ("four",))))
				t.(1).(1).(1).(0) = "five"
				t
				`,
			expected: []any{float64(1), []any{float64(2), []any{float64(3), []any{"five"}}}},
		},
		"tuple_set_nested_then_get": {
			input: `
				crew mutable = (("Picard", 55), ("Kirk", 34))
				crew.(0).(1) = 60
				crew.(0).(1)
				`,
			expected: float64(60),
		},
		"tuple_set_list_value": {
			input: `
				t mutable = ({1, 2, 3}, "nums")
				t.(0).(1) = 20
				t
				`,
			expected: []any{[]any{float64(1), float64(20), float64(3)}, "nums"},
		},
		"list_of_tuples_set_tuple": {
			input: `
				crew mutable = {("Picard", 55), ("Kirk", 34)}
				crew.(0) = ("Janeway", 41)
				`,
			expected: []any{[]any{"Janeway", float64(41)}, []any{"Kirk", float64(34)}},
		},
		"list_of_tuples_set_value": {
			input: `
				crew mutable = {("Picard", 55), ("Kirk", 34)}
				crew.(1).(1) = 35
				crew
				`,
			expected: []any{[]any{"Picard", float64(55)}, []any{"Kirk", float64(35)}},
		},
		"newline_multiple_blank_lines": {
			input: `
				x = 1


				y = 2

				x + y
				`,
			expected: float64(3),
		},
		"newline_crlf": {
			input:    "x = 1\r\ny = 2\r\nx + y\r\n",
			expected: float64(3),
		},
		"newline_no_trailing": {
			input:    "x = 1\nx",
			expected: float64(1),
		},
		"newline_block_single_line": {
			input: `
				(x = 1)
				`,
			expected: float64(1),
		},
		"newline_block_multiline": {
			input: `
				area = (
					width = 10

					height = 20
					width * height
				)
				area
				`,
			expected: float64(200),
		},
		"newline_block_close_same_line": {
			input: `
				area = (
					width = 10
					width * 2)
				area
				`,
			expected: float64(20),
		},
		"newline_list_multiline": {
			input: `
				{
					1,
					2,
					3
				}
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"newline_list_leading_commas": {
			input: `
				{
					1
					, 2
					, 3
				}
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"newline_list_assigned_multiline": {
			input: `
				names = {
					"Picard",
					"Kirk"
				}
				names
				`,
			expected: []any{"Picard", "Kirk"},
		},
		"newline_tuple_single_multiline": {
			input: `
				(
					55,
				)
				`,
			expected: []any{float64(55)},
		},
		"newline_tuple_close_on_new_line": {
			input: `
				(1, 2
				)
				`,
			expected: []any{float64(1), float64(2)},
		},
		"newline_tuple_leading_commas": {
			input: `
				(1,
					2
					, 3)
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"semicolon_block": {
			input: `
				( width = 10; height = 20; width*height )
				`,
			expected: float64(200),
		},
		"semicolon_top_level": {
			input: `
				x = 1; y = 2; x + y
				`,
			expected: float64(3),
		},
		"semicolon_no_spaces": {
			input:    "x=1;x",
			expected: float64(1),
		},
		"semicolon_mixed_with_newlines": {
			input: `
				x mutable = 1; x = x + 1
				y = 10
				x = x * y; x
				`,
			expected: float64(20),
		},
		"semicolon_multiline_block": {
			input: `
				area = (
					width = 10; height = 20
					width * height
				)
				area
				`,
			expected: float64(200),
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
			expected: shared.ErrEmptyBlock,
		},
		"unexpected_token": {
			input:    `~`,
			expected: frontend.ErrInvalidRune,
		},
		"unexpected_eof": {
			input:    `"hello`,
			expected: shared.ErrUnexpectedEOF,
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
			expected: shared.ErrVariableNotDefined,
		},
		"variable_destroyed": {
			input: `
					( width = 10 )
					width
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"variable_not_mutable": {
			input: `
					x = 10
					x = 20
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"list_empty": {
			input: `
					l = {}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"list_mixed_kinds": {
			input: `
					l = {1, 2, "hello world"}
				`,
			expected: shared.ErrListMixedKinds,
		},
		"list_missing_expr": {
			input: `
					l = {1, 2,}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"list_of_mixed_list": {
			input: `
					l = {{1, 2, 3}, {"hello world"}}
				`,
			expected: shared.ErrListMixedKinds,
		},
		"list_index_not_number": {
			input: `
				{1, 2, 3}.("hello world")
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"index_not_indexable": {
			input: `
				x = 5
				x.(0)
				`,
			expected: shared.ErrNotIndexable,
		},
		"list_set_tuple_wrong_kind": {
			input: `
				crew mutable = {("Picard", 55)}
				crew.(0) = (55, "Picard")
				`,
			expected: shared.ErrRegisterNotListKind,
		},
		"list_mixed_tuple_kinds": {
			input: `
				{("Picard", 55), (55, "Picard")}
				`,
			expected: shared.ErrListMixedKinds,
		},
		"list_mixed_tuple_lengths": {
			input: `
				{("Picard", 55), ("Kirk", 34, true)}
				`,
			expected: shared.ErrListMixedKinds,
		},
		"tuple_empty": {
			input: `
				()
				`,
			expected: shared.ErrEmptyBlock,
		},
		"tuple_trailing_comma_multiple": {
			input: `
				(1, 2,)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"tuple_leading_comma": {
			input: `
				(, 1)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"tuple_double_comma": {
			input: `
				(1,, 2)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"tuple_unclosed": {
			input: `
				(1, 2
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"tuple_comma_after_block_statements": {
			input: `
				(1 2, 3)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"tuple_assignment_first_value": {
			input: `
				(x = 1, 2)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"tuple_assignment_second_value": {
			input: `
				(1, x = 2)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"tuple_reassign_different_kinds": {
			input: `
				person mutable = ("Picard", 55)
				person = (55, "Picard")
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"tuple_reassign_different_length": {
			input: `
				person mutable = ("Picard", 55)
				person = ("Picard", 55, true)
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"tuple_get_out_of_bounds": {
			input: `
				("Picard", 55).(2)
				`,
			expected: shared.ErrTupleIndexOutOfBounds,
		},
		"tuple_get_single_out_of_bounds": {
			input: `
				("Picard",).(1)
				`,
			expected: shared.ErrTupleIndexOutOfBounds,
		},
		"tuple_get_nested_out_of_bounds": {
			input: `
				crew = (("Picard", 55), ("Kirk", 34))
				crew.(1).(2)
				`,
			expected: shared.ErrTupleIndexOutOfBounds,
		},
		"tuple_get_index_variable": {
			input: `
				i = 0
				("Picard", 55).(i)
				`,
			expected: shared.ErrTupleIndexNotLiteral,
		},
		"tuple_get_index_arithmetic": {
			input: `
				("Picard", 55).(0 + 1)
				`,
			expected: shared.ErrTupleIndexNotLiteral,
		},
		"tuple_get_index_decimal": {
			input: `
				("Picard", 55).(0.5)
				`,
			expected: shared.ErrTupleIndexNotLiteral,
		},
		"tuple_get_index_string": {
			input: `
				("Picard", 55).("0")
				`,
			expected: shared.ErrTupleIndexNotLiteral,
		},
		"tuple_set_immutable": {
			input: `
				person = ("Picard", 55)
				person.(0) = "Kirk"
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"tuple_set_nested_immutable": {
			input: `
				crew = (("Picard", 55), ("Kirk", 34))
				crew.(1).(0) = "Janeway"
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"tuple_set_not_defined": {
			input: `
				person.(0) = "Kirk"
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"tuple_set_literal": {
			input: `
				("Picard", 55).(0) = "Kirk"
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"tuple_set_mutable_keyword": {
			input: `
				person mutable = ("Picard", 55)
				person.(0) mutable = "Kirk"
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"tuple_set_wrong_kind": {
			input: `
				person mutable = ("Picard", 55)
				person.(0) = 55
				`,
			expected: shared.ErrRegisterNotTupleKind,
		},
		"tuple_set_wrong_tuple_kind": {
			input: `
				crew mutable = (("Picard", 55), ("Kirk", 34))
				crew.(0) = (55, "Picard")
				`,
			expected: shared.ErrRegisterNotTupleKind,
		},
		"tuple_set_nested_wrong_kind": {
			input: `
				crew mutable = (("Picard", 55), ("Kirk", 34))
				crew.(0).(1) = "55"
				`,
			expected: shared.ErrRegisterNotTupleKind,
		},
		"tuple_set_out_of_bounds": {
			input: `
				person mutable = ("Picard", 55)
				person.(2) = "Kirk"
				`,
			expected: shared.ErrTupleIndexOutOfBounds,
		},
		"tuple_set_index_variable": {
			input: `
				i = 0
				person mutable = ("Picard", 55)
				person.(i) = "Kirk"
				`,
			expected: shared.ErrTupleIndexNotLiteral,
		},
		"newline_two_statements_same_line": {
			input: `
				x = 1 y = 2
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_two_expressions_same_line": {
			input: `
				1 2
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_block_statements_same_line": {
			input: `
				(x = 1 x)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_deferred_block_statements_same_line": {
			input: `
				[x = 1 x]
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_after_operator": {
			input: `
				1 +
				2
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_before_operator": {
			input: `
				1
				+ 2
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_after_equal": {
			input: `
				x =
				10
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_before_equal": {
			input: `
				x
				= 10
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_before_mutable": {
			input: `
				x
				mutable = 10
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_after_mutable": {
			input: `
				x mutable
				= 10
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_before_index": {
			input: `
				l = {1, 2}
				l
				.(0)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_inside_index": {
			input: `
				l = {1, 2}
				l.(
				0)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"newline_tuple_before_first_comma": {
			input: `
				(1
				, 2)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_trailing_newline": {
			input: `
				width = 10;
				width
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_trailing_space_newline": {
			input:    "width = 10;   \nwidth",
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_trailing_eof": {
			input:    "width = 10;",
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_before_block_close": {
			input: `
				( width = 10; )
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_before_deferred_block_close": {
			input: `
				[ width = 10; ]
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_double": {
			input: `
				x = 1;; x
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_leading": {
			input: `
				; x = 1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_block_leading": {
			input: `
				(; 1)
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_in_list": {
			input: `
				{1; 2}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"semicolon_in_tuple": {
			input: `
				(1, 2; 3)
				`,
			expected: shared.ErrUnexpectedToken,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Run(tc.input)
			require.ErrorIs(t, err, tc.expected)
		})
	}
}
