package ir

import (
	"testing"

	"github.com/fletcharoo/tarn/internal/shared"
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
		"union_set_exit_str": {
			input: `
					start @0
					  result union<str, num>
					  local union<str, num>
					  local "hi"
					  union_set %0 %1
					  exit %0
					end
				`,
			expected: shared.UnionValue{Tag: 0, Value: "hi"},
		},
		"union_set_exit_num": {
			input: `
					start @0
					  result union<str, num>
					  local union<str, num>
					  local 5
					  union_set %0 %1
					  exit %0
					end
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(5)},
		},
		"union_set_overwrite": {
			input: `
					start @0
					  result union<str, num>
					  local union<str, num>
					  local "hi"
					  local 5
					  union_set %0 %1
					  union_set %0 %2
					  exit %0
					end
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(5)},
		},
		"union_default_local": {
			input: `
					start @0
					  result union<str, num>
					  local union<str, num>
					  exit %0
					end
				`,
			expected: shared.UnionValue{Tag: 0, Value: ""},
		},
		"union_get": {
			input: `
					start @0
					  result num
					  local union<str, num>
					  local 7
					  local num
					  union_set %0 %1
					  union_get %0 %2
					  exit %2
					end
				`,
			expected: float64(7),
		},
		"union_is_true": {
			input: `
					start @0
					  result bool
					  local bool
					  local union<str, num>
					  local 5
					  union_set %1 %2
					  union_is %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"union_is_false": {
			input: `
					start @0
					  result bool
					  local bool
					  local union<str, num>
					  local 5
					  local str
					  union_set %1 %2
					  union_is %0 %1 %3
					  exit %0
					end
				`,
			expected: false,
		},
		"union_is_jif_branch": {
			input: `
					start @0
					  result str
					  local union<str, num>
					  local 5
					  local bool
					  local str
					  local "was str"
					  local "was num"
					  union_set %0 %1
					  union_is %2 %0 %3
					  jif %2 :isstr :isnum
					  :isstr
					  copy %3 %4
					  jmp :end
					  :isnum
					  copy %3 %5
					  :end
					  exit %3
					end
				`,
			expected: "was num",
		},
		"union_set_deep": {
			input: `
					start @0
					  result union<list<num>, str>
					  local union<list<num>, str>
					  local list<num>
					  local 1
					  list_new %1
					  list_add %1 %2
					  union_set %0 %1
					  list_add %1 %2
					  exit %0
					end
				`,
			expected: shared.UnionValue{Tag: 0, Value: []any{float64(1)}},
		},
		"union_get_deep": {
			input: `
					start @0
					  result list<num>
					  local union<list<num>, str>
					  local list<num>
					  local 1
					  local list<num>
					  list_new %1
					  list_add %1 %2
					  union_set %0 %1
					  union_get %0 %3
					  list_add %3 %2
					  union_get %0 %1
					  exit %1
					end
				`,
			expected: []any{float64(1)},
		},
		"union_copy_deep": {
			input: `
					start @0
					  result union<list<num>, str>
					  local union<list<num>, str>
					  local union<list<num>, str>
					  local list<num>
					  local 1
					  list_new %2
					  list_add %2 %3
					  union_set %0 %2
					  copy %1 %0
					  list_add %2 %3
					  union_set %0 %2
					  exit %1
					end
				`,
			expected: shared.UnionValue{Tag: 0, Value: []any{float64(1)}},
		},
		"union_of_list": {
			input: `
					start @0
					  result list<num>
					  local union<list<num>, str>
					  local list<num>
					  local 1
					  local 2
					  list_new %1
					  list_add %1 %2
					  list_add %1 %3
					  union_set %0 %1
					  union_get %0 %1
					  exit %1
					end
				`,
			expected: []any{float64(1), float64(2)},
		},
		"union_nested": {
			input: `
					start @0
					  result union<union<str, num>, bool>
					  local union<union<str, num>, bool>
					  local union<str, num>
					  local 3
					  union_set %1 %2
					  union_set %0 %1
					  exit %0
					end
				`,
			expected: shared.UnionValue{Tag: 0, Value: shared.UnionValue{Tag: 1, Value: float64(3)}},
		},
		"list_of_unions": {
			input: `
					start @0
					  result list<union<str, num>>
					  local list<union<str, num>>
					  local union<str, num>
					  local "a"
					  local 2
					  list_new %0
					  union_set %1 %2
					  list_add %0 %1
					  union_set %1 %3
					  list_add %0 %1
					  exit %0
					end
				`,
			expected: []any{shared.UnionValue{Tag: 0, Value: "a"}, shared.UnionValue{Tag: 1, Value: float64(2)}},
		},
		"list_get_union": {
			input: `
					start @0
					  result num
					  local list<union<str, num>>
					  local union<str, num>
					  local "a"
					  local 2
					  local 1
					  local union<str, num>
					  local num
					  list_new %0
					  union_set %1 %2
					  list_add %0 %1
					  union_set %1 %3
					  list_add %0 %1
					  list_get %0 %5 %4
					  union_get %5 %6
					  exit %6
					end
				`,
			expected: float64(2),
		},
		"tuple_with_union": {
			input: `
					start @0
					  result str
					  local tuple<num, union<str, num>>
					  local union<str, num>
					  local "x"
					  local 1
					  local union<str, num>
					  local str
					  tuple_new %0
					  union_set %1 %2
					  tuple_set %0 %3 %1
					  tuple_get %0 %4 %3
					  union_get %4 %5
					  exit %5
					end
				`,
			expected: "x",
		},
		"tuple_with_union_default": {
			input: `
					start @0
					  result tuple<num, union<str, num>>
					  local tuple<num, union<str, num>>
					  tuple_new %0
					  exit %0
					end
				`,
			expected: []any{float64(0), shared.UnionValue{Tag: 0, Value: ""}},
		},
		"eq_true_union": {
			input: `
					start @0
					  result bool
					  local bool
					  local union<str, num>
					  local union<str, num>
					  local "a"
					  union_set %1 %3
					  union_set %2 %3
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"eq_false_union_tag": {
			input: `
					start @0
					  result bool
					  local bool
					  local union<str, num>
					  local union<str, num>
					  local 0
					  union_set %2 %3
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"eq_false_union_value": {
			input: `
					start @0
					  result bool
					  local bool
					  local union<str, num>
					  local union<str, num>
					  local "a"
					  local "b"
					  union_set %1 %3
					  union_set %2 %4
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"eq_true_union_of_list": {
			input: `
					start @0
					  result bool
					  local bool
					  local union<list<num>, str>
					  local union<list<num>, str>
					  local list<num>
					  local 1
					  list_new %3
					  list_add %3 %4
					  union_set %1 %3
					  union_set %2 %3
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"neq_true_union": {
			input: `
					start @0
					  result bool
					  local bool
					  local union<str, num>
					  local union<str, num>
					  local 1
					  local 2
					  union_set %1 %3
					  union_set %2 %4
					  neq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"record_default_local": {
			input: `
					start @0
					  result record<point = .x num, .y num>
					  local record<point = .x num, .y num>
					  exit %0
					end
				`,
			expected: []any{float64(0), float64(0)},
		},
		"record_set": {
			input: `
					start @0
					  result record<point = .x num, .y num>
					  local record<point = .x num, .y num>
					  local 10
					  local 20
					  record_set %0 .x %1
					  record_set %0 .y %2
					  exit %0
					end
				`,
			expected: []any{float64(10), float64(20)},
		},
		"record_set_overwrite": {
			input: `
					start @0
					  result record<point = .x num, .y num>
					  local record<point = .x num, .y num>
					  local 1
					  local 2
					  record_set %0 .x %1
					  record_set %0 .x %2
					  exit %0
					end
				`,
			expected: []any{float64(2), float64(0)},
		},
		"record_get": {
			input: `
					start @0
					  result num
					  local record<point = .x num, .y num>
					  local 7
					  local num
					  record_set %0 .y %1
					  record_get %0 %2 .y
					  exit %2
					end
				`,
			expected: float64(7),
		},
		"record_str_field": {
			input: `
					start @0
					  result record<user = .name str, .age num>
					  local record<user = .name str, .age num>
					  local "bob"
					  record_set %0 .name %1
					  exit %0
					end
				`,
			expected: []any{"bob", float64(0)},
		},
		"record_new_resets": {
			input: `
					start @0
					  result record<point = .x num, .y num>
					  local record<point = .x num, .y num>
					  local 5
					  record_set %0 .x %1
					  record_new %0
					  exit %0
					end
				`,
			expected: []any{float64(0), float64(0)},
		},
		"record_copy_deep": {
			input: `
					start @0
					  result record<point = .x num, .y num>
					  local record<point = .x num, .y num>
					  local record<point = .x num, .y num>
					  local 20
					  copy %1 %0
					  record_set %1 .y %2
					  exit %0
					end
				`,
			expected: []any{float64(0), float64(0)},
		},
		"record_set_nested": {
			input: `
					start @0
					  result record<line = .a record<point = .x num, .y num>, .b str>
					  local record<line = .a record<point = .x num, .y num>, .b str>
					  local record<point = .x num, .y num>
					  local 3
					  record_set %1 .x %2
					  record_set %0 .a %1
					  exit %0
					end
				`,
			expected: []any{[]any{float64(3), float64(0)}, ""},
		},
		"record_get_nested": {
			input: `
					start @0
					  result num
					  local record<line = .a record<point = .x num, .y num>, .b str>
					  local record<point = .x num, .y num>
					  local 3
					  local num
					  record_set %1 .x %2
					  record_set %0 .a %1
					  record_new %1
					  record_get %0 %1 .a
					  record_get %1 %3 .x
					  exit %3
					end
				`,
			expected: float64(3),
		},
		"record_set_deep": {
			input: `
					start @0
					  result record<line = .a record<point = .x num, .y num>, .b str>
					  local record<line = .a record<point = .x num, .y num>, .b str>
					  local record<point = .x num, .y num>
					  local 3
					  record_set %0 .a %1
					  record_set %1 .x %2
					  exit %0
					end
				`,
			expected: []any{[]any{float64(0), float64(0)}, ""},
		},
		"record_get_deep": {
			input: `
					start @0
					  result record<line = .a record<point = .x num, .y num>, .b str>
					  local record<line = .a record<point = .x num, .y num>, .b str>
					  local record<point = .x num, .y num>
					  local 3
					  record_get %0 %1 .a
					  record_set %1 .x %2
					  exit %0
					end
				`,
			expected: []any{[]any{float64(0), float64(0)}, ""},
		},
		"record_union_field": {
			input: `
					start @0
					  result record<holder = .v union<str, num>>
					  local record<holder = .v union<str, num>>
					  local union<str, num>
					  local 5
					  union_set %1 %2
					  record_set %0 .v %1
					  exit %0
					end
				`,
			expected: []any{shared.UnionValue{Tag: 1, Value: float64(5)}},
		},
		"list_of_records": {
			input: `
					start @0
					  result list<record<point = .x num>>
					  local list<record<point = .x num>>
					  local record<point = .x num>
					  local 1
					  list_new %0
					  record_set %1 .x %2
					  list_add %0 %1
					  exit %0
					end
				`,
			expected: []any{[]any{float64(1)}},
		},
		"union_of_record": {
			input: `
					start @0
					  result bool
					  local bool
					  local union<num, record<point = .x num>>
					  local record<point = .x num>
					  union_set %1 %2
					  union_is %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"eq_true_record": {
			input: `
					start @0
					  result bool
					  local bool
					  local record<point = .x num, .y num>
					  local record<point = .x num, .y num>
					  local 1
					  record_set %1 .x %3
					  record_set %2 .x %3
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
		},
		"eq_false_record": {
			input: `
					start @0
					  result bool
					  local bool
					  local record<point = .x num, .y num>
					  local record<point = .x num, .y num>
					  local 1
					  record_set %1 .x %3
					  eq %0 %1 %2
					  exit %0
					end
				`,
			expected: false,
		},
		"neq_true_record": {
			input: `
					start @0
					  result bool
					  local bool
					  local record<point = .x num, .y num>
					  local record<point = .x num, .y num>
					  local 1
					  record_set %1 .y %3
					  neq %0 %1 %2
					  exit %0
					end
				`,
			expected: true,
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
	}{
		"union_one_kind": {
			input: `
					start @0
					  result union<str>
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrUnionTooFewKinds,
		},
		"union_no_kinds": {
			input: `
					start @0
					  result union<>
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrUnionTooFewKinds,
		},
		"union_duplicate": {
			input: `
					start @0
					  result union<str, str>
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrUnionDuplicateKind,
		},
		"union_duplicate_nested": {
			input: `
					start @0
					  result union<list<num>, str, list<num>>
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrUnionDuplicateKind,
		},
		"union_duplicate_local": {
			input: `
					start @0
					  result num
					  local union<num, num>
					  exit %0
					end
				`,
			expected: shared.ErrUnionDuplicateKind,
		},
		"union_unclosed": {
			input: `
					start @0
					  result union<str, num
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"union_missing_pointy": {
			input: `
					start @0
					  result union str
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"union_set_missing_register": {
			input: `
					start @0
					  result num
					  local union<str, num>
					  union_set %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"union_is_missing_register": {
			input: `
					start @0
					  result num
					  local bool
					  local union<str, num>
					  union_is %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_no_fields": {
			input: `
					start @0
					  result num
					  local record<point = >
					  exit %0
					end
				`,
			expected: shared.ErrRecordNoFields,
		},
		"record_duplicate_field": {
			input: `
					start @0
					  result num
					  local record<point = .x num, .x str>
					  exit %0
					end
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"record_missing_name": {
			input: `
					start @0
					  result num
					  local record<.x num>
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_keyword_name": {
			input: `
					start @0
					  result num
					  local record<num = .x num>
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_missing_equal_sign": {
			input: `
					start @0
					  result num
					  local record<point .x num>
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_bare_field": {
			input: `
					start @0
					  result num
					  local record<point = x num>
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_unclosed": {
			input: `
					start @0
					  result num
					  local record<point = .x num
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_set_unknown_field": {
			input: `
					start @0
					  result num
					  local record<point = .x num>
					  local 1
					  record_set %0 .z %1
					  exit %1
					end
				`,
			expected: shared.ErrRecordNoField,
		},
		"record_get_unknown_field": {
			input: `
					start @0
					  result num
					  local record<point = .x num>
					  local 1
					  record_get %0 %1 .z
					  exit %1
					end
				`,
			expected: shared.ErrRecordNoField,
		},
		"record_set_not_record": {
			input: `
					start @0
					  result num
					  local 1
					  record_set %0 .x %0
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotRecord,
		},
		"record_get_undeclared_register": {
			input: `
					start @0
					  result num
					  record_get %0 %0 .x
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterOutOfBounds,
		},
		"record_set_missing_field": {
			input: `
					start @0
					  result num
					  local record<point = .x num>
					  local 1
					  record_set %0 %1
					  exit %1
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"unknown_opcode": {
			input: `
					start @0
					  result num
					  local 1
					  foo %0
					  exit %0
					end
				`,
			expected: shared.ErrUnknownOpcode,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			l := NewLexer(tc.input)
			_, err := Parse(l)
			require.ErrorIs(t, err, tc.expected)
		})
	}
}

func Test_ir_ValidateError(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected error
	}{
		"union_set_non_member": {
			input: `
					start @0
					  result num
					  local union<str, num>
					  local true
					  union_set %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotUnionMember,
		},
		"union_set_not_union": {
			input: `
					start @0
					  result num
					  local 1
					  local 2
					  union_set %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotUnion,
		},
		"union_set_out_of_bounds": {
			input: `
					start @0
					  result num
					  local union<str, num>
					  local 1
					  union_set %0 %9
					  exit %1
					end
				`,
			expected: shared.ErrRegisterOutOfBounds,
		},
		"union_get_non_member": {
			input: `
					start @0
					  result num
					  local union<str, num>
					  local list<num>
					  union_get %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotUnionMember,
		},
		"union_get_not_union": {
			input: `
					start @0
					  result num
					  local 1
					  local 2
					  union_get %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotUnion,
		},
		"union_is_not_bool": {
			input: `
					start @0
					  result num
					  local union<str, num>
					  local 1
					  local 2
					  union_is %1 %0 %2
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotBool,
		},
		"union_is_not_union": {
			input: `
					start @0
					  result bool
					  local bool
					  local 1
					  local 2
					  union_is %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotUnion,
		},
		"union_is_non_member": {
			input: `
					start @0
					  result bool
					  local bool
					  local union<str, num>
					  local true
					  union_is %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotUnionMember,
		},
		"exit_union_order_mismatch": {
			input: `
					start @0
					  result union<num, str>
					  local union<str, num>
					  exit %0
					end
				`,
			expected: shared.ErrExitKindNotResultKind,
		},
		"list_add_union_member_unwrapped": {
			input: `
					start @0
					  result num
					  local list<union<str, num>>
					  local 1
					  list_new %0
					  list_add %0 %1
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotListKind,
		},
		"record_new_not_record": {
			input: `
					start @0
					  result num
					  local 1
					  record_new %0
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotRecord,
		},
		"record_set_wrong_kind": {
			input: `
					start @0
					  result num
					  local record<point = .x num>
					  local "hi"
					  record_set %0 .x %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotRecordKind,
		},
		"record_get_wrong_kind": {
			input: `
					start @0
					  result num
					  local record<point = .x num>
					  local "hi"
					  record_get %0 %1 .x
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotRecordKind,
		},
		"record_set_value_out_of_bounds": {
			input: `
					start @0
					  result num
					  local record<point = .x num>
					  local 1
					  record_set %0 .x %5
					  exit %1
					end
				`,
			expected: shared.ErrRegisterOutOfBounds,
		},
		"record_get_to_out_of_bounds": {
			input: `
					start @0
					  result num
					  local record<point = .x num>
					  local 1
					  record_get %0 %5 .x
					  exit %1
					end
				`,
			expected: shared.ErrRegisterOutOfBounds,
		},
		"record_set_nested_different_name": {
			input: `
					start @0
					  result num
					  local record<line = .a record<point = .x num>>
					  local record<vec = .x num>
					  record_set %0 .a %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotRecordKind,
		},
		"record_copy_different_name": {
			input: `
					start @0
					  result num
					  local record<point = .x num>
					  local record<vec = .x num>
					  copy %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"record_copy_different_field_name": {
			input: `
					start @0
					  result num
					  local record<point = .x num>
					  local record<point = .y num>
					  copy %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"record_copy_different_field_order": {
			input: `
					start @0
					  result num
					  local record<point = .x num, .y str>
					  local record<point = .y str, .x num>
					  copy %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"exit_record_kind_mismatch": {
			input: `
					start @0
					  result record<point = .x num>
					  local record<vec = .x num>
					  exit %0
					end
				`,
			expected: shared.ErrExitKindNotResultKind,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			l := NewLexer(tc.input)
			program, err := Parse(l)
			require.NoError(t, err)
			program.Preprocess()
			err = program.Validate()
			require.ErrorIs(t, err, tc.expected)
		})
	}
}

func Test_ir_UnionGetWrongMember(t *testing.T) {
	input := `
		start @0
		  result str
		  local union<str, num>
		  local 5
		  local str
		  union_set %0 %1
		  union_get %0 %2
		  exit %2
		end
	`

	l := NewLexer(input)
	program, err := Parse(l)
	require.NoError(t, err)
	program.Preprocess()
	err = program.Validate()
	require.NoError(t, err)
	assert.PanicsWithValue(t, shared.ErrUnionWrongMember, func() { program.Run() })
}

func Test_ir_RecordFieldOutOfBounds(t *testing.T) {
	testCases := map[string]Instruction{
		"record_set_field_too_high": MakeInstructionRecordSet(0, 1, 1),
		"record_set_field_negative": MakeInstructionRecordSet(0, -1, 1),
		"record_get_field_too_high": MakeInstructionRecordGet(0, 1, 1),
		"record_get_field_negative": MakeInstructionRecordGet(0, 1, -1),
	}

	recordKind := MakeKindRecord("point", []KindInfo{{KindType: Kind_Number, FieldName: "x"}})

	for name, instr := range testCases {
		t.Run(name, func(t *testing.T) {
			program := Program{Blocks: []BlockInfo{{
				ResultKind:   MakeKindNumber(),
				Declarations: []Value{MakeValueRecord(recordKind, []any{float64(0)}), MakeValueNumber(1)},
				Instructions: Instructions{instr, MakeInstructionExit(1)},
			}}}
			program.Preprocess()
			err := program.Validate()
			require.ErrorIs(t, err, shared.ErrRecordFieldOutOfBounds)
		})
	}
}

func Test_ir_RecordRunTwice(t *testing.T) {
	input := `
		start @0
		  result record<point = .x num>
		  local record<point = .x num>
		  local 1
		  local 2
		  record_get %0 %1 .x
		  add %1 %1 %2
		  record_set %0 .x %1
		  exit %0
		end
	`

	l := NewLexer(input)
	program, err := Parse(l)
	require.NoError(t, err)
	program.Preprocess()
	err = program.Validate()
	require.NoError(t, err)
	assert.Equal(t, []any{float64(2)}, program.Run())
	assert.Equal(t, []any{float64(2)}, program.Run())
}
