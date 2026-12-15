package ir

import (
	"runtime/debug"
	"strings"
	"testing"

	"github.com/fletcharoo/tarn/go/internal/shared"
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
		"function_local": {
			input: `
					start @0
					  result func<num, bool>
					  local func<num, bool>
					  exit %0
					end
				`,
			expected: nil,
		},
		"function_no_param_local": {
			input: `
					start @0
					  result func<num>
					  local func<num>
					  exit %0
					end
				`,
			expected: nil,
		},
		"function_copy": {
			input: `
					start @0
					  result func<tuple<num, str>, func<num, bool>>
					  local func<tuple<num, str>, func<num, bool>>
					  local func<tuple<num, str>, func<num, bool>>
					  copy %0 %1
					  exit %0
					end
				`,
			expected: nil,
		},
		"param_and_parent_block": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  param num
					  parent @0
					  local 1
					  add %1 %0 %1
					  exit %1
					end
				`,
			expected: float64(1),
		},
		"parent_before_param": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  param num
					  exit %0
					end
				`,
			expected: float64(1),
		},
		"call_function": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local 2
					  local num
					  func_new %0 @1
					  call %2 %0 %1
					  exit %2
					end

					start @1
					  result num
					  param num
					  parent @0
					  local 1
					  add %1 %0 %1
					  exit %1
					end
				`,
			expected: float64(3),
		},
		"call_no_param_function": {
			input: `
					start @0
					  result num
					  local func<num>
					  local num
					  func_new %0 @1
					  call %1 %0
					  exit %1
					end

					start @1
					  result num
					  parent @0
					  local 10
					  exit %0
					end
				`,
			expected: float64(10),
		},
		"call_tuple_param_and_result": {
			input: `
					start @0
					  result tuple<num, num>
					  local func<tuple<num, num>, tuple<num, num>>
					  local tuple<num, num>
					  local tuple<num, num>
					  local 0
					  local 1
					  local 10
					  local 20
					  func_new %0 @1
					  tuple_new %1
					  tuple_set %1 %3 %5
					  tuple_set %1 %4 %6
					  call %2 %0 %1
					  exit %2
					end

					start @1
					  result tuple<num, num>
					  param tuple<num, num>
					  parent @0
					  local num
					  local num
					  local 0
					  local 1
					  local tuple<num, num>
					  tuple_get %0 %1 %3
					  tuple_get %0 %2 %4
					  tuple_new %5
					  tuple_set %5 %3 %2
					  tuple_set %5 %4 %1
					  exit %5
					end
				`,
			expected: []any{float64(20), float64(10)},
		},
		"call_function_as_arg": {
			input: `
					start @0
					  result bool
					  local func<num, bool>
					  local func<tuple<num, func<num, bool>>, bool>
					  local tuple<num, func<num, bool>>
					  local 0
					  local 1
					  local 4
					  local bool
					  func_new %0 @1
					  func_new %1 @2
					  tuple_new %2
					  tuple_set %2 %3 %5
					  tuple_set %2 %4 %0
					  call %6 %1 %2
					  exit %6
					end

					start @1
					  result bool
					  param num
					  parent @0
					  local 10
					  local bool
					  gt %2 %0 %1
					  exit %2
					end

					start @2
					  result bool
					  param tuple<num, func<num, bool>>
					  parent @0
					  local num
					  local func<num, bool>
					  local 0
					  local 1
					  local bool
					  tuple_get %0 %1 %3
					  tuple_get %0 %2 %4
					  call %5 %2 %1
					  not %5 %5
					  exit %5
					end
				`,
			expected: true,
		},
		"call_function_returns_function": {
			input: `
					start @0
					  result num
					  local func<func<num, num>>
					  local func<num, num>
					  local 5
					  local num
					  func_new %0 @1
					  call %1 %0
					  call %3 %1 %2
					  exit %3
					end

					start @1
					  result func<num, num>
					  parent @0
					  local func<num, num>
					  func_new %0 @2
					  exit %0
					end

					start @2
					  result num
					  param num
					  parent @1
					  local 10
					  add %1 %0 %1
					  exit %1
					end
				`,
			expected: float64(15),
		},
		"call_twice_fresh_registers": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local 5
					  local num
					  local num
					  func_new %0 @1
					  call %2 %0 %1
					  call %3 %0 %1
					  add %2 %2 %3
					  exit %2
					end

					start @1
					  result num
					  param num
					  parent @0
					  local 0
					  add %1 %1 %0
					  exit %1
					end
				`,
			expected: float64(10),
		},
		"call_arg_copied": {
			input: `
					start @0
					  result list<num>
					  local func<list<num>, list<num>>
					  local list<num>
					  local list<num>
					  local 1
					  func_new %0 @1
					  list_new %1
					  list_add %1 %3
					  call %2 %0 %1
					  exit %1
					end

					start @1
					  result list<num>
					  param list<num>
					  parent @0
					  local 2
					  list_add %0 %1
					  exit %0
					end
				`,
			expected: []any{float64(1)},
		},
		"call_result_copied": {
			input: `
					start @0
					  result list<num>
					  local func<list<num>, list<num>>
					  local list<num>
					  local list<num>
					  local 1
					  local 2
					  func_new %0 @1
					  list_new %1
					  list_add %1 %3
					  call %2 %0 %1
					  list_add %2 %4
					  exit %2
					end

					start @1
					  result list<num>
					  param list<num>
					  parent @0
					  exit %0
					end
				`,
			expected: []any{float64(1), float64(2)},
		},
		"outer_get": {
			input: `
					start @0
					  result num
					  local 5
					  local func<num, num>
					  local 2
					  local num
					  func_new %1 @1
					  call %3 %1 %2
					  exit %3
					end

					start @1
					  result num
					  param num
					  parent @0
					  local num
					  outer_get %1 1 %0
					  add %1 %1 %0
					  exit %1
					end
				`,
			expected: float64(7),
		},
		"outer_set_visible_in_parent": {
			input: `
					start @0
					  result num
					  local 5
					  local func<num, num>
					  local 2
					  local num
					  func_new %1 @1
					  call %3 %1 %2
					  exit %0
					end

					start @1
					  result num
					  param num
					  parent @0
					  local num
					  outer_get %1 1 %0
					  add %1 %1 %0
					  outer_set 1 %0 %1
					  exit %1
					end
				`,
			expected: float64(7),
		},
		"outer_get_depth_2": {
			input: `
					start @0
					  result num
					  local 100
					  local func<num>
					  local num
					  func_new %1 @1
					  call %2 %1
					  exit %2
					end

					start @1
					  result num
					  parent @0
					  local func<num>
					  local num
					  func_new %0 @2
					  call %1 %0
					  exit %1
					end

					start @2
					  result num
					  parent @1
					  local num
					  outer_get %0 2 %0
					  exit %0
					end
				`,
			expected: float64(100),
		},
		"outer_set_depth_2": {
			input: `
					start @0
					  result num
					  local 100
					  local func<num>
					  local num
					  func_new %1 @1
					  call %2 %1
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  local func<num>
					  local num
					  func_new %0 @2
					  call %1 %0
					  exit %1
					end

					start @2
					  result num
					  parent @1
					  local 7
					  outer_set 2 %0 %0
					  exit %0
					end
				`,
			expected: float64(7),
		},
		"outer_get_recursion": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local 5
					  local num
					  func_new %0 @1
					  call %2 %0 %1
					  exit %2
					end

					start @1
					  result num
					  param num
					  parent @0
					  local 1
					  local bool
					  local num
					  local func<num, num>
					  local num
					  lte %2 %0 %1
					  jif %2 :base :recurse
					  :base
					  copy %3 %1
					  jmp :done
					  :recurse
					  sub %5 %0 %1
					  outer_get %4 1 %0
					  call %3 %4 %5
					  mul %3 %3 %0
					  :done
					  exit %3
					end
				`,
			expected: float64(120),
		},
		"closure_keeps_env": {
			input: `
					start @0
					  result num
					  local func<num, func<num, num>>
					  local func<num, num>
					  local 10
					  local 5
					  local num
					  func_new %0 @1
					  call %1 %0 %2
					  call %4 %1 %3
					  exit %4
					end

					start @1
					  result func<num, num>
					  param num
					  parent @0
					  local func<num, num>
					  func_new %1 @2
					  exit %1
					end

					start @2
					  result num
					  param num
					  parent @1
					  local num
					  outer_get %1 1 %0
					  add %1 %1 %0
					  exit %1
					end
				`,
			expected: float64(15),
		},
		"closures_have_separate_envs": {
			input: `
					start @0
					  result num
					  local func<num, func<num, num>>
					  local func<num, num>
					  local func<num, num>
					  local 10
					  local 20
					  local 1
					  local num
					  local num
					  func_new %0 @1
					  call %1 %0 %3
					  call %2 %0 %4
					  call %6 %1 %5
					  call %7 %2 %5
					  add %6 %6 %7
					  exit %6
					end

					start @1
					  result func<num, num>
					  param num
					  parent @0
					  local func<num, num>
					  func_new %1 @2
					  exit %1
					end

					start @2
					  result num
					  param num
					  parent @1
					  local num
					  outer_get %1 1 %0
					  add %1 %1 %0
					  exit %1
					end
				`,
			expected: float64(32),
		},
		"closure_mutates_env_across_calls": {
			input: `
					start @0
					  result num
					  local func<func<num>>
					  local func<num>
					  local num
					  func_new %0 @1
					  call %1 %0
					  call %2 %1
					  call %2 %1
					  call %2 %1
					  exit %2
					end

					start @1
					  result func<num>
					  parent @0
					  local 0
					  local func<num>
					  func_new %1 @2
					  exit %1
					end

					start @2
					  result num
					  parent @1
					  local num
					  local 1
					  outer_get %0 1 %0
					  add %0 %0 %1
					  outer_set 1 %0 %0
					  exit %0
					end
				`,
			expected: float64(3),
		},
		"outer_get_copies_value": {
			input: `
					start @0
					  result list<num>
					  local list<num>
					  local func<num>
					  local num
					  local 1
					  list_new %0
					  list_add %0 %3
					  func_new %1 @1
					  call %2 %1
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  local list<num>
					  local 2
					  outer_get %0 1 %0
					  list_add %0 %1
					  exit %1
					end
				`,
			expected: []any{float64(1)},
		},
		"tail_call_from_entry_block": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local 2
					  func_new %0 @1
					  tail_call %0 %1
					end

					start @1
					  result num
					  param num
					  parent @0
					  local 1
					  add %1 %0 %1
					  exit %1
					end
				`,
			expected: float64(3),
		},
		"tail_call_function": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local 2
					  local num
					  func_new %0 @1
					  call %2 %0 %1
					  exit %2
					end

					start @1
					  result num
					  param num
					  parent @0
					  local func<num, num>
					  local 10
					  local num
					  func_new %1 @2
					  add %3 %0 %2
					  tail_call %1 %3
					end

					start @2
					  result num
					  param num
					  parent @1
					  local 1
					  add %1 %0 %1
					  exit %1
					end
				`,
			expected: float64(13),
		},
		"tail_call_no_param_function": {
			input: `
					start @0
					  result num
					  local func<num>
					  local num
					  func_new %0 @1
					  call %1 %0
					  exit %1
					end

					start @1
					  result num
					  parent @0
					  local func<num>
					  func_new %0 @2
					  tail_call %0
					end

					start @2
					  result num
					  parent @1
					  local 10
					  exit %0
					end
				`,
			expected: float64(10),
		},
		"tail_call_recursion": {
			input: `
					start @0
					  result str
					  local func<num, str>
					  local 10000
					  local str
					  func_new %0 @1
					  call %2 %0 %1
					  exit %2
					end

					start @1
					  result str
					  param num
					  parent @0
					  local 0
					  local bool
					  local "done"
					  local 1
					  local num
					  local func<num, str>
					  lte %2 %0 %1
					  jif %2 :base :recurse
					  :base
					  exit %3
					  :recurse
					  sub %5 %0 %4
					  outer_get %6 1 %0
					  tail_call %6 %5
					end
				`,
			expected: "done",
		},
		"tail_call_tuple_param": {
			input: `
					start @0
					  result num
					  local func<tuple<num, num>, num>
					  local tuple<num, num>
					  local 0
					  local 1
					  local 100
					  local num
					  func_new %0 @1
					  tuple_new %1
					  tuple_set %1 %2 %4
					  tuple_set %1 %3 %2
					  call %5 %0 %1
					  exit %5
					end

					start @1
					  result num
					  param tuple<num, num>
					  parent @0
					  local num
					  local num
					  local 0
					  local 1
					  local bool
					  local tuple<num, num>
					  local func<tuple<num, num>, num>
					  tuple_get %0 %1 %3
					  tuple_get %0 %2 %4
					  lte %5 %1 %3
					  jif %5 :base :recurse
					  :base
					  exit %2
					  :recurse
					  add %2 %2 %1
					  sub %1 %1 %4
					  tuple_new %6
					  tuple_set %6 %3 %1
					  tuple_set %6 %4 %2
					  outer_get %7 1 %0
					  tail_call %7 %6
					end
				`,
			expected: float64(5050),
		},
		"tail_call_mutual_recursion": {
			input: `
					start @0
					  result bool
					  local func<num, bool>
					  local func<num, bool>
					  local 10001
					  local bool
					  func_new %0 @1
					  func_new %1 @2
					  call %3 %0 %2
					  exit %3
					end

					start @1
					  result bool
					  param num
					  parent @0
					  local 0
					  local 1
					  local bool
					  local true
					  local num
					  local func<num, bool>
					  eq %3 %0 %1
					  jif %3 :base :recurse
					  :base
					  exit %4
					  :recurse
					  sub %5 %0 %2
					  outer_get %6 1 %1
					  tail_call %6 %5
					end

					start @2
					  result bool
					  param num
					  parent @0
					  local 0
					  local 1
					  local bool
					  local false
					  local num
					  local func<num, bool>
					  eq %3 %0 %1
					  jif %3 :base :recurse
					  :base
					  exit %4
					  :recurse
					  sub %5 %0 %2
					  outer_get %6 1 %0
					  tail_call %6 %5
					end
				`,
			expected: false,
		},
		"tail_call_closure_env": {
			input: `
					start @0
					  result num
					  local 100
					  local func<num>
					  local func<num>
					  local num
					  func_new %1 @1
					  func_new %2 @2
					  call %3 %1
					  exit %3
					end

					start @1
					  result num
					  parent @0
					  local 7
					  local func<num>
					  outer_get %1 1 %2
					  tail_call %1
					end

					start @2
					  result num
					  parent @0
					  local num
					  outer_get %0 1 %0
					  exit %0
					end
				`,
			expected: float64(100),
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
		"str_get_ascii": {
			input: `
					start @0
					  result str
					  local "hello"
					  local str
					  local 1
					  str_get %0 %1 %2
					  exit %1
					end
				`,
			expected: "e",
		},
		"str_get_first": {
			input: `
					start @0
					  result str
					  local "hello"
					  local str
					  local 0
					  str_get %0 %1 %2
					  exit %1
					end
				`,
			expected: "h",
		},
		"str_get_last": {
			input: `
					start @0
					  result str
					  local "hello"
					  local str
					  local 4
					  str_get %0 %1 %2
					  exit %1
					end
				`,
			expected: "o",
		},
		"str_get_multibyte": {
			input: `
					start @0
					  result str
					  local "héllo"
					  local str
					  local 1
					  str_get %0 %1 %2
					  exit %1
					end
				`,
			expected: "é",
		},
		"str_get_after_multibyte": {
			input: `
					start @0
					  result str
					  local "héllo"
					  local str
					  local 2
					  str_get %0 %1 %2
					  exit %1
					end
				`,
			expected: "l",
		},
		"str_get_emoji": {
			input: `
					start @0
					  result str
					  local "a👍b"
					  local str
					  local 1
					  str_get %0 %1 %2
					  exit %1
					end
				`,
			expected: "👍",
		},
		"str_set_ascii": {
			input: `
					start @0
					  result str
					  local "cat"
					  local 0
					  local "b"
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: "bat",
		},
		"str_set_multibyte_value": {
			input: `
					start @0
					  result str
					  local "cat"
					  local 1
					  local "é"
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: "cét",
		},
		"str_set_replace_multibyte": {
			input: `
					start @0
					  result str
					  local "héllo"
					  local 1
					  local "e"
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: "hello",
		},
		"str_set_emoji": {
			input: `
					start @0
					  result str
					  local "a👍b"
					  local 2
					  local "🎉"
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: "a👍🎉",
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
		"list_slice_middle": {
			input: `
					start @0
					  result list<num>
					  local list<num>
					  local 1
					  local 2
					  local 3
					  local 1
					  local 2
					  list_new %0
					  list_add %0 %1
					  list_add %0 %2
					  list_add %0 %3
					  list_slice %0 %4 %5
					  exit %0
					end
				`,
			expected: []any{float64(2), float64(3)},
		},
		"list_slice_full": {
			input: `
					start @0
					  result list<num>
					  local list<num>
					  local 1
					  local 2
					  local 0
					  local 1
					  list_new %0
					  list_add %0 %1
					  list_add %0 %2
					  list_slice %0 %3 %4
					  exit %0
					end
				`,
			expected: []any{float64(1), float64(2)},
		},
		"list_slice_empty": {
			input: `
					start @0
					  result list<num>
					  local list<num>
					  local 1
					  local 1
					  local 0
					  list_new %0
					  list_add %0 %1
					  list_slice %0 %2 %3
					  exit %0
					end
				`,
			expected: []any{},
		},
		"str_slice_middle": {
			input: `
					start @0
					  result str
					  local "hello"
					  local 1
					  local 3
					  str_slice %0 %1 %2
					  exit %0
					end
				`,
			expected: "ell",
		},
		"str_slice_code_points": {
			input: `
					start @0
					  result str
					  local "a👍é🎉"
					  local 1
					  local 2
					  str_slice %0 %1 %2
					  exit %0
					end
				`,
			expected: "👍é",
		},
		"str_slice_empty": {
			input: `
					start @0
					  result str
					  local "abc"
					  local 3
					  local 2
					  str_slice %0 %1 %2
					  exit %0
					end
				`,
			expected: "",
		},
		"none_exit": {
			input: `
					start @0
					  result none
					  local none
					  exit %0
					end
				`,
			expected: shared.NoneValue{},
		},
		"none_to_str": {
			input: `
					start @0
					  result str
					  local none
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "none",
		},
		"none_union_set_exit": {
			input: `
					start @0
					  result union<none, num>
					  local union<none, num>
					  local none
					  union_set %0 %1
					  exit %0
					end
				`,
			expected: shared.UnionValue{Tag: 0, Value: shared.NoneValue{}},
		},
		"none_union_to_str": {
			input: `
					start @0
					  result str
					  local union<none, num>
					  local none
					  local str
					  union_set %0 %1
					  to_str %2 %0
					  exit %2
					end
				`,
			expected: "none",
		},
		"none_eq": {
			input: `
					start @0
					  result bool
					  local none
					  local none
					  local bool
					  eq %2 %0 %1
					  exit %2
					end
				`,
			expected: true,
		},
		"none_neq": {
			input: `
					start @0
					  result bool
					  local none
					  local none
					  local bool
					  neq %2 %0 %1
					  exit %2
					end
				`,
			expected: false,
		},
		"none_list": {
			input: `
					start @0
					  result list<none>
					  local list<none>
					  local none
					  list_new %0
					  list_add %0 %1
					  exit %0
					end
				`,
			expected: []any{shared.NoneValue{}},
		},
		"none_map_value": {
			input: `
					start @0
					  result bool
					  local map<str, none>
					  local "a"
					  local none
					  local bool
					  map_new %0
					  map_set %0 %1 %2
					  map_has %3 %0 %1
					  exit %3
					end
				`,
			expected: true,
		},
		"none_map_key": {
			input: `
					start @0
					  result num
					  local map<none, num>
					  local none
					  local 7
					  local num
					  map_new %0
					  map_set %0 %1 %2
					  map_get %0 %3 %1
					  exit %3
					end
				`,
			expected: float64(7),
		},
		"len_list": {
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
					  len %3 %0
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
		"multiple_exits": {
			input: `
					start @0
					  result str
					  local 5
					  local 3
					  local bool
					  local "big"
					  local "small"
					  gt %2 %0 %1
					  jif %2 :big :small
					  :big
					  exit %3
					  :small
					  exit %4
					end
				`,
			expected: "big",
		},
		"multiple_exits_other_branch": {
			input: `
					start @0
					  result str
					  local 2
					  local 3
					  local bool
					  local "big"
					  local "small"
					  gt %2 %0 %1
					  jif %2 :big :small
					  :big
					  exit %3
					  :small
					  exit %4
					end
				`,
			expected: "small",
		},
		"ends_with_jump": {
			input: `
					start @0
					  result num
					  local 0
					  local 1
					  local 3
					  local bool
					  :loop
					  add %0 %0 %1
					  gte %3 %0 %2
					  jif %3 :done :next
					  :done
					  exit %0
					  :next
					  jmp :loop
					end
				`,
			expected: float64(3),
		},
		"ends_with_jif": {
			input: `
					start @0
					  result str
					  local 1
					  local 2
					  local bool
					  local "less"
					  local "not less"
					  jmp :check
					  :less
					  exit %3
					  :notless
					  exit %4
					  :check
					  lt %2 %0 %1
					  jif %2 :less :notless
					end
				`,
			expected: "less",
		},
		"unreachable_not_reached": {
			input: `
					start @0
					  result str
					  local true
					  local "yes"
					  local "no"
					  jif %0 :yes :no
					  :yes
					  exit %1
					  :no
					  exit %2
					  unreachable
					end
				`,
			expected: "yes",
		},
		"rem_positive": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 3
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  add %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "1",
		},
		"rem_negative_dividend": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 3
					  local num
					  local num
					  local num
					  local str
					  sub %4 %0 %2
					  add %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "-1",
		},
		"rem_negative_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 3
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  sub %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "1",
		},
		"rem_both_negative": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 3
					  local num
					  local num
					  local num
					  local str
					  sub %4 %0 %2
					  sub %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "-1",
		},
		"rem_fraction": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 5.5
					  local 2
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  add %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "1.5",
		},
		"rem_zero_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 0
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  add %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "nan",
		},
		"rem_zero_result": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 6
					  local 3
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  add %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "0",
		},
		"rem_zero_result_negative_dividend": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 6
					  local 3
					  local num
					  local num
					  local num
					  local str
					  sub %4 %0 %2
					  add %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "-0",
		},
		"rem_inf_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local num
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  div %3 %1 %0
					  add %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "7",
		},
		"rem_inf_dividend": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local num
					  local 3
					  local num
					  local num
					  local num
					  local str
					  div %2 %1 %0
					  add %4 %0 %2
					  add %5 %0 %3
					  rem %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "nan",
		},
		"mod_positive": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 3
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  add %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "1",
		},
		"mod_negative_dividend": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 3
					  local num
					  local num
					  local num
					  local str
					  sub %4 %0 %2
					  add %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "2",
		},
		"mod_negative_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 3
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  sub %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "-2",
		},
		"mod_both_negative": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 3
					  local num
					  local num
					  local num
					  local str
					  sub %4 %0 %2
					  sub %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "-1",
		},
		"mod_fraction": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 5.5
					  local 2
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  add %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "1.5",
		},
		"mod_negative_fraction": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 5.5
					  local 2
					  local num
					  local num
					  local num
					  local str
					  sub %4 %0 %2
					  add %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "0.5",
		},
		"mod_zero_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local 0
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  add %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "nan",
		},
		"mod_zero_result_negative_dividend": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 6
					  local 3
					  local num
					  local num
					  local num
					  local str
					  sub %4 %0 %2
					  add %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "0",
		},
		"mod_zero_result_negative_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 6
					  local 3
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  sub %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "-0",
		},
		"mod_inf_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 7
					  local num
					  local num
					  local num
					  local num
					  local str
					  add %4 %0 %2
					  div %3 %1 %0
					  add %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "7",
		},
		"mod_negative_dividend_inf_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 1
					  local 1
					  local num
					  local num
					  local num
					  local num
					  local str
					  sub %4 %0 %2
					  div %3 %1 %0
					  add %5 %0 %3
					  mod %6 %4 %5
					  to_str %7 %6
					  exit %7
					end
				`,
			expected: "inf",
		},
		"idiv_positive": {
			input: `
					start @0
					  result str
					  local 0
					  local 7
					  local 2
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  add %4 %0 %2
					  idiv %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "3",
		},
		"idiv_negative_dividend": {
			input: `
					start @0
					  result str
					  local 0
					  local 7
					  local 2
					  local num
					  local num
					  local num
					  local str
					  sub %3 %0 %1
					  add %4 %0 %2
					  idiv %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "-4",
		},
		"idiv_negative_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 7
					  local 2
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  sub %4 %0 %2
					  idiv %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "-4",
		},
		"idiv_both_negative": {
			input: `
					start @0
					  result str
					  local 0
					  local 7
					  local 2
					  local num
					  local num
					  local num
					  local str
					  sub %3 %0 %1
					  sub %4 %0 %2
					  idiv %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "3",
		},
		"idiv_fractional": {
			input: `
					start @0
					  result str
					  local 0
					  local 7.5
					  local 2
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  add %4 %0 %2
					  idiv %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "3",
		},
		"idiv_zero_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 7
					  local 0
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  add %4 %0 %2
					  idiv %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "inf",
		},
		"idiv_negative_dividend_zero_divisor": {
			input: `
					start @0
					  result str
					  local 0
					  local 7
					  local 0
					  local num
					  local num
					  local num
					  local str
					  sub %3 %0 %1
					  add %4 %0 %2
					  idiv %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "-inf",
		},
		"idiv_zero_by_zero": {
			input: `
					start @0
					  result str
					  local 0
					  local 0
					  local 0
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  add %4 %0 %2
					  idiv %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "nan",
		},
		"idiv_negative_zero_result": {
			input: `
					start @0
					  result str
					  local 0
					  local 0
					  local 3
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  sub %4 %0 %2
					  idiv %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "-0",
		},
		"pow_integer": {
			input: `
					start @0
					  result str
					  local 0
					  local 2
					  local 10
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  add %4 %0 %2
					  pow %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "1024",
		},
		"pow_negative_exponent": {
			input: `
					start @0
					  result str
					  local 0
					  local 2
					  local 1
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  sub %4 %0 %2
					  pow %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "0.5",
		},
		"pow_half": {
			input: `
					start @0
					  result str
					  local 0
					  local 9
					  local 0.5
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  add %4 %0 %2
					  pow %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "3",
		},
		"pow_fractional": {
			input: `
					start @0
					  result str
					  local 0
					  local 2
					  local 1.5
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  add %4 %0 %2
					  pow %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "2.82842712474619",
		},
		"pow_negative_base_odd": {
			input: `
					start @0
					  result str
					  local 0
					  local 2
					  local 3
					  local num
					  local num
					  local num
					  local str
					  sub %3 %0 %1
					  add %4 %0 %2
					  pow %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "-8",
		},
		"pow_negative_base_fractional": {
			input: `
					start @0
					  result str
					  local 0
					  local 8
					  local 1.5
					  local num
					  local num
					  local num
					  local str
					  sub %3 %0 %1
					  add %4 %0 %2
					  pow %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "nan",
		},
		"pow_zero_negative_exponent": {
			input: `
					start @0
					  result str
					  local 0
					  local 0
					  local 1
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  sub %4 %0 %2
					  pow %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "inf",
		},
		"pow_overflow": {
			input: `
					start @0
					  result str
					  local 0
					  local 10
					  local 400
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  add %4 %0 %2
					  pow %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "inf",
		},
		"pow_underflow": {
			input: `
					start @0
					  result str
					  local 0
					  local 10
					  local 400
					  local num
					  local num
					  local num
					  local str
					  add %3 %0 %1
					  sub %4 %0 %2
					  pow %5 %3 %4
					  to_str %6 %5
					  exit %6
					end
				`,
			expected: "0",
		},
		"to_num_valid": {
			input: `
					start @0
					  result union<num, err>
					  local "3.5"
					  local union<num, err>
					  to_num %1 %0 3
					  exit %1
					end
				`,
			expected: shared.UnionValue{Tag: 0, Value: float64(3.5)},
		},
		"to_num_valid_error_first": {
			input: `
					start @0
					  result union<err, num>
					  local "-0.25"
					  local union<err, num>
					  to_num %1 %0 3
					  exit %1
					end
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(-0.25)},
		},
		"to_num_whole_number": {
			input: `
					start @0
					  result union<num, err>
					  local "42"
					  local union<num, err>
					  to_num %1 %0 3
					  exit %1
					end
				`,
			expected: shared.UnionValue{Tag: 0, Value: float64(42)},
		},
		"to_num_invalid": {
			input: `
					start @0
					  result union<num, err>
					  local "abc"
					  local union<num, err>
					  to_num %1 %0 3
					  exit %1
					end
				`,
			expected: shared.UnionValue{Tag: 1, Value: []any{[]any{3, "invalid number", []any{"abc"}}}},
		},
		"to_num_invalid_error_first": {
			input: `
					start @0
					  result union<err, num>
					  local "abc"
					  local union<err, num>
					  to_num %1 %0 3
					  exit %1
					end
				`,
			expected: shared.UnionValue{Tag: 0, Value: []any{[]any{3, "invalid number", []any{"abc"}}}},
		},
		"to_num_invalid_renders": {
			input: `
					start @0
					  result str
					  local "1e5"
					  local union<num, err>
					  local str
					  to_num %1 %0 3
					  to_str %2 %1
					  exit %2
					end
				`,
			expected: "invalid number: 1e5",
		},
		"to_num_nan": {
			input: `
					start @0
					  result str
					  local "nan"
					  local union<num, err>
					  local str
					  to_num %1 %0 3
					  to_str %2 %1
					  exit %2
					end
				`,
			expected: "nan",
		},
		"to_num_inf": {
			input: `
					start @0
					  result str
					  local "inf"
					  local union<num, err>
					  local str
					  to_num %1 %0 3
					  to_str %2 %1
					  exit %2
					end
				`,
			expected: "inf",
		},
		"to_num_negative_inf": {
			input: `
					start @0
					  result str
					  local "-inf"
					  local union<num, err>
					  local str
					  to_num %1 %0 3
					  to_str %2 %1
					  exit %2
					end
				`,
			expected: "-inf",
		},
		"to_num_negative_zero": {
			input: `
					start @0
					  result str
					  local "-0"
					  local union<num, err>
					  local str
					  to_num %1 %0 3
					  to_str %2 %1
					  exit %2
					end
				`,
			expected: "-0",
		},
		"to_num_out_of_range": {
			input: `
					start @0
					  result str
					  local "1` + strings.Repeat("0", 400) + `"
					  local union<num, err>
					  local str
					  to_num %1 %0 3
					  to_str %2 %1
					  exit %2
					end
				`,
			expected: "invalid number: 1" + strings.Repeat("0", 400),
		},
		"to_str_str": {
			input: `
					start @0
					  result str
					  local "hi"
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "hi",
		},
		"to_str_whole_number": {
			input: `
					start @0
					  result str
					  local 10
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "10",
		},
		"to_str_fractional_number": {
			input: `
					start @0
					  result str
					  local 3.14
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "3.14",
		},
		"to_str_negative_number": {
			input: `
					start @0
					  result str
					  local 0
					  local 0.5
					  local num
					  local str
					  sub %2 %0 %1
					  to_str %3 %2
					  exit %3
					end
				`,
			expected: "-0.5",
		},
		"to_str_large_number_no_exponent": {
			input: `
					start @0
					  result str
					  local 1000000000000000000000
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "1000000000000000000000",
		},
		"to_str_nan": {
			input: `
					start @0
					  result str
					  local 0
					  local num
					  local str
					  div %1 %0 %0
					  to_str %2 %1
					  exit %2
					end
				`,
			expected: "nan",
		},
		"to_str_inf": {
			input: `
					start @0
					  result str
					  local 1
					  local 0
					  local num
					  local str
					  div %2 %0 %1
					  to_str %3 %2
					  exit %3
					end
				`,
			expected: "inf",
		},
		"to_str_negative_inf": {
			input: `
					start @0
					  result str
					  local 1
					  local 0
					  local num
					  local str
					  sub %2 %1 %0
					  div %2 %2 %1
					  to_str %3 %2
					  exit %3
					end
				`,
			expected: "-inf",
		},
		"to_str_bool": {
			input: `
					start @0
					  result str
					  local true
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "true",
		},
		"to_str_list_of_str": {
			input: `
					start @0
					  result str
					  local list<str>
					  local "a"
					  local "b"
					  local str
					  list_new %0
					  list_add %0 %1
					  list_add %0 %2
					  to_str %3 %0
					  exit %3
					end
				`,
			expected: `{"a", "b"}`,
		},
		"to_str_empty_list": {
			input: `
					start @0
					  result str
					  local list<num>
					  local str
					  list_new %0
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "{}",
		},
		"to_str_nested_list": {
			input: `
					start @0
					  result str
					  local list<list<num>>
					  local list<num>
					  local 1
					  local 2
					  local str
					  list_new %0
					  list_new %1
					  list_add %1 %2
					  list_add %1 %3
					  list_add %0 %1
					  list_new %1
					  list_add %0 %1
					  to_str %4 %0
					  exit %4
					end
				`,
			expected: "{{1, 2}, {}}",
		},
		"to_str_tuple": {
			input: `
					start @0
					  result str
					  local tuple<num, str>
					  local 0
					  local 1
					  local 0.5
					  local "a"
					  local str
					  tuple_new %0
					  tuple_set %0 %1 %3
					  tuple_set %0 %2 %4
					  to_str %5 %0
					  exit %5
					end
				`,
			expected: `(0.5, "a")`,
		},
		"to_str_record": {
			input: `
					start @0
					  result str
					  local record<person = .name str, .age num>
					  local "Ada"
					  local 36
					  local str
					  record_new %0
					  record_set %0 .name %1
					  record_set %0 .age %2
					  to_str %3 %0
					  exit %3
					end
				`,
			expected: `person{name="Ada", age=36}`,
		},
		"to_str_union_str_raw": {
			input: `
					start @0
					  result str
					  local union<str, num>
					  local "hi"
					  local str
					  union_set %0 %1
					  to_str %2 %0
					  exit %2
					end
				`,
			expected: "hi",
		},
		"to_str_list_of_union": {
			input: `
					start @0
					  result str
					  local list<union<str, num>>
					  local union<str, num>
					  local "a"
					  local 1
					  local str
					  list_new %0
					  union_set %1 %2
					  list_add %0 %1
					  union_set %1 %3
					  list_add %0 %1
					  to_str %4 %0
					  exit %4
					end
				`,
			expected: `{"a", 1}`,
		},
		"to_str_function": {
			input: `
					start @0
					  result str
					  local func<num>
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "function",
		},
		"len_str": {
			input: `
					start @0
					  result num
					  local "hello"
					  local num
					  len %1 %0
					  exit %1
					end
				`,
			expected: float64(5),
		},
		"len_str_empty": {
			input: `
					start @0
					  result num
					  local ""
					  local num
					  len %1 %0
					  exit %1
					end
				`,
			expected: float64(0),
		},
		"len_str_multibyte": {
			input: `
					start @0
					  result num
					  local "héllo"
					  local num
					  len %1 %0
					  exit %1
					end
				`,
			expected: float64(5),
		},
		"len_str_emoji_modifier": {
			input: `
					start @0
					  result num
					  local "👍🏽"
					  local num
					  len %1 %0
					  exit %1
					end
				`,
			expected: float64(2),
		},
		"len_list_empty": {
			input: `
					start @0
					  result num
					  local list<num>
					  local num
					  list_new %0
					  len %1 %0
					  exit %1
					end
				`,
			expected: float64(0),
		},
		"len_tuple": {
			input: `
					start @0
					  result num
					  local tuple<num, str, bool>
					  local num
					  tuple_new %0
					  len %1 %0
					  exit %1
					end
				`,
			expected: float64(3),
		},
		"len_record": {
			input: `
					start @0
					  result num
					  local record<point = .x num, .y num>
					  local num
					  record_new %0
					  len %1 %0
					  exit %1
					end
				`,
			expected: float64(2),
		},
		"panic_branch_not_taken": {
			input: `
					start @0
					  result str
					  local false
					  local "boom"
					  local "ok"
					  jif %0 :fail :pass
					  :fail
					  panic %1
					  :pass
					  exit %2
					end
				`,
			expected: "ok",
		},
		"err_new": {
			input: `
					start @0
					  result err
					  local "failed to open file"
					  local err
					  err_new %1 %0 0
					  exit %1
					end
				`,
			expected: []any{[]any{0, "failed to open file", []any{}}},
		},
		"err_new_max_id": {
			input: `
					start @0
					  result err
					  local "failed to open file"
					  local err
					  err_new %1 %0 9223372036854775807
					  exit %1
					end
				`,
			expected: []any{[]any{9223372036854775807, "failed to open file", []any{}}},
		},
		"err_concat_str": {
			input: `
					start @0
					  result err
					  local "failed to open file"
					  local "filename"
					  local err
					  err_new %2 %0 0
					  err_concat %2 %2 %1
					  exit %2
					end
				`,
			expected: []any{[]any{0, "failed to open file", []any{"filename"}}},
		},
		"err_concat_err": {
			input: `
					start @0
					  result err
					  local "failed to open file"
					  local "failed to read file"
					  local err
					  local err
					  local err
					  err_new %2 %0 0
					  err_new %3 %1 1
					  err_concat %4 %2 %3
					  exit %4
					end
				`,
			expected: []any{
				[]any{0, "failed to open file", []any{}},
				[]any{1, "failed to read file", []any{}},
			},
		},
		"err_concat_str_after_err_adds_to_last_entry": {
			input: `
					start @0
					  result err
					  local "failed to open file"
					  local "failed to read file"
					  local "x"
					  local err
					  local err
					  err_new %3 %0 0
					  err_new %4 %1 1
					  err_concat %3 %3 %4
					  err_concat %3 %3 %2
					  exit %3
					end
				`,
			expected: []any{
				[]any{0, "failed to open file", []any{}},
				[]any{1, "failed to read file", []any{"x"}},
			},
		},
		"err_concat_keeps_left_source": {
			input: `
					start @0
					  result str
					  local "failed to open file"
					  local "filename"
					  local err
					  local err
					  local str
					  err_new %2 %0 0
					  err_concat %3 %2 %1
					  to_str %4 %2
					  exit %4
					end
				`,
			expected: "failed to open file",
		},
		"err_concat_keeps_right_source": {
			input: `
					start @0
					  result str
					  local "failed to open file"
					  local "failed to read file"
					  local "x"
					  local err
					  local err
					  local err
					  local str
					  err_new %3 %0 0
					  err_new %4 %1 1
					  err_concat %5 %3 %4
					  err_concat %5 %5 %2
					  to_str %6 %4
					  exit %6
					end
				`,
			expected: "failed to read file",
		},
		"err_example_to_str": {
			input: `
					start @0
					  result str
					  local "failed to open file"
					  local "failed to read file"
					  local "filename"
					  local err
					  local err
					  local str
					  err_new %3 %0 0
					  err_concat %3 %3 %2
					  err_new %4 %1 1
					  err_concat %3 %3 %4
					  to_str %5 %3
					  exit %5
					end
				`,
			expected: "failed to open file: filename; failed to read file",
		},
		"to_str_err_no_parts": {
			input: `
					start @0
					  result str
					  local "failed to open file"
					  local err
					  local str
					  err_new %1 %0 0
					  to_str %2 %1
					  exit %2
					end
				`,
			expected: "failed to open file",
		},
		"to_str_err_many_parts": {
			input: `
					start @0
					  result str
					  local "failed to open file"
					  local "a"
					  local "b"
					  local err
					  local str
					  err_new %3 %0 0
					  err_concat %3 %3 %1
					  err_concat %3 %3 %2
					  to_str %4 %3
					  exit %4
					end
				`,
			expected: "failed to open file: a, b",
		},
		"to_str_err_many_entries_with_parts": {
			input: `
					start @0
					  result str
					  local "m1"
					  local "m2"
					  local "m3"
					  local "p1"
					  local "p2"
					  local err
					  local err
					  local err
					  local str
					  err_new %5 %0 0
					  err_concat %5 %5 %3
					  err_concat %5 %5 %4
					  err_new %6 %1 1
					  err_new %7 %2 2
					  err_concat %5 %5 %6
					  err_concat %5 %5 %7
					  err_concat %5 %5 %3
					  err_concat %5 %5 %4
					  to_str %8 %5
					  exit %8
					end
				`,
			expected: "m1: p1, p2; m2; m3: p1, p2",
		},
		"to_str_err_in_list": {
			input: `
					start @0
					  result str
					  local "failed to open file"
					  local "a"
					  local err
					  local list<err>
					  local str
					  err_new %2 %0 0
					  err_concat %2 %2 %1
					  list_new %3
					  list_add %3 %2
					  to_str %4 %3
					  exit %4
					end
				`,
			expected: "{failed to open file: a}",
		},
		"err_is_true": {
			input: `
					start @0
					  result bool
					  local "failed to open file"
					  local "failed to read file"
					  local err
					  local err
					  local bool
					  err_new %2 %0 0
					  err_new %3 %1 1
					  err_concat %2 %2 %3
					  err_is %4 %2 %3
					  exit %4
					end
				`,
			expected: true,
		},
		"err_is_symmetric": {
			input: `
					start @0
					  result bool
					  local "failed to open file"
					  local "failed to read file"
					  local err
					  local err
					  local bool
					  err_new %2 %0 0
					  err_new %3 %1 1
					  err_concat %2 %2 %3
					  err_is %4 %3 %2
					  exit %4
					end
				`,
			expected: true,
		},
		"err_is_false": {
			input: `
					start @0
					  result bool
					  local "failed to open file"
					  local "failed to read file"
					  local err
					  local err
					  local bool
					  err_new %2 %0 0
					  err_new %3 %1 1
					  err_is %4 %2 %3
					  exit %4
					end
				`,
			expected: false,
		},
		"err_is_ignores_parts": {
			input: `
					start @0
					  result bool
					  local "failed to open file"
					  local "filename"
					  local err
					  local err
					  local bool
					  err_new %2 %0 0
					  err_concat %3 %2 %1
					  err_is %4 %3 %2
					  exit %4
					end
				`,
			expected: true,
		},
		"err_is_same_message_different_id": {
			input: `
					start @0
					  result bool
					  local "failed"
					  local err
					  local err
					  local bool
					  err_new %1 %0 0
					  err_new %2 %0 1
					  err_is %3 %1 %2
					  exit %3
					end
				`,
			expected: false,
		},
		"eq_err_structural": {
			input: `
					start @0
					  result bool
					  local "failed to open file"
					  local "filename"
					  local err
					  local err
					  local bool
					  err_new %2 %0 0
					  err_concat %3 %2 %1
					  eq %4 %3 %2
					  exit %4
					end
				`,
			expected: false,
		},
		"len_err": {
			input: `
					start @0
					  result num
					  local "failed to open file"
					  local "failed to read file"
					  local err
					  local err
					  local num
					  err_new %2 %0 0
					  err_new %3 %1 1
					  err_concat %2 %2 %3
					  len %4 %2
					  exit %4
					end
				`,
			expected: float64(2),
		},
		"list_get_err": {
			input: `
					start @0
					  result err
					  local "failed to open file"
					  local "failed to read file"
					  local err
					  local err
					  local err
					  local 1
					  err_new %2 %0 0
					  err_new %3 %1 1
					  err_concat %2 %2 %3
					  list_get %2 %4 %5
					  exit %4
					end
				`,
			expected: []any{[]any{1, "failed to read file", []any{}}},
		},
		"list_get_err_to_str": {
			input: `
					start @0
					  result str
					  local "failed to open file"
					  local "failed to read file"
					  local "filename"
					  local err
					  local err
					  local err
					  local 0
					  local str
					  err_new %3 %0 0
					  err_concat %3 %3 %2
					  err_new %4 %1 1
					  err_concat %3 %3 %4
					  list_get %3 %5 %6
					  to_str %7 %5
					  exit %7
					end
				`,
			expected: "failed to open file: filename",
		},
		"list_get_err_is_declared_error": {
			input: `
					start @0
					  result bool
					  local "failed to open file"
					  local "failed to read file"
					  local err
					  local err
					  local err
					  local 1
					  local bool
					  err_new %2 %0 0
					  err_new %3 %1 1
					  err_concat %2 %2 %3
					  list_get %2 %4 %5
					  err_is %6 %4 %3
					  exit %6
					end
				`,
			expected: true,
		},
		"list_get_err_keeps_source": {
			input: `
					start @0
					  result str
					  local "failed to open file"
					  local "a"
					  local err
					  local err
					  local 0
					  local str
					  err_new %2 %0 0
					  list_get %2 %3 %4
					  err_concat %3 %3 %1
					  to_str %5 %2
					  exit %5
					end
				`,
			expected: "failed to open file",
		},
		"copy_err": {
			input: `
					start @0
					  result err
					  local "failed to open file"
					  local err
					  local err
					  err_new %1 %0 0
					  copy %2 %1
					  exit %2
					end
				`,
			expected: []any{[]any{0, "failed to open file", []any{}}},
		},
		"union_err_member": {
			input: `
					start @0
					  result str
					  local "failed to open file"
					  local err
					  local union<num, err>
					  local err
					  local str
					  err_new %1 %0 0
					  union_set %2 %1
					  union_get %2 %3
					  to_str %4 %3
					  exit %4
					end
				`,
			expected: "failed to open file",
		},
		"call_err_param_and_result": {
			input: `
					start @0
					  result str
					  local func<err, err>
					  local "failed to open file"
					  local err
					  local err
					  local str
					  func_new %0 @1
					  err_new %2 %1 0
					  call %3 %0 %2
					  to_str %4 %3
					  exit %4
					end

					start @1
					  result err
					  parent @0
					  param err
					  local "ctx"
					  err_concat %0 %0 %1
					  exit %0
					end
				`,
			expected: "failed to open file: ctx",
		},
		"map_set_get": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local "a"
					  local 1
					  local "b"
					  local 2
					  local num
					  map_new %0
					  map_set %0 %1 %2
					  map_set %0 %3 %4
					  map_get %0 %5 %3
					  exit %5
					end
				`,
			expected: float64(2),
		},
		"map_has_true": {
			input: `
					start @0
					  result bool
					  local map<str, num>
					  local "a"
					  local 1
					  local bool
					  map_new %0
					  map_set %0 %1 %2
					  map_has %3 %0 %1
					  exit %3
					end
				`,
			expected: true,
		},
		"map_has_false": {
			input: `
					start @0
					  result bool
					  local map<str, num>
					  local "a"
					  local 1
					  local bool
					  local "z"
					  map_new %0
					  map_set %0 %1 %2
					  map_has %3 %0 %4
					  exit %3
					end
				`,
			expected: false,
		},
		"map_update_keeps_position": {
			input: `
					start @0
					  result str
					  local map<str, num>
					  local "a"
					  local 1
					  local "b"
					  local 2
					  local 3
					  local str
					  map_new %0
					  map_set %0 %1 %2
					  map_set %0 %3 %4
					  map_set %0 %1 %5
					  to_str %6 %0
					  exit %6
					end
				`,
			expected: `{"a" = 3, "b" = 2}`,
		},
		"map_len": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local "a"
					  local 1
					  local "b"
					  local num
					  map_new %0
					  map_set %0 %1 %2
					  map_set %0 %3 %2
					  len %4 %0
					  exit %4
					end
				`,
			expected: float64(2),
		},
		"map_local_empty": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local num
					  len %1 %0
					  exit %1
					end
				`,
			expected: float64(0),
		},
		"map_key_at": {
			input: `
					start @0
					  result str
					  local map<str, num>
					  local "z"
					  local "a"
					  local 1
					  local str
					  map_new %0
					  map_set %0 %1 %3
					  map_set %0 %2 %3
					  map_key_at %0 %4 %3
					  exit %4
					end
				`,
			expected: "a",
		},
		"map_val_at": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local "z"
					  local "a"
					  local 0
					  local 7
					  local num
					  map_new %0
					  map_set %0 %1 %4
					  map_set %0 %2 %3
					  map_val_at %0 %5 %3
					  exit %5
					end
				`,
			expected: float64(7),
		},
		"map_to_str_nested": {
			input: `
					start @0
					  result str
					  local map<str, list<num>>
					  local list<num>
					  local "a"
					  local 1
					  local 2
					  local str
					  map_new %0
					  list_new %1
					  list_add %1 %3
					  list_add %1 %4
					  map_set %0 %2 %1
					  to_str %5 %0
					  exit %5
					end
				`,
			expected: `{"a" = {1, 2}}`,
		},
		"map_eq_unordered": {
			input: `
					start @0
					  result bool
					  local map<str, num>
					  local map<str, num>
					  local "a"
					  local "b"
					  local 1
					  local 2
					  local bool
					  map_new %0
					  map_set %0 %2 %4
					  map_set %0 %3 %5
					  map_new %1
					  map_set %1 %3 %5
					  map_set %1 %2 %4
					  eq %6 %0 %1
					  exit %6
					end
				`,
			expected: true,
		},
		"map_neq_values": {
			input: `
					start @0
					  result bool
					  local map<str, num>
					  local map<str, num>
					  local "a"
					  local 1
					  local 2
					  local bool
					  map_new %0
					  map_set %0 %2 %3
					  map_new %1
					  map_set %1 %2 %4
					  neq %5 %0 %1
					  exit %5
					end
				`,
			expected: true,
		},
		"map_union_keys_distinct": {
			input: `
					start @0
					  result num
					  local map<union<num, str>, bool>
					  local union<num, str>
					  local 1
					  local "1"
					  local true
					  local num
					  map_new %0
					  union_set %1 %2
					  map_set %0 %1 %4
					  union_set %1 %3
					  map_set %0 %1 %4
					  len %5 %0
					  exit %5
					end
				`,
			expected: float64(2),
		},
		"map_copy_independent": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local map<str, num>
					  local "a"
					  local "b"
					  local 1
					  local num
					  map_new %0
					  map_set %0 %2 %4
					  copy %1 %0
					  map_set %1 %3 %4
					  len %5 %0
					  exit %5
					end
				`,
			expected: float64(1),
		},
		"map_block_rerun_fresh": {
			input: `
					start @0
					  result num
					  local func<num>
					  local num
					  local num
					  func_new %0 @1
					  call %1 %0
					  call %2 %0
					  add %1 %1 %2
					  exit %1
					end

					start @1
					  result num
					  parent @0
					  local map<str, num>
					  local "a"
					  local 1
					  local num
					  map_set %0 %1 %2
					  len %3 %0
					  exit %3
					end
				`,
			expected: float64(2),
		},
		"enum_local_case": {
			input: `
					start @0
					  result enum<colors = .red, .green, .blue>
					  local enum<colors = .red, .green, .blue> .green
					  exit %0
					end
				`,
			expected: 1,
		},
		"enum_local_default": {
			input: `
					start @0
					  result enum<colors = .red, .green, .blue>
					  local enum<colors = .red, .green, .blue>
					  exit %0
					end
				`,
			expected: 0,
		},
		"enum_copy": {
			input: `
					start @0
					  result enum<colors = .red, .green, .blue>
					  local enum<colors = .red, .green, .blue> .blue
					  local enum<colors = .red, .green, .blue>
					  copy %1 %0
					  exit %1
					end
				`,
			expected: 2,
		},
		"enum_eq_same": {
			input: `
					start @0
					  result bool
					  local enum<colors = .red, .green, .blue> .red
					  local enum<colors = .red, .green, .blue> .red
					  local bool
					  eq %2 %0 %1
					  exit %2
					end
				`,
			expected: true,
		},
		"enum_eq_different": {
			input: `
					start @0
					  result bool
					  local enum<colors = .red, .green, .blue> .red
					  local enum<colors = .red, .green, .blue> .blue
					  local bool
					  eq %2 %0 %1
					  exit %2
					end
				`,
			expected: false,
		},
		"enum_neq_different": {
			input: `
					start @0
					  result bool
					  local enum<colors = .red, .green, .blue> .red
					  local enum<colors = .red, .green, .blue> .blue
					  local bool
					  neq %2 %0 %1
					  exit %2
					end
				`,
			expected: true,
		},
		"str_escape_newline": {
			input: `
					start @0
					  result str
					  local "a\nb"
					  exit %0
					end
				`,
			expected: "a\nb",
		},
		"str_escape_carriage_return": {
			input: `
					start @0
					  result str
					  local "a\rb"
					  exit %0
					end
				`,
			expected: "a\rb",
		},
		"str_escape_tab": {
			input: `
					start @0
					  result str
					  local "a\tb"
					  exit %0
					end
				`,
			expected: "a\tb",
		},
		"str_escape_quote": {
			input: `
					start @0
					  result str
					  local "say \"hi\""
					  exit %0
					end
				`,
			expected: `say "hi"`,
		},
		"str_escape_backslash": {
			input: `
					start @0
					  result str
					  local "C:\\new"
					  exit %0
					end
				`,
			expected: `C:\new`,
		},
		"str_escape_all": {
			input: `
					start @0
					  result str
					  local "\t\"x\"\\\r\n"
					  exit %0
					end
				`,
			expected: "\t\"x\"\\\r\n",
		},
		"str_escape_len": {
			input: `
					start @0
					  result num
					  local "\n"
					  local num
					  len %1 %0
					  exit %1
					end
				`,
			expected: float64(1),
		},
		"str_escape_to_str_top_level_raw": {
			input: `
					start @0
					  result str
					  local "a\"b\n"
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "a\"b\n",
		},
		"str_escape_to_str_list": {
			input: `
					start @0
					  result str
					  local list<str>
					  local "a\"b"
					  local "c\\d"
					  local "e\nf\tg\rh"
					  local str
					  list_new %0
					  list_add %0 %1
					  list_add %0 %2
					  list_add %0 %3
					  to_str %4 %0
					  exit %4
					end
				`,
			expected: `{"a\"b", "c\\d", "e\nf\tg\rh"}`,
		},
		"str_escape_to_str_tuple": {
			input: `
					start @0
					  result str
					  local tuple<str, num>
					  local "a\"b"
					  local 1
					  local 0
					  local str
					  tuple_new %0
					  tuple_set %0 %3 %1
					  tuple_set %0 %2 %2
					  to_str %4 %0
					  exit %4
					end
				`,
			expected: `("a\"b", 1)`,
		},
		"str_escape_to_str_record": {
			input: `
					start @0
					  result str
					  local record<note = .text str>
					  local "line\n"
					  local str
					  record_set %0 .text %1
					  to_str %2 %0
					  exit %2
					end
				`,
			expected: `note{text="line\n"}`,
		},
		"str_escape_to_str_map": {
			input: `
					start @0
					  result str
					  local map<str, str>
					  local "k\""
					  local "v\t"
					  local str
					  map_new %0
					  map_set %0 %1 %2
					  to_str %3 %0
					  exit %3
					end
				`,
			expected: `{"k\"" = "v\t"}`,
		},
		"enum_tostring": {
			input: `
					start @0
					  result str
					  local enum<colors = .red, .green, .blue> .blue
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "colors.blue",
		},
		"enum_tostring_list": {
			input: `
					start @0
					  result str
					  local list<enum<colors = .red, .green, .blue>>
					  local enum<colors = .red, .green, .blue> .red
					  local enum<colors = .red, .green, .blue> .blue
					  local str
					  list_new %0
					  list_add %0 %1
					  list_add %0 %2
					  to_str %3 %0
					  exit %3
					end
				`,
			expected: "{colors.red, colors.blue}",
		},
		"enum_tostring_tuple": {
			input: `
					start @0
					  result str
					  local tuple<enum<colors = .red, .green, .blue>, num>
					  local enum<colors = .red, .green, .blue> .green
					  local 1
					  local 0
					  local str
					  tuple_new %0
					  tuple_set %0 %3 %1
					  tuple_set %0 %2 %2
					  to_str %4 %0
					  exit %4
					end
				`,
			expected: "(colors.green, 1)",
		},
		"enum_tostring_record": {
			input: `
					start @0
					  result str
					  local record<paint = .color enum<colors = .red, .green, .blue>>
					  local enum<colors = .red, .green, .blue> .red
					  local str
					  record_set %0 .color %1
					  to_str %2 %0
					  exit %2
					end
				`,
			expected: "paint{color=colors.red}",
		},
		"enum_record_get": {
			input: `
					start @0
					  result enum<colors = .red, .green, .blue>
					  local record<paint = .color enum<colors = .red, .green, .blue>>
					  local enum<colors = .red, .green, .blue> .green
					  local enum<colors = .red, .green, .blue>
					  record_set %0 .color %1
					  record_get %0 %2 .color
					  exit %2
					end
				`,
			expected: 1,
		},
		"enum_union_is": {
			input: `
					start @0
					  result bool
					  local union<enum<colors = .red, .green, .blue>, num>
					  local enum<colors = .red, .green, .blue> .blue
					  local bool
					  union_set %0 %1
					  union_is %2 %0 %1
					  exit %2
					end
				`,
			expected: true,
		},
		"enum_union_get": {
			input: `
					start @0
					  result enum<colors = .red, .green, .blue>
					  local union<enum<colors = .red, .green, .blue>, num>
					  local enum<colors = .red, .green, .blue> .blue
					  local enum<colors = .red, .green, .blue>
					  union_set %0 %1
					  union_get %0 %2
					  exit %2
					end
				`,
			expected: 2,
		},
		"enum_map_get": {
			input: `
					start @0
					  result str
					  local map<enum<colors = .red, .green, .blue>, str>
					  local enum<colors = .red, .green, .blue> .red
					  local enum<colors = .red, .green, .blue> .green
					  local "stop"
					  local "go"
					  local str
					  map_new %0
					  map_set %0 %1 %3
					  map_set %0 %2 %4
					  map_get %0 %5 %2
					  exit %5
					end
				`,
			expected: "go",
		},
		"enum_map_has_missing_case": {
			input: `
					start @0
					  result bool
					  local map<enum<colors = .red, .green, .blue>, str>
					  local enum<colors = .red, .green, .blue> .red
					  local enum<colors = .red, .green, .blue> .blue
					  local "stop"
					  local bool
					  map_new %0
					  map_set %0 %1 %3
					  map_has %4 %0 %2
					  exit %4
					end
				`,
			expected: false,
		},
		"enum_call": {
			input: `
					start @0
					  result bool
					  local func<enum<colors = .red, .green, .blue>, bool>
					  local enum<colors = .red, .green, .blue> .red
					  local bool
					  func_new %0 @1
					  call %2 %0 %1
					  exit %2
					end

					start @1
					  result bool
					  param enum<colors = .red, .green, .blue>
					  parent @0
					  local enum<colors = .red, .green, .blue> .red
					  local bool
					  eq %2 %0 %1
					  exit %2
					end
				`,
			expected: true,
		},
		"enum_match": {
			input: `
					start @0
					  result str
					  local enum<colors = .red, .green, .blue> .green
					  local enum<colors = .red, .green, .blue> .red
					  local enum<colors = .red, .green, .blue> .green
					  local enum<colors = .red, .green, .blue> .blue
					  local bool
					  local str
					  local "red"
					  local "green"
					  local "blue"
					  eq %4 %0 %1
					  jif %4 :red :notred
					  :red
					  copy %5 %6
					  jmp :end
					  :notred
					  eq %4 %0 %2
					  jif %4 :green :notgreen
					  :green
					  copy %5 %7
					  jmp :end
					  :notgreen
					  eq %4 %0 %3
					  jif %4 :blue :none
					  :blue
					  copy %5 %8
					  jmp :end
					  :none
					  unreachable
					  :end
					  exit %5
					end
				`,
			expected: "green",
		},
		"recursive_record_linked_list_sum": {
			input: `
					start @0
					  result num
					  local record<node = .value num, .next union<record<node>, none>>
					  local record<node = .value num, .next union<record<node>, none>>
					  local record<node = .value num, .next union<record<node>, none>>
					  local union<record<node = .value num, .next union<record<node>, none>>, none>
					  local none
					  local 1
					  local 2
					  local 3
					  local 0
					  local bool
					  local record<node = .value num, .next union<record<node>, none>>
					  local num
					  record_new %0
					  record_set %0 .value %7
					  union_set %3 %4
					  record_set %0 .next %3
					  record_new %1
					  record_set %1 .value %6
					  union_set %3 %0
					  record_set %1 .next %3
					  record_new %2
					  record_set %2 .value %5
					  union_set %3 %1
					  record_set %2 .next %3
					  copy %10 %2
					  :loop
					  record_get %10 %11 .value
					  add %8 %8 %11
					  record_get %10 %3 .next
					  union_is %9 %3 %0
					  jif %9 :more :end
					  :more
					  union_get %3 %10
					  jmp :loop
					  :end
					  exit %8
					end
				`,
			expected: float64(6),
		},
		"recursive_record_tree_list_children": {
			input: `
					start @0
					  result str
					  local record<tree = .value num, .children list<record<tree>>>
					  local record<tree = .value num, .children list<record<tree>>>
					  local list<record<tree = .value num, .children list<record<tree>>>>
					  local 1
					  local 2
					  local str
					  record_new %1
					  record_set %1 .value %4
					  list_new %2
					  list_add %2 %1
					  list_add %2 %1
					  record_new %0
					  record_set %0 .value %3
					  record_set %0 .children %2
					  to_str %5 %0
					  exit %5
					end
				`,
			expected: "tree{value=1, children={tree{value=2, children={}}, tree{value=2, children={}}}}",
		},
		"recursive_record_mutual_zero_value": {
			input: `
					start @0
					  result str
					  local record<a = .x num, .b union<record<b = .a record<a>>, none>>
					  local str
					  record_new %0
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "a{x=0, b=none}",
		},
		"recursive_record_zero_value": {
			input: `
					start @0
					  result str
					  local record<node = .value num, .next union<record<node>, none>>
					  local str
					  record_new %0
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "node{value=0, next=none}",
		},
		"recursive_record_union_zero_value": {
			input: `
					start @0
					  result str
					  local union<record<node = .value num, .next union<record<node>, none>>, none>
					  local str
					  to_str %1 %0
					  exit %1
					end
				`,
			expected: "node{value=0, next=none}",
		},
		"recursive_record_to_str": {
			input: `
					start @0
					  result str
					  local record<node = .value num, .next union<record<node>, none>>
					  local record<node = .value num, .next union<record<node>, none>>
					  local union<record<node = .value num, .next union<record<node>, none>>, none>
					  local 1
					  local 2
					  local str
					  record_new %0
					  record_set %0 .value %4
					  record_new %1
					  record_set %1 .value %3
					  union_set %2 %0
					  record_set %1 .next %2
					  to_str %5 %1
					  exit %5
					end
				`,
			expected: "node{value=1, next=node{value=2, next=none}}",
		},
		"recursive_record_eq_true": {
			input: `
					start @0
					  result bool
					  local record<node = .value num, .next union<record<node>, none>>
					  local record<node = .value num, .next union<record<node>, none>>
					  local record<node = .value num, .next union<record<node>, none>>
					  local union<record<node = .value num, .next union<record<node>, none>>, none>
					  local 1
					  local 1
					  local bool
					  record_new %0
					  record_set %0 .value %5
					  record_new %1
					  record_set %1 .value %4
					  union_set %3 %0
					  record_set %1 .next %3
					  record_new %0
					  record_set %0 .value %4
					  record_new %2
					  record_set %2 .value %4
					  union_set %3 %0
					  record_set %2 .next %3
					  eq %6 %1 %2
					  exit %6
					end
				`,
			expected: true,
		},
		"recursive_record_eq_false": {
			input: `
					start @0
					  result bool
					  local record<node = .value num, .next union<record<node>, none>>
					  local record<node = .value num, .next union<record<node>, none>>
					  local record<node = .value num, .next union<record<node>, none>>
					  local union<record<node = .value num, .next union<record<node>, none>>, none>
					  local 1
					  local 2
					  local bool
					  record_new %0
					  record_set %0 .value %5
					  record_new %1
					  record_set %1 .value %4
					  union_set %3 %0
					  record_set %1 .next %3
					  record_new %0
					  record_set %0 .value %4
					  record_new %2
					  record_set %2 .value %4
					  union_set %3 %0
					  record_set %2 .next %3
					  eq %6 %1 %2
					  exit %6
					end
				`,
			expected: false,
		},
		"recursive_record_function": {
			input: `
					start @0
					  result num
					  local func<record<node = .value num, .next union<record<node>, none>>, record<node = .value num, .next union<record<node>, none>>>
					  local record<node = .value num, .next union<record<node>, none>>
					  local 7
					  local num
					  record_new %1
					  record_set %1 .value %2
					  func_new %0 @1
					  call %1 %0 %1
					  record_get %1 %3 .value
					  exit %3
					end
					
					start @1
					  result record<node = .value num, .next union<record<node>, none>>
					  param record<node = .value num, .next union<record<node>, none>>
					  parent @0
					  exit %0
					end
				`,
			expected: float64(7),
		},
		"recursive_record_map_key": {
			input: `
					start @0
					  result num
					  local map<record<node = .value num, .next union<record<node>, none>>, num>
					  local record<node = .value num, .next union<record<node>, none>>
					  local 5
					  local num
					  record_new %1
					  map_set %0 %1 %2
					  map_get %0 %3 %1
					  exit %3
					end
				`,
			expected: float64(5),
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
		"str_invalid_escape": {
			input: `
					start @0
					  result str
					  local "\q"
					  exit %0
					end
				`,
			expected: shared.ErrInvalidEscape,
		},
		"str_escape_at_eof": {
			input:    "start @0\n  result str\n  local \"abc\\",
			expected: shared.ErrUnexpectedEOF,
		},
		"extern_duplicate": {
			input: `
					start @1
					  result num
					  extern "time.now"
					  extern "time.later"
					end
				`,
			expected: shared.ErrBlockHasExtern,
		},
		"str_get_missing_register": {
			input: `
					start @0
					  result str
					  local "a"
					  local 0
					  str_get %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"str_set_missing_register": {
			input: `
					start @0
					  result str
					  local "a"
					  local 0
					  str_set %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"extern_missing_name": {
			input: `
					start @1
					  result num
					  extern
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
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
		"rem_missing_register": {
			input: `
					start @0
					  result num
					  local 1
					  rem %0 %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"mod_missing_register": {
			input: `
					start @0
					  result num
					  local 1
					  mod %0 %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"idiv_missing_register": {
			input: `
					start @0
					  result num
					  local 1
					  idiv %0 %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"pow_missing_register": {
			input: `
					start @0
					  result num
					  local 1
					  pow %0 %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"to_num_missing_error_id": {
			input: `
					start @0
					  result union<num, err>
					  local "1"
					  local union<num, err>
					  to_num %1 %0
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
		"function_no_kinds": {
			input: `
					start @0
					  result func<>
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrInvalidTypeParams,
		},
		"function_too_many_kinds": {
			input: `
					start @0
					  result func<num, num, num>
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrInvalidTypeParams,
		},
		"param_not_first": {
			input: `
					start @1
					  result num
					  local 1
					  param num
					  exit %0
					end
				`,
			expected: shared.ErrParamNotFirst,
		},
		"param_twice": {
			input: `
					start @1
					  result num
					  param num
					  param num
					  exit %0
					end
				`,
			expected: shared.ErrParamNotFirst,
		},
		"parent_twice": {
			input: `
					start @1
					  result num
					  parent @0
					  parent @0
					  param num
					  exit %0
					end
				`,
			expected: shared.ErrBlockHasParent,
		},
		"call_no_function": {
			input: `
					start @0
					  result num
					  local num
					  call %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"func_new_no_block": {
			input: `
					start @0
					  result num
					  local func<num>
					  func_new %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"outer_get_depth_not_number": {
			input: `
					start @0
					  result num
					  local num
					  outer_get %0 %0 %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"outer_set_depth_not_number": {
			input: `
					start @0
					  result num
					  local num
					  outer_set %0 %0 %0
					  exit %0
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
		"tail_call_no_function": {
			input: `
					start @0
					  result num
					  local num
					  tail_call
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"to_str_missing_source": {
			input: `
					start @0
					  result str
					  local str
					  to_str %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"len_missing_source": {
			input: `
					start @0
					  result num
					  local num
					  len %0
					  exit %0
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"panic_missing_message": {
			input: `
					start @0
					  result num
					  panic
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"err_new_missing_id": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  err_new %1 %0
					  exit %1
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"err_new_id_not_number": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  err_new %1 %0 %0
					  exit %1
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"err_concat_missing_operand": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  err_new %1 %0 0
					  err_concat %1 %1
					  exit %1
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"map_one_type_param": {
			input: `
					start @0
					  result num
					  local map<str>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrInvalidTypeParams,
		},
		"map_function_key": {
			input: `
					start @0
					  result num
					  local map<func<num>, num>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrMapKeyKind,
		},
		"map_error_key": {
			input: `
					start @0
					  result num
					  local map<err, num>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrMapKeyKind,
		},
		"map_map_key": {
			input: `
					start @0
					  result num
					  local map<map<str, num>, num>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrMapKeyKind,
		},
		"map_nested_function_key": {
			input: `
					start @0
					  result num
					  local map<tuple<num, func<num>>, num>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrMapKeyKind,
		},
		"enum_no_cases": {
			input: `
					start @0
					  result num
					  local enum<colors = >
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrEnumNoCases,
		},
		"enum_duplicate_case": {
			input: `
					start @0
					  result num
					  local enum<colors = .red, .red>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrEnumDuplicateCase,
		},
		"enum_local_unknown_case": {
			input: `
					start @0
					  result num
					  local enum<colors = .red, .green, .blue> .purple
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrEnumNoCase,
		},
		"enum_missing_name": {
			input: `
					start @0
					  result num
					  local enum<= .red>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"enum_missing_equal_sign": {
			input: `
					start @0
					  result num
					  local enum<colors .red>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"enum_case_not_field_label": {
			input: `
					start @0
					  result num
					  local enum<colors = red>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"enum_union_duplicate": {
			input: `
					start @0
					  result num
					  local union<enum<colors = .red>, enum<colors = .red>>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrUnionDuplicateKind,
		},
		"recursive_record_no_base_direct": {
			input: `
					start @0
					  result num
					  local record<bad = .next record<bad>>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrRecordNoBaseCase,
		},
		"recursive_record_no_base_tuple": {
			input: `
					start @0
					  result num
					  local record<bad = .pair tuple<record<bad>, num>>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrRecordNoBaseCase,
		},
		"recursive_record_no_base_union": {
			input: `
					start @0
					  result num
					  local record<bad = .next union<record<bad>, tuple<record<bad>, num>>>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrRecordNoBaseCase,
		},
		"recursive_record_no_base_inner": {
			input: `
					start @0
					  result num
					  local record<a = .b union<record<b = .n record<b>>, none>>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrRecordNoBaseCase,
		},
		"recursive_record_no_base_mutual": {
			input: `
					start @0
					  result num
					  local record<a = .b record<b = .a record<a>>>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrRecordNoBaseCase,
		},
		"recursive_record_unknown_reference": {
			input: `
					start @0
					  result num
					  local record<node>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrRecordUnknownReference,
		},
		"recursive_record_unknown_reference_field": {
			input: `
					start @0
					  result num
					  local record<a = .x record<b>>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrRecordUnknownReference,
		},
		"recursive_record_reference_after_close": {
			input: `
					start @0
					  result num
					  local tuple<record<a = .x num>, record<a>>
					  local 0
					  exit %1
					end
				`,
			expected: shared.ErrRecordUnknownReference,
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
		"str_get_source_not_string": {
			input: `
					start @0
					  result num
					  local 1
					  local str
					  local 0
					  str_get %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"str_get_destination_not_string": {
			input: `
					start @0
					  result str
					  local "a"
					  local 0
					  local 0
					  str_get %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"str_get_index_not_number": {
			input: `
					start @0
					  result str
					  local "a"
					  local str
					  local "0"
					  str_get %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"str_set_target_not_string": {
			input: `
					start @0
					  result num
					  local 1
					  local 0
					  local "a"
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"str_set_index_not_number": {
			input: `
					start @0
					  result str
					  local "a"
					  local "0"
					  local "b"
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"str_set_value_not_string": {
			input: `
					start @0
					  result str
					  local "a"
					  local 0
					  local 1
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"rem_string_operand": {
			input: `
					start @0
					  result num
					  local 1
					  local "a"
					  rem %0 %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"rem_string_destination": {
			input: `
					start @0
					  result num
					  local 1
					  local "a"
					  rem %1 %0 %0
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"mod_string_operand": {
			input: `
					start @0
					  result num
					  local 1
					  local "a"
					  mod %0 %1 %0
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"idiv_string_operand": {
			input: `
					start @0
					  result num
					  local 1
					  local "a"
					  idiv %0 %1 %0
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"pow_string_operand": {
			input: `
					start @0
					  result num
					  local 1
					  local "a"
					  pow %0 %1 %0
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"to_num_destination_not_union": {
			input: `
					start @0
					  result num
					  local "1"
					  local num
					  to_num %1 %0 1
					  exit %1
					end
				`,
			expected: shared.ErrToNumberDestKind,
		},
		"to_num_destination_missing_error": {
			input: `
					start @0
					  result union<num, str>
					  local "1"
					  local union<num, str>
					  to_num %1 %0 1
					  exit %1
					end
				`,
			expected: shared.ErrToNumberDestKind,
		},
		"to_num_destination_extra_member": {
			input: `
					start @0
					  result union<num, err, str>
					  local "1"
					  local union<num, err, str>
					  to_num %1 %0 1
					  exit %1
					end
				`,
			expected: shared.ErrToNumberDestKind,
		},
		"to_num_source_not_string": {
			input: `
					start @0
					  result union<num, err>
					  local 1
					  local union<num, err>
					  to_num %1 %0 1
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"extern_has_instruction": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  extern "time.now"
					  unreachable
					end
				`,
			expected: shared.ErrExternHasBody,
		},
		"extern_has_local": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  local 1
					  extern "time.now"
					end
				`,
			expected: shared.ErrExternHasBody,
		},
		"extern_has_parent": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  extern "time.now"
					end
				`,
			expected: shared.ErrExternHasParent,
		},
		"entry_block_extern": {
			input: `
					start @0
					  result num
					  extern "time.now"
					end
				`,
			expected: shared.ErrEntryBlockExtern,
		},
		"extern_name_invalid_chars": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  extern "time now"
					end
				`,
			expected: shared.ErrExternNameInvalid,
		},
		"extern_name_empty": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  extern ""
					end
				`,
			expected: shared.ErrExternNameInvalid,
		},
		"copy_function_kind_mismatch": {
			input: `
					start @0
					  result func<num, bool>
					  local func<num, bool>
					  local func<num, num>
					  copy %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"copy_function_param_count_mismatch": {
			input: `
					start @0
					  result func<num>
					  local func<num>
					  local func<num, num>
					  copy %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"exit_function_kind_mismatch": {
			input: `
					start @0
					  result func<num, bool>
					  local func<str, bool>
					  exit %0
					end
				`,
			expected: shared.ErrExitKindNotResultKind,
		},
		"entry_block_has_param": {
			input: `
					start @0
					  result num
					  param num
					  exit %0
					end
				`,
			expected: shared.ErrEntryBlockHasParam,
		},
		"entry_block_has_parent": {
			input: `
					start @0
					  result num
					  parent @0
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrEntryBlockHasParent,
		},
		"parent_not_found": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  param num
					  parent @5
					  exit %0
					end
				`,
			expected: shared.ErrBlockNotFound,
		},
		"param_kind_checked": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  param str
					  parent @0
					  local 1
					  add %1 %0 %1
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"func_new_not_function": {
			input: `
					start @0
					  result num
					  local num
					  func_new %0 @1
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotFunction,
		},
		"func_new_block_not_found": {
			input: `
					start @0
					  result num
					  local func<num>
					  local 1
					  func_new %0 @5
					  exit %1
					end
				`,
			expected: shared.ErrBlockNotFound,
		},
		"func_new_block_no_parent": {
			input: `
					start @0
					  result num
					  local func<num>
					  local 1
					  func_new %0 @1
					  exit %1
					end

					start @1
					  result num
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrBlockNotChild,
		},
		"func_new_block_other_parent": {
			input: `
					start @0
					  result num
					  local func<num>
					  local 1
					  func_new %0 @2
					  exit %1
					end

					start @1
					  result num
					  parent @0
					  local 1
					  exit %0
					end

					start @2
					  result num
					  parent @1
					  local 1
					  exit %0
					end
				`,
			expected: shared.ErrBlockNotChild,
		},
		"func_new_result_kind_mismatch": {
			input: `
					start @0
					  result num
					  local func<num, bool>
					  local 1
					  func_new %0 @1
					  exit %1
					end

					start @1
					  result num
					  param num
					  parent @0
					  exit %0
					end
				`,
			expected: shared.ErrFunctionKindMismatch,
		},
		"func_new_param_count_mismatch": {
			input: `
					start @0
					  result num
					  local func<num>
					  local 1
					  func_new %0 @1
					  exit %1
					end

					start @1
					  result num
					  param num
					  parent @0
					  exit %0
					end
				`,
			expected: shared.ErrFunctionKindMismatch,
		},
		"call_not_function": {
			input: `
					start @0
					  result num
					  local num
					  local num
					  call %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotFunction,
		},
		"call_wrong_arg_kind": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local "hello"
					  local num
					  call %2 %0 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotParamKind,
		},
		"call_wrong_result_kind": {
			input: `
					start @0
					  result str
					  local func<num, num>
					  local 1
					  local str
					  call %2 %0 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotResultKind,
		},
		"call_missing_arg": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local num
					  call %1 %0
					  exit %1
					end
				`,
			expected: shared.ErrCallArgMismatch,
		},
		"call_extra_arg": {
			input: `
					start @0
					  result num
					  local func<num>
					  local num
					  call %1 %0 %1
					  exit %1
					end
				`,
			expected: shared.ErrCallArgMismatch,
		},
		"outer_get_depth_zero": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  local num
					  outer_get %0 0 %0
					  exit %0
					end
				`,
			expected: shared.ErrOuterDepthInvalid,
		},
		"outer_get_no_parent": {
			input: `
					start @0
					  result num
					  local num
					  outer_get %0 1 %0
					  exit %0
					end
				`,
			expected: shared.ErrBlockNoParent,
		},
		"outer_get_depth_too_deep": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  local num
					  outer_get %0 2 %0
					  exit %0
					end
				`,
			expected: shared.ErrBlockNoParent,
		},
		"outer_get_register_out_of_bounds": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  local num
					  outer_get %0 1 %5
					  exit %0
					end
				`,
			expected: shared.ErrRegisterOutOfBounds,
		},
		"outer_get_kind_mismatch": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result str
					  parent @0
					  local str
					  outer_get %0 1 %0
					  exit %0
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"outer_set_depth_zero": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  local num
					  outer_set 0 %0 %0
					  exit %0
					end
				`,
			expected: shared.ErrOuterDepthInvalid,
		},
		"outer_set_no_parent": {
			input: `
					start @0
					  result num
					  local num
					  outer_set 1 %0 %0
					  exit %0
					end
				`,
			expected: shared.ErrBlockNoParent,
		},
		"outer_set_kind_mismatch": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result str
					  parent @0
					  local str
					  outer_set 1 %0 %0
					  exit %0
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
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
		"no_exit": {
			input: `
					start @0
					  result num
					  local 1
					end
				`,
			expected: shared.ErrNoExit,
		},
		"ends_with_label": {
			input: `
					start @0
					  result num
					  local 1
					  jmp :end
					  exit %0
					  :end
					end
				`,
			expected: shared.ErrNoExit,
		},
		"ends_with_non_terminator": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					  add %0 %0 %0
					end
				`,
			expected: shared.ErrNoExit,
		},
		"empty_block": {
			input: `
					start @0
					  result num
					end
				`,
			expected: shared.ErrNoExit,
		},
		"tail_call_not_function": {
			input: `
					start @0
					  result num
					  local num
					  tail_call %0
					end
				`,
			expected: shared.ErrRegisterNotFunction,
		},
		"tail_call_result_kind_mismatch": {
			input: `
					start @0
					  result num
					  local func<str>
					  tail_call %0
					end
				`,
			expected: shared.ErrTailCallResultKind,
		},
		"tail_call_missing_arg": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  tail_call %0
					end
				`,
			expected: shared.ErrCallArgMismatch,
		},
		"tail_call_extra_arg": {
			input: `
					start @0
					  result num
					  local func<num>
					  local 1
					  tail_call %0 %1
					end
				`,
			expected: shared.ErrCallArgMismatch,
		},
		"tail_call_wrong_arg_kind": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local "a"
					  tail_call %0 %1
					end
				`,
			expected: shared.ErrRegisterNotParamKind,
		},
		"to_str_destination_not_str": {
			input: `
					start @0
					  result num
					  local num
					  local 1
					  to_str %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"to_str_source_out_of_bounds": {
			input: `
					start @0
					  result str
					  local str
					  to_str %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterOutOfBounds,
		},
		"len_destination_not_num": {
			input: `
					start @0
					  result str
					  local str
					  local "a"
					  len %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"none_add": {
			input: `
					start @0
					  result num
					  local none
					  local 0
					  add %1 %0 %0
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"none_concat": {
			input: `
					start @0
					  result str
					  local none
					  local ""
					  concat %1 %0 %0
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"none_less_than": {
			input: `
					start @0
					  result bool
					  local none
					  local bool
					  lt %1 %0 %0
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"none_len": {
			input: `
					start @0
					  result num
					  local num
					  local none
					  len %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"none_eq_other_kind": {
			input: `
					start @0
					  result bool
					  local none
					  local 1
					  local bool
					  eq %2 %0 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"len_bool": {
			input: `
					start @0
					  result num
					  local num
					  local true
					  len %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"len_num": {
			input: `
					start @0
					  result num
					  local num
					  local 1
					  len %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"len_union": {
			input: `
					start @0
					  result num
					  local num
					  local union<str, num>
					  len %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"len_function": {
			input: `
					start @0
					  result num
					  local num
					  local func<num>
					  len %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"panic_message_not_str": {
			input: `
					start @0
					  result num
					  local 1
					  panic %0
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"err_new_dst_not_err": {
			input: `
					start @0
					  result str
					  local "failed"
					  local str
					  err_new %1 %0 0
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotError,
		},
		"err_new_message_not_str": {
			input: `
					start @0
					  result err
					  local 1
					  local err
					  err_new %1 %0 0
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"err_concat_dst_not_err": {
			input: `
					start @0
					  result str
					  local "failed"
					  local err
					  local str
					  err_new %1 %0 0
					  err_concat %2 %1 %0
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotError,
		},
		"err_concat_left_not_err": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  err_concat %1 %0 %0
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotError,
		},
		"err_concat_right_num": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  local 1
					  err_new %1 %0 0
					  err_concat %1 %1 %2
					  exit %1
					end
				`,
			expected: shared.ErrErrorPartKind,
		},
		"err_concat_right_list": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  local list<str>
					  err_new %1 %0 0
					  err_concat %1 %1 %2
					  exit %1
					end
				`,
			expected: shared.ErrErrorPartKind,
		},
		"err_is_dst_not_bool": {
			input: `
					start @0
					  result num
					  local "failed"
					  local err
					  local 1
					  err_new %1 %0 0
					  err_is %2 %1 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotBool,
		},
		"err_is_operand_not_err": {
			input: `
					start @0
					  result bool
					  local "failed"
					  local err
					  local bool
					  err_new %1 %0 0
					  err_is %2 %1 %0
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotError,
		},
		"list_get_err_dst_not_err": {
			input: `
					start @0
					  result str
					  local "failed"
					  local err
					  local str
					  local 0
					  err_new %1 %0 0
					  list_get %1 %2 %3
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotError,
		},
		"list_get_err_index_not_num": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  local err
					  err_new %1 %0 0
					  list_get %1 %2 %0
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"list_set_err": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  local 0
					  err_new %1 %0 0
					  list_set %1 %2 %1
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotList,
		},
		"list_del_err": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  local 0
					  err_new %1 %0 0
					  list_del %1 %2
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotList,
		},
		"list_slice_err": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  local 0
					  err_new %1 %0 0
					  list_slice %1 %2 %2
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotList,
		},
		"list_slice_from_not_number": {
			input: `
					start @0
					  result list<num>
					  local list<num>
					  local "a"
					  local 0
					  list_new %0
					  list_slice %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"list_slice_to_not_number": {
			input: `
					start @0
					  result list<num>
					  local list<num>
					  local 0
					  local "a"
					  list_new %0
					  list_slice %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"str_slice_target_not_string": {
			input: `
					start @0
					  result num
					  local 1
					  local 0
					  str_slice %0 %1 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotString,
		},
		"str_slice_from_not_number": {
			input: `
					start @0
					  result str
					  local "abc"
					  local "a"
					  local 0
					  str_slice %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"str_slice_to_not_number": {
			input: `
					start @0
					  result str
					  local "abc"
					  local 0
					  local "a"
					  str_slice %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"list_add_err": {
			input: `
					start @0
					  result err
					  local "failed"
					  local err
					  err_new %1 %0 0
					  list_add %1 %1
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotList,
		},
		"list_new_err": {
			input: `
					start @0
					  result err
					  local err
					  list_new %0
					  exit %0
					end
				`,
			expected: shared.ErrListNoSubKind,
		},
		"map_new_not_map": {
			input: `
					start @0
					  result num
					  local list<num>
					  local 0
					  map_new %0
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotMap,
		},
		"map_set_key_kind": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local 0
					  map_set %0 %1 %1
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotMapKeyKind,
		},
		"map_set_value_kind": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local "a"
					  local 0
					  map_set %0 %1 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotMapValueKind,
		},
		"map_has_destination_not_bool": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local "a"
					  local 0
					  map_has %2 %0 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotBool,
		},
		"map_has_source_not_map": {
			input: `
					start @0
					  result bool
					  local bool
					  local "a"
					  map_has %0 %1 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotMap,
		},
		"map_get_destination_kind": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local "a"
					  local str
					  map_get %0 %2 %1
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotMapValueKind,
		},
		"map_get_key_kind": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local 0
					  map_get %0 %1 %1
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotMapKeyKind,
		},
		"map_key_at_index_not_number": {
			input: `
					start @0
					  result str
					  local map<str, num>
					  local "a"
					  map_key_at %0 %1 %1
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"map_key_at_destination_kind": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local 0
					  map_key_at %0 %1 %1
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotMapKeyKind,
		},
		"map_val_at_destination_kind": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local "a"
					  local 0
					  map_val_at %0 %1 %2
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotMapValueKind,
		},
		"enum_eq_different_enums": {
			input: `
					start @0
					  result bool
					  local enum<colors = .red>
					  local enum<shades = .red>
					  local bool
					  eq %2 %0 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"enum_eq_same_name_different_cases": {
			input: `
					start @0
					  result bool
					  local enum<colors = .red>
					  local enum<colors = .red, .blue>
					  local bool
					  eq %2 %0 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"enum_eq_number": {
			input: `
					start @0
					  result bool
					  local enum<colors = .red, .green, .blue>
					  local 0
					  local bool
					  eq %2 %0 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"enum_lt": {
			input: `
					start @0
					  result bool
					  local enum<colors = .red, .green, .blue>
					  local enum<colors = .red, .green, .blue>
					  local bool
					  lt %2 %0 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"enum_add": {
			input: `
					start @0
					  result num
					  local enum<colors = .red, .green, .blue>
					  local enum<colors = .red, .green, .blue>
					  local num
					  add %2 %0 %1
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotNumber,
		},
		"enum_len": {
			input: `
					start @0
					  result num
					  local num
					  local enum<colors = .red, .green, .blue>
					  len %0 %1
					  exit %0
					end
				`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"enum_copy_different_enums": {
			input: `
					start @0
					  result num
					  local enum<colors = .red>
					  local enum<shades = .red>
					  copy %0 %1
					  local 0
					  exit %2
					end
				`,
			expected: shared.ErrRegistersNotSameKind,
		},
		"recursive_record_set_wrong_union": {
			input: `
					start @0
					  result num
					  local record<node = .value num, .next union<record<node>, none>>
					  local union<record<node = .value str, .next union<record<node>, none>>, none>
					  local 0
					  record_set %0 .next %1
					  exit %2
					end
				`,
			expected: shared.ErrRegisterNotRecordKind,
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

func Test_ir_Unreachable(t *testing.T) {
	input := `
		start @0
		  result num
		  unreachable
		end
	`

	l := NewLexer(input)
	program, err := Parse(l)
	require.NoError(t, err)
	program.Preprocess()
	err = program.Validate()
	require.NoError(t, err)
	assert.PanicsWithValue(t, shared.ErrUnreachable, func() { program.Run() })
}

func Test_ir_Panic(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected shared.ProgramPanic
	}{
		"panic_last_instruction": {
			input: `
					start @0
					  result num
					  local "boom"
					  panic %0
					end
				`,
			expected: shared.ProgramPanic{Message: "boom"},
		},
		"panic_after_to_str": {
			input: `
					start @0
					  result num
					  local 42
					  local str
					  to_str %1 %0
					  panic %1
					end
				`,
			expected: shared.ProgramPanic{Message: "42"},
		},
		"panic_branch_taken": {
			input: `
					start @0
					  result str
					  local true
					  local "boom"
					  local "ok"
					  jif %0 :fail :pass
					  :fail
					  panic %1
					  :pass
					  exit %2
					end
				`,
			expected: shared.ProgramPanic{Message: "boom"},
		},
		"str_set_multiple_code_points": {
			input: `
					start @0
					  result str
					  local "cat"
					  local 0
					  local "br"
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ProgramPanic{Message: shared.StrSetNotOneCodePoint},
		},
		"str_set_empty": {
			input: `
					start @0
					  result str
					  local "cat"
					  local 0
					  local ""
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ProgramPanic{Message: shared.StrSetNotOneCodePoint},
		},
		"str_set_multiple_code_points_one_glyph": {
			input: `
					start @0
					  result str
					  local "cat"
					  local 0
					  local "👍🏽"
					  str_set %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ProgramPanic{Message: shared.StrSetNotOneCodePoint},
		},
		"map_get_missing_key": {
			input: `
					start @0
					  result num
					  local map<str, num>
					  local "a"
					  local num
					  map_new %0
					  map_get %0 %2 %1
					  exit %2
					end
				`,
			expected: shared.ProgramPanic{Message: shared.MapKeyNotFound},
		},
		"map_set_nan_key": {
			input: `
					start @0
					  result num
					  local map<num, num>
					  local 0
					  local num
					  map_new %0
					  div %2 %1 %1
					  map_set %0 %2 %1
					  exit %1
					end
				`,
			expected: shared.ProgramPanic{Message: shared.MapKeyNaN},
		},
		"list_slice_from_negative": {
			input: `
					start @0
					  result list<num>
					  local list<num>
					  local 1
					  local 0
					  local 0
					  sub %2 %2 %1
					  list_new %0
					  list_add %0 %1
					  list_slice %0 %2 %3
					  exit %0
					end
				`,
			expected: shared.ProgramPanic{Message: shared.SliceOutOfRange},
		},
		"list_slice_to_past_end": {
			input: `
					start @0
					  result list<num>
					  local list<num>
					  local 1
					  local 0
					  local 1
					  list_new %0
					  list_add %0 %1
					  list_slice %0 %2 %3
					  exit %0
					end
				`,
			expected: shared.ProgramPanic{Message: shared.SliceOutOfRange},
		},
		"list_slice_from_after_to": {
			input: `
					start @0
					  result list<num>
					  local list<num>
					  local 1
					  local 2
					  local 0
					  list_new %0
					  list_add %0 %1
					  list_add %0 %1
					  list_add %0 %1
					  list_slice %0 %2 %3
					  exit %0
					end
				`,
			expected: shared.ProgramPanic{Message: shared.SliceOutOfRange},
		},
		"str_slice_to_past_end": {
			input: `
					start @0
					  result str
					  local "ab"
					  local 0
					  local 2
					  str_slice %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ProgramPanic{Message: shared.SliceOutOfRange},
		},
		"str_slice_from_negative": {
			input: `
					start @0
					  result str
					  local "ab"
					  local 0
					  local 0
					  local 1
					  sub %1 %1 %3
					  str_slice %0 %1 %2
					  exit %0
					end
				`,
			expected: shared.ProgramPanic{Message: shared.SliceOutOfRange},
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
			assert.PanicsWithValue(t, tc.expected, func() { program.Run() })
		})
	}
}

func Test_ir_CallFunctionNotSet(t *testing.T) {
	input := `
		start @0
		  result num
		  local func<num>
		  local num
		  call %1 %0
		  exit %1
		end
	`

	l := NewLexer(input)
	program, err := Parse(l)
	require.NoError(t, err)
	program.Preprocess()
	err = program.Validate()
	require.NoError(t, err)
	assert.PanicsWithValue(t, shared.ErrFunctionNotSet, func() { program.Run() })
}

func Test_ir_TailCallFunctionNotSet(t *testing.T) {
	input := `
		start @0
		  result num
		  local func<num>
		  tail_call %0
		end
	`

	l := NewLexer(input)
	program, err := Parse(l)
	require.NoError(t, err)
	program.Preprocess()
	err = program.Validate()
	require.NoError(t, err)
	assert.PanicsWithValue(t, shared.ErrFunctionNotSet, func() { program.Run() })
}

func Test_ir_TailCallConstantStack(t *testing.T) {
	previousMaxStack := debug.SetMaxStack(1 << 20)
	defer debug.SetMaxStack(previousMaxStack)

	input := `
		start @0
		  result str
		  local func<num, str>
		  local 100000
		  local str
		  func_new %0 @1
		  call %2 %0 %1
		  exit %2
		end

		start @1
		  result str
		  param num
		  parent @0
		  local 0
		  local bool
		  local "done"
		  local 1
		  local num
		  local func<num, str>
		  lte %2 %0 %1
		  jif %2 :base :recurse
		  :base
		  exit %3
		  :recurse
		  sub %5 %0 %4
		  outer_get %6 1 %0
		  tail_call %6 %5
		end
	`

	l := NewLexer(input)
	program, err := Parse(l)
	require.NoError(t, err)
	program.Preprocess()
	err = program.Validate()
	require.NoError(t, err)
	assert.Equal(t, "done", program.Run())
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

func Test_ir_ErrorIDInvalid(t *testing.T) {
	program := Program{Blocks: []BlockInfo{{
		ResultKind:   MakeKindError(),
		Declarations: []Value{MakeValueString("failed"), MakeValueError(nil)},
		Instructions: Instructions{MakeInstructionErrorNew(1, 0, -1), MakeInstructionExit(1)},
	}}}
	program.Preprocess()
	err := program.Validate()
	require.ErrorIs(t, err, shared.ErrErrorIDInvalid)
}

func Test_ir_ToNumberErrorIDInvalid(t *testing.T) {
	numberOrError := MakeKindUnion([]KindInfo{MakeKindNumber(), MakeKindError()})
	program := Program{Blocks: []BlockInfo{{
		ResultKind:   numberOrError,
		Declarations: []Value{MakeValueString("1"), {Kind: numberOrError}},
		Instructions: Instructions{MakeInstructionToNumber(1, 0, -1), MakeInstructionExit(1)},
	}}}
	program.Preprocess()
	err := program.Validate()
	require.ErrorIs(t, err, shared.ErrErrorIDInvalid)
}

func testExterns() map[string]ExternFunction {
	return map[string]ExternFunction{
		"str.length": {
			Kind: MakeKindFunction([]KindInfo{MakeKindString(), MakeKindNumber()}),
			Call: func(arg any) any { return float64(len(arg.(string))) },
		},
		"time.now": {
			Kind: MakeKindFunction([]KindInfo{MakeKindNumber()}),
			Call: func(arg any) any { return float64(42) },
		},
		"num.parse": {
			Kind: MakeKindFunction([]KindInfo{MakeKindString(), MakeKindUnion([]KindInfo{MakeKindNumber(), MakeKindError()})}),
			Call: func(arg any) any {
				if arg.(string) == "7" {
					return shared.UnionValue{Tag: 0, Value: float64(7)}
				}
				return shared.UnionValue{Tag: 1, Value: []any{[]any{0, "not a number", []any{}}}}
			},
		},
		"list.clear": {
			Kind: MakeKindFunction([]KindInfo{MakeKindList(MakeKindNumber()), MakeKindList(MakeKindNumber())}),
			Call: func(arg any) any {
				arg.([]any)[0] = float64(99)
				return []any{}
			},
		},
		"host.fail": {
			Kind: MakeKindFunction([]KindInfo{MakeKindNumber()}),
			Call: func(arg any) any { panic(shared.ProgramPanic{Message: "host failed"}) },
		},
	}
}

func Test_ir_Extern(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected any
	}{
		"extern_with_param": {
			input: `
					start @0
					  result num
					  local func<str, num>
					  local "hello"
					  local num
					  func_new %0 @1
					  call %2 %0 %1
					  exit %2
					end

					start @1
					  result num
					  param str
					  extern "str.length"
					end
				`,
			expected: float64(5),
		},
		"extern_no_param": {
			input: `
					start @0
					  result num
					  local func<num>
					  local num
					  func_new %0 @1
					  call %1 %0
					  exit %1
					end

					start @1
					  result num
					  extern "time.now"
					end
				`,
			expected: float64(42),
		},
		"extern_returns_value_union": {
			input: `
					start @0
					  result num
					  local func<str, union<num, err>>
					  local "7"
					  local union<num, err>
					  local num
					  func_new %0 @1
					  call %2 %0 %1
					  union_get %2 %3
					  exit %3
					end

					start @1
					  result union<num, err>
					  param str
					  extern "num.parse"
					end
				`,
			expected: float64(7),
		},
		"extern_returns_error_union": {
			input: `
					start @0
					  result str
					  local func<str, union<num, err>>
					  local "x"
					  local union<num, err>
					  local str
					  func_new %0 @1
					  call %2 %0 %1
					  to_str %3 %2
					  exit %3
					end

					start @1
					  result union<num, err>
					  param str
					  extern "num.parse"
					end
				`,
			expected: "not a number",
		},
		"extern_tail_call": {
			input: `
					start @0
					  result num
					  local func<num>
					  func_new %0 @1
					  tail_call %0
					end

					start @1
					  result num
					  extern "time.now"
					end
				`,
			expected: float64(42),
		},
		"extern_passed_as_arg": {
			input: `
					start @0
					  result num
					  local func<func<str, num>, num>
					  local func<str, num>
					  local num
					  func_new %0 @1
					  func_new %1 @2
					  call %2 %0 %1
					  exit %2
					end

					start @1
					  result num
					  parent @0
					  param func<str, num>
					  local "abc"
					  local num
					  call %2 %0 %1
					  exit %2
					end

					start @2
					  result num
					  param str
					  extern "str.length"
					end
				`,
			expected: float64(3),
		},
		"extern_arg_is_copied": {
			input: `
					start @0
					  result num
					  local func<list<num>, list<num>>
					  local list<num>
					  local 1
					  local list<num>
					  local 0
					  local num
					  func_new %0 @1
					  list_new %1
					  list_add %1 %2
					  call %3 %0 %1
					  list_get %1 %5 %4
					  exit %5
					end

					start @1
					  result list<num>
					  param list<num>
					  extern "list.clear"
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
			err = program.Link(testExterns())
			require.NoError(t, err)
			actual := program.Run()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_ir_LinkError(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected error
	}{
		"extern_not_found": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  extern "missing.fn"
					end
				`,
			expected: shared.ErrExternNotFound,
		},
		"extern_kind_mismatch": {
			input: `
					start @0
					  result num
					  local 1
					  exit %0
					end

					start @1
					  result num
					  param num
					  extern "str.length"
					end
				`,
			expected: shared.ErrExternKindMismatch,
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
			err = program.Link(testExterns())
			require.ErrorIs(t, err, tc.expected)
		})
	}
}

func Test_ir_ExternNotLinked(t *testing.T) {
	input := `
		start @0
		  result num
		  local func<num>
		  local num
		  func_new %0 @1
		  call %1 %0
		  exit %1
		end

		start @1
		  result num
		  extern "time.now"
		end
	`

	l := NewLexer(input)
	program, err := Parse(l)
	require.NoError(t, err)
	program.Preprocess()
	err = program.Validate()
	require.NoError(t, err)
	assert.PanicsWithValue(t, shared.ErrExternNotLinked, func() { program.Run() })
}

func Test_ir_ExternPanic(t *testing.T) {
	input := `
		start @0
		  result num
		  local func<num>
		  local num
		  func_new %0 @1
		  call %1 %0
		  exit %1
		end

		start @1
		  result num
		  extern "host.fail"
		end
	`

	l := NewLexer(input)
	program, err := Parse(l)
	require.NoError(t, err)
	program.Preprocess()
	err = program.Validate()
	require.NoError(t, err)
	err = program.Link(testExterns())
	require.NoError(t, err)
	assert.PanicsWithValue(t, shared.ProgramPanic{Message: "host failed"}, func() { program.Run() })
}

const routineDoubleBlock = `
					start @1
					  result num
					  param num
					  parent @0
					  local 2
					  mul %1 %0 %1
					  exit %1
					end
`

func Test_ir_Routine(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected any
	}{
		"spawn_wait": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local 3
					  local routine<num>
					  local num
					  func_new %0 @1
					  spawn %2 %0 %1
					  wait %3 %2
					  exit %3
					end
			` + routineDoubleBlock,
			expected: float64(6),
		},
		"spawn_no_param": {
			input: `
					start @0
					  result num
					  local func<num>
					  local routine<num>
					  local num
					  func_new %0 @1
					  spawn %1 %0
					  wait %2 %1
					  exit %2
					end

					start @1
					  result num
					  parent @0
					  local 7
					  exit %0
					end
			`,
			expected: float64(7),
		},
		"wait_list": {
			input: `
					start @0
					  result list<num>
					  local func<num, num>
					  local 1
					  local 2
					  local routine<num>
					  local routine<num>
					  local list<routine<num>>
					  local list<num>
					  func_new %0 @1
					  spawn %3 %0 %1
					  spawn %4 %0 %2
					  list_new %5
					  list_add %5 %3
					  list_add %5 %4
					  wait %6 %5
					  exit %6
					end
			` + routineDoubleBlock,
			expected: []any{float64(2), float64(4)},
		},
		"wait_tuple": {
			input: `
					start @0
					  result tuple<num, num>
					  local func<num, num>
					  local 1
					  local 2
					  local routine<num>
					  local tuple<routine<num>, num>
					  local tuple<num, num>
					  local 0
					  local 1
					  func_new %0 @1
					  spawn %3 %0 %1
					  tuple_new %4
					  tuple_set %4 %6 %3
					  tuple_set %4 %7 %2
					  wait %5 %4
					  exit %5
					end
			` + routineDoubleBlock,
			expected: []any{float64(2), float64(2)},
		},
		"wait_map": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local 5
					  local routine<num>
					  local map<str, routine<num>>
					  local map<str, num>
					  local "a"
					  local num
					  func_new %0 @1
					  spawn %2 %0 %1
					  map_new %3
					  map_set %3 %5 %2
					  wait %4 %3
					  map_get %4 %6 %5
					  exit %6
					end
			` + routineDoubleBlock,
			expected: float64(10),
		},
		"wait_union_retags": {
			input: `
					start @0
					  result union<none, num>
					  local func<num, num>
					  local 4
					  local routine<num>
					  local union<routine<num>, none>
					  local union<none, num>
					  func_new %0 @1
					  spawn %2 %0 %1
					  union_set %3 %2
					  wait %4 %3
					  exit %4
					end
			` + routineDoubleBlock,
			expected: shared.UnionValue{Tag: 1, Value: float64(8)},
		},
		"wait_union_flattens_routine_result_union": {
			input: `
					start @0
					  result union<str, num, none>
					  local func<union<num, none>>
					  local routine<union<num, none>>
					  local union<str, routine<union<num, none>>>
					  local union<str, num, none>
					  func_new %0 @1
					  spawn %1 %0
					  union_set %2 %1
					  wait %3 %2
					  exit %3
					end

					start @1
					  result union<num, none>
					  parent @0
					  local 9
					  local union<num, none>
					  union_set %1 %0
					  exit %1
					end
			`,
			expected: shared.UnionValue{Tag: 1, Value: float64(9)},
		},
		"routine_writes_parent_register": {
			input: `
					start @0
					  result num
					  local 0
					  local func<num>
					  local routine<num>
					  local num
					  func_new %1 @1
					  spawn %2 %1
					  wait %3 %2
					  exit %0
					end

					start @1
					  result num
					  parent @0
					  local 5
					  outer_set 1 %0 %0
					  exit %0
					end
			`,
			expected: float64(5),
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

func Test_ir_RoutineValidateError(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected error
	}{
		"spawn_not_function": {
			input: `
					start @0
					  result num
					  local 1
					  local routine<num>
					  spawn %1 %0
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotFunction,
		},
		"spawn_dest_not_routine": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local 3
					  local num
					  func_new %0 @1
					  spawn %2 %0 %1
					  exit %2
					end
			` + routineDoubleBlock,
			expected: shared.ErrRegisterNotRoutine,
		},
		"spawn_wrong_result_kind": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local 3
					  local routine<str>
					  func_new %0 @1
					  spawn %2 %0 %1
					  exit %1
					end
			` + routineDoubleBlock,
			expected: shared.ErrRegisterNotResultKind,
		},
		"spawn_arg_mismatch": {
			input: `
					start @0
					  result num
					  local func<num, num>
					  local routine<num>
					  func_new %0 @1
					  spawn %1 %0
					  exit %0
					end
			` + routineDoubleBlock,
			expected: shared.ErrCallArgMismatch,
		},
		"wait_wrong_kind": {
			input: `
					start @0
					  result num
					  local routine<num>
					  local str
					  wait %1 %0
					  exit %0
					end
				`,
			expected: shared.ErrRegisterNotWaitedKind,
		},
		"wait_list_wrong_kind": {
			input: `
					start @0
					  result num
					  local list<routine<num>>
					  local num
					  wait %1 %0
					  exit %1
					end
				`,
			expected: shared.ErrRegisterNotWaitedKind,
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

func Test_ir_RoutineMapKey(t *testing.T) {
	_, err := Parse(NewLexer(`
					start @0
					  result num
					  local map<routine<num>, num>
					  local 0
					  exit %1
					end
				`))
	require.ErrorIs(t, err, shared.ErrMapKeyKind)
}

func Test_ir_RoutinePanic(t *testing.T) {
	program, err := Parse(NewLexer(`
					start @0
					  result num
					  local func<num>
					  local routine<num>
					  local num
					  func_new %0 @1
					  spawn %1 %0
					  wait %2 %1
					  exit %2
					end

					start @1
					  result num
					  parent @0
					  local "boom"
					  panic %0
					end
				`))
	require.NoError(t, err)
	program.Preprocess()
	require.NoError(t, program.Validate())
	assert.PanicsWithValue(t, shared.ProgramPanic{Message: "boom"}, func() { program.Run() })
}

func Test_ir_RecordModules(t *testing.T) {
	input := `
		start @0
		  result record<point "a.tarn" = .x num, .y "b.tarn" str, .next list<record<point "a.tarn">>>
		  local record<point "a.tarn" = .x num, .y "b.tarn" str, .next list<record<point "a.tarn">>>
		  local union<record<point "a.tarn" = .x num>, record<point "b.tarn" = .x num>>
		  exit %0
		end
	`

	program, err := Parse(NewLexer(input))
	require.NoError(t, err)
	program.Preprocess()
	require.NoError(t, program.Validate())

	record := program.Blocks[0].Declarations[0].Kind
	assert.Equal(t, "a.tarn", record.Module)
	assert.Equal(t, "a.tarn", record.Params[0].FieldOwner)
	assert.Equal(t, "b.tarn", record.Params[1].FieldOwner)
	assert.Equal(t, record.Params, record.Params[2].Params[0].Params)

	union := program.Blocks[0].Declarations[1].Kind
	assert.False(t, IsSameKind(union.Params[0], union.Params[1]))
}

func Test_ir_IsSameKindRecordModules(t *testing.T) {
	record := func(module, owner string, public bool) KindInfo {
		field := MakeKindNumber()
		field.FieldName, field.FieldOwner, field.Public = "x", owner, public
		kind := MakeKindRecord("point", []KindInfo{field})
		kind.Module = module
		return kind
	}

	assert.True(t, IsSameKind(record("a", "a", false), record("a", "a", true)))
	assert.False(t, IsSameKind(record("a", "a", false), record("b", "a", false)))
	assert.False(t, IsSameKind(record("a", "a", false), record("a", "b", false)))
}

func Test_ir_RecordModuleErrors(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected error
	}{
		"back_reference_to_another_module": {
			input: `
				start @0
				  result record<node "a.tarn" = .next list<record<node "b.tarn">>>
				  local record<node "a.tarn" = .next list<record<node "b.tarn">>>
				  exit %0
				end
			`,
			expected: shared.ErrRecordUnknownReference,
		},
		"copy_between_modules": {
			input: `
				start @0
				  result record<point "a.tarn" = .x num>
				  local record<point "b.tarn" = .x num>
				  local record<point "a.tarn" = .x num>
				  copy %0 %1
				  exit %0
				end
			`,
			expected: shared.ErrRegistersNotSameKind,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			program, err := Parse(NewLexer(tc.input))
			if err == nil {
				program.Preprocess()
				err = program.Validate()
			}
			require.ErrorIs(t, err, tc.expected)
		})
	}
}
