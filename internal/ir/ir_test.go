package ir

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ir(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected any
	}{
		"exit_constant": {
			input: `
					start @0
					  result str
					  local "hello world"
					  exit %0
					end
				`,
			expected: "hello world",
		},
		"add": {
			input: `
					start @0
					  result num
					  local 1
					  local 2
					  local 0
					  add %2 %0 %1
					  exit %2
					end
				`,
			expected: float64(3),
		},
		"sub": {
			input: `
					start @0
					  result num
					  local 5
					  local 2
					  local 0
					  sub %2 %0 %1
					  exit %2
					end
				`,
			expected: float64(3),
		},
		"mul": {
			input: `
					start @0
					  result num
					  local 5
					  local 2
					  local 0
					  mul %2 %0 %1
					  exit %2
					end
				`,
			expected: float64(10),
		},
		"div": {
			input: `
					start @0
					  result num
					  local 5
					  local 2
					  local 0
					  div %2 %0 %1
					  exit %2
					end
				`,
			expected: float64(2.5),
		},
		"multiple_arithmetic": {
			input: `
					start @0
					  result num
					  local 1
					  local 2
					  local 3
					  local 0
					  add %3 %0 %1
					  mul %3 %3 %2
					  exit %3
					end
				`,
			expected: float64(9),
		},
		"concat": {
			input: `
					start @0
					  result str
					  local "hello"
					  local " "
					  local "world"
					  local ""
					  concat %3 %0 %1
					  concat %3 %3 %2
					  exit %3
					end
				`,
			expected: "hello world",
		},
		"copy": {
			input: `
					start @0
					  result num
					  local 2
					  local 4
					  copy %0 %1
					  exit %0
					end
				`,
			expected: float64(4),
		},
		"bool_true": {
			input: `
					start @0
					  result bool
					  local true
					  exit %0
					end
				`,
			expected: true,
		},
		"bool_false": {
			input: `
					start @0
					  result bool
					  local false
					  exit %0
					end
				`,
			expected: false,
		},
		"bool_empty": {
			input: `
					start @0
					  result bool
					  local bool
					  exit %0
					end
				`,
			expected: false,
		},
		"list_number": {
			input: `
					start @0
					  result list<num>
					  local 10
					  local 20
					  local 30
					  local list<num>
					  list_new %3
					  list_add %3 %0
					  list_add %3 %1
					  list_add %3 %2
					  exit %3
					end
				`,
			expected: []any{float64(10), float64(20), float64(30)},
		},
		"list_string": {
			input: `
					start @0
					  result list<str>
					  local "hello"
					  local "world"
					  local list<str>
					  list_new %2
					  list_add %2 %0
					  list_add %2 %1
					  exit %2
					end
				`,
			expected: []any{"hello", "world"},
		},
		"list_set": {
			input: `
					start @0
					  result list<str>
					  local list<str>
					  local "hello"
					  local "world"
					  local "ola"
					  local 0
					  list_new %0
					  list_add %0 %1
					  list_add %0 %2
					  list_set %0 %4 %3
					  exit %0
					end
				`,
			expected: []any{"ola", "world"},
		},
		"list_get": {
			input: `
					start @0
					  result str
					  local list<str>
					  local str
					  local "hello"
					  local "world"
					  local 0
					  list_new %0
					  list_add %0 %2
					  list_add %0 %3
					  list_get %0 %1 %4
					  exit %1
					end
				`,
			expected: "hello",
		},
		"list_del": {
			input: `
					start @0
					  result list<str>
					  local list<str>
					  local "hello"
					  local "world"
					  local 0
					  list_new %0
					  list_add %0 %1
					  list_add %0 %2
					  list_del %0 %3
					  exit %0
					end
				`,
			expected: []any{"world"},
		},
		"list_len": {
			input: `
					start @0
					  result num
					  local list<str>
					  local "hello"
					  local "world"
					  local num
					  list_new %0
					  list_add %0 %1
					  list_add %0 %2
					  list_len %0 %3
					  exit %3
					end
				`,
			expected: float64(2),
		},
		"tuple_new": {
			input: `
					start @0
					  result tuple<str,num>
					  local tuple<str,num>
					  tuple_new %0
					  exit %0
					end
				`,
			expected: []any{"", float64(0)},
		},
		"tuple_set": {
			input: `
					start @0
					  result tuple<str,num>
					  local tuple<str,num>
					  local "hello"
					  local 10
					  local 0
					  local 1
					  tuple_new %0
					  tuple_set %0 %3 %1
					  tuple_set %0 %4 %2
					  exit %0
					end
				`,
			expected: []any{"hello", float64(10)},
		},
		"tuple_set_overwrite": {
			input: `
					start @0
					  result tuple<str,num>
					  local tuple<str,num>
					  local "hello"
					  local "world"
					  local 10
					  local 0
					  local 1
					  tuple_new %0
					  tuple_set %0 %4 %1
					  tuple_set %0 %5 %3
					  tuple_set %0 %4 %2
					  exit %0
					end
				`,
			expected: []any{"world", float64(10)},
		},
		"tuple_get_str": {
			input: `
					start @0
					  result str
					  local tuple<str,num>
					  local str
					  local "hello"
					  local 10
					  local 0
					  local 1
					  tuple_new %0
					  tuple_set %0 %4 %2
					  tuple_set %0 %5 %3
					  tuple_get %0 %1 %4
					  exit %1
					end
				`,
			expected: "hello",
		},
		"tuple_get_num": {
			input: `
					start @0
					  result num
					  local tuple<str,num>
					  local num
					  local "hello"
					  local 10
					  local 0
					  local 1
					  tuple_new %0
					  tuple_set %0 %4 %2
					  tuple_set %0 %5 %3
					  tuple_get %0 %1 %5
					  exit %1
					end
				`,
			expected: float64(10),
		},
		"eq_true_num": {
			input: `
					start @0
					  result bool
					  local bool
					  local 10
					  local 10
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"eq_false_num": {
			input: `
					start @0
					  result bool
					  local bool
					  local 10
					  local 20
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"eq_true_str": {
			input: `
					start @0
					  result bool
					  local bool
					  local "hello"
					  local "hello"
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"eq_false_str": {
			input: `
					start @0
					  result bool
					  local bool
					  local "hello"
					  local "world"
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"neq_true_num": {
			input: `
					start @0
					  result bool
					  local bool
					  local 10
					  local 20
					  neq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"neq_false_num": {
			input: `
					start @0
					  result bool
					  local bool
					  local 10
					  local 10
					  neq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"eq_true_list": {
			input: `
					start @0
					  result bool
					  local bool
					  local list<num>
					  local list<num>
					  local 1
					  local 2
					  list_new %1
					  list_add %1 %3
					  list_add %1 %4
					  list_new %2
					  list_add %2 %3
					  list_add %2 %4
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"eq_false_list_element": {
			input: `
					start @0
					  result bool
					  local bool
					  local list<num>
					  local list<num>
					  local 1
					  local 2
					  list_new %1
					  list_add %1 %3
					  list_add %1 %4
					  list_new %2
					  list_add %2 %4
					  list_add %2 %3
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"eq_false_list_length": {
			input: `
					start @0
					  result bool
					  local bool
					  local list<num>
					  local list<num>
					  local 1
					  list_new %1
					  list_add %1 %3
					  list_new %2
					  list_add %2 %3
					  list_add %2 %3
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"eq_true_list_empty": {
			input: `
					start @0
					  result bool
					  local bool
					  local list<num>
					  local list<num>
					  list_new %1
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"eq_true_nested_list": {
			input: `
					start @0
					  result bool
					  local bool
					  local list<list<str>>
					  local list<list<str>>
					  local list<str>
					  local "a"
					  list_new %3
					  list_add %3 %4
					  list_new %1
					  list_add %1 %3
					  list_new %2
					  list_add %2 %3
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"eq_true_tuple": {
			input: `
					start @0
					  result bool
					  local bool
					  local tuple<num, str>
					  local tuple<num, str>
					  local 0
					  local 1
					  local 5
					  local "a"
					  tuple_new %1
					  tuple_set %1 %3 %5
					  tuple_set %1 %4 %6
					  tuple_new %2
					  tuple_set %2 %3 %5
					  tuple_set %2 %4 %6
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"eq_false_tuple": {
			input: `
					start @0
					  result bool
					  local bool
					  local tuple<num, str>
					  local tuple<num, str>
					  local 0
					  local 1
					  local 5
					  local "a"
					  local "b"
					  tuple_new %1
					  tuple_set %1 %3 %5
					  tuple_set %1 %4 %6
					  tuple_new %2
					  tuple_set %2 %3 %5
					  tuple_set %2 %4 %7
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"neq_true_list": {
			input: `
					start @0
					  result bool
					  local bool
					  local list<num>
					  local list<num>
					  local 1
					  list_new %1
					  list_add %1 %3
					  list_new %2
					  neq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"neq_false_tuple": {
			input: `
					start @0
					  result bool
					  local bool
					  local tuple<num, str>
					  local tuple<num, str>
					  tuple_new %1
					  tuple_new %2
					  neq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"lt_under": {
			input: `
					start @0
					  result bool
					  local bool
					  local 10
					  local 20
					  lt %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"lt_exact": {
			input: `
					start @0
					  result bool
					  local bool
					  local 20
					  local 20
					  lt %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"lt_over": {
			input: `
					start @0
					  result bool
					  local bool
					  local 30
					  local 20
					  lt %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"lte_under": {
			input: `
					start @0
					  result bool
					  local bool
					  local 10
					  local 20
					  lte %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"lte_exact": {
			input: `
					start @0
					  result bool
					  local bool
					  local 20
					  local 20
					  lte %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"lte_over": {
			input: `
					start @0
					  result bool
					  local bool
					  local 30
					  local 20
					  lte %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"gt_under": {
			input: `
					start @0
					  result bool
					  local bool
					  local 10
					  local 20
					  gt %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"gt_equal": {
			input: `
					start @0
					  result bool
					  local bool
					  local 20
					  local 20
					  gt %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"gt_over": {
			input: `
					start @0
					  result bool
					  local bool
					  local 30
					  local 20
					  gt %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"gte_under": {
			input: `
					start @0
					  result bool
					  local bool
					  local 10
					  local 20
					  gte %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"gte_equal": {
			input: `
					start @0
					  result bool
					  local bool
					  local 20
					  local 20
					  gte %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"gte_over": {
			input: `
					start @0
					  result bool
					  local bool
					  local 30
					  local 20
					  gt %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"not_true": {
			input: `
					start @0
					  result bool
					  local bool
					  local false
					  not %0 %1
					  exit %0
					end
				`,
			expected: true,
		},
		"not_false": {
			input: `
					start @0
					  result bool
					  local bool
					  local true
					  not %0 %1
					  exit %0
					end
				`,
			expected: false,
		},
		"jmp": {
			input: `
					start @0
					  result num
					  local 10
					  local 2
					  add %0 %0 %1
					  add %0 %0 %1
					  add %0 %0 %1
					  jmp :here
					  add %0 %0 %1
					  add %0 %0 %1
					  :here
					  exit %0
					end
				`,
			expected: float64(16),
		},
		"jif_true": {
			input: `
					start @0
					  result num
					  local true
					  local 0
					  local 1
					  local 2
					  jif %0 :then :else
					  :then
					  copy %1 %2
					  jmp :end
					  :else
					  copy %1 %3
					  :end
					  exit %1
					end
				`,
			expected: float64(1),
		},
		"jif_false": {
			input: `
					start @0
					  result num
					  local false
					  local 0
					  local 1
					  local 2
					  jif %0 :then :else
					  :then
					  copy %1 %2
					  jmp :end
					  :else
					  copy %1 %3
					  :end
					  exit %1
					end
				`,
			expected: float64(2),
		},
		"jif_comparison": {
			input: `
					start @0
					  result num
					  local 3
					  local 7
					  local bool
					  local num
					  gt %2 %0 %1
					  jif %2 :then :else
					  :then
					  copy %3 %0
					  jmp :end
					  :else
					  copy %3 %1
					  :end
					  exit %3
					end
				`,
			expected: float64(7),
		},
		"jif_loop": {
			input: `
					start @0
					  result num
					  local 0
					  local 5
					  local 1
					  local bool
					  local 0
					  :loop
					  lt %3 %0 %1
					  jif %3 :body :done
					  :body
					  add %4 %4 %0
					  add %0 %0 %2
					  jmp :loop
					  :done
					  exit %4
					end
				`,
			expected: float64(10),
		},
		"jif_backward": {
			input: `
					start @0
					  result num
					  local 5
					  local 1
					  local 0
					  local bool
					  :loop
					  sub %0 %0 %1
					  gt %3 %0 %2
					  jif %3 :loop :done
					  :done
					  exit %0
					end
				`,
			expected: float64(0),
		},
		"jif_same_label": {
			input: `
					start @0
					  result num
					  local true
					  local 1
					  jif %0 :next :next
					  add %1 %1 %1
					  :next
					  exit %1
					end
				`,
			expected: float64(1),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			l := NewLexer(tc.input)
			program, err := Parse(l)
			require.NoError(t, err)
			program.Preprocess()
			err = program.Validate()
			require.NoError(t, err)
			actual := program.Run()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_ir_ParseError(t *testing.T) {

	testCases := map[string]struct {
		input    string
		expected error
	}{}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			l := NewLexer(tc.input)
			_, err := Parse(l)
			require.ErrorIs(t, err, tc.expected)
		})
	}
}
