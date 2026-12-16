package sdk

import (
	"testing"

	"github.com/fletcharoo/tarn/go/internal/frontend"
	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Run(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected any
	}{
		"lambda_argument": {
			input: `
				apply function<f function<x number -> number>, x number -> number> = [f(x)]
				apply(function<x number -> number>[x * 2], 5)
				`,
			expected: float64(10),
		},
		"lambda_returned": {
			input: `
				double function<-> function<x number -> number>> = [
					function<x number -> number>[x * 2]
				]
				double()(4)
				`,
			expected: float64(8),
		},
		"lambda_immediately_called": {
			input:    `function<x number -> number>[x + 1](4)`,
			expected: float64(5),
		},
		"lambda_captures": {
			input: `
				add function<n number -> function<x number -> number>> = [
					function<x number -> number>[x + n]
				]
				add(3)(4)
				`,
			expected: float64(7),
		},
		"lambda_multiple_params": {
			input: `
				apply function<f function<a number, b number -> number>, a number, b number -> number> = [f(a, b)]
				apply(function<a number, b number -> number>[a - b], 7, 2)
				`,
			expected: float64(5),
		},
		"lambda_no_params": {
			input: `
				call function<f function<-> number> -> number> = [f()]
				call(function<-> number>[42])
				`,
			expected: float64(42),
		},
		"lambda_generic_argument": {
			input: `
				apply function<f function<x *T -> *T>, x *T -> *T> = [f(x)]
				apply(function<x number -> number>[x + 1], 4)
				`,
			expected: float64(5),
		},
		"lambda_mutable_param": {
			input: `
				run function<f function<x mutable number -> number> -> number> = [f(2)]
				run(function<x mutable number -> number>[
					x = x + 1
					x
				])
				`,
			expected: float64(3),
		},
		"compound_plus_assign": {
			input: `
				a mutable = 1
				a += 2
				a
				`,
			expected: float64(3),
		},
		"compound_minus_assign": {
			input: `
				a mutable = 5
				a -= 2
				a
				`,
			expected: float64(3),
		},
		"compound_multiply_assign": {
			input: `
				a mutable = 3
				a *= 4
				a
				`,
			expected: float64(12),
		},
		"compound_divide_assign": {
			input: `
				a mutable = 8
				a /= 2
				a
				`,
			expected: float64(4),
		},
		"compound_integer_divide_assign": {
			input: `
				a mutable = 7
				a //= 2
				a
				`,
			expected: float64(3),
		},
		"compound_remainder_assign": {
			input: `
				a mutable = 7
				a %= 4
				a
				`,
			expected: float64(3),
		},
		"compound_modulo_assign": {
			input: `
				a mutable = 7
				a %%= 4
				a
				`,
			expected: float64(3),
		},
		"compound_concat_assign": {
			input: `
				a mutable = "hello"
				a ..= " world"
				a
				`,
			expected: "hello world",
		},
		"increment_variable": {
			input: `
				a mutable = 1
				a++
				a
				`,
			expected: float64(2),
		},
		"decrement_variable": {
			input: `
				a mutable = 5
				a--
				a
				`,
			expected: float64(4),
		},
		"increment_index": {
			input: `
				xs mutable = {1, 2}
				xs.(0)++
				xs.(0)
				`,
			expected: float64(2),
		},
		"increment_field": {
			input: `
				point record = [x number]
				p mutable point = {x=1}
				p.x++
				p.x
				`,
			expected: float64(2),
		},
		"compound_index_assign": {
			input: `
				xs mutable = {1, 2}
				xs.(0) += 5
				xs.(0)
				`,
			expected: float64(6),
		},
		"compound_field_assign": {
			input: `
				point record = [x number]
				p mutable point = {x=1}
				p.x += 2
				p.x
				`,
			expected: float64(3),
		},
		"slice_list_middle": {
			input: `
				xs = {10, 20, 30, 40}
				xs.(1 to 2)
				`,
			expected: []any{float64(20), float64(30)},
		},
		"slice_list_full": {
			input: `
				xs = {10, 20, 30}
				xs.(0 to length(xs) - 1)
				`,
			expected: []any{float64(10), float64(20), float64(30)},
		},
		"slice_list_empty": {
			input: `
				xs = {10, 20}
				xs.(2 to 1)
				`,
			expected: []any{},
		},
		"slice_list_single": {
			input: `
				{10, 20, 30}.(2 to 2)
				`,
			expected: []any{float64(30)},
		},
		"slice_string": {
			input: `
				"hello".(1 to 3)
				`,
			expected: "ell",
		},
		"slice_string_code_points": {
			input: `
				"héllo👍".(1 to 5)
				`,
			expected: "éllo👍",
		},
		"slice_string_empty": {
			input: `
				"abc".(0 to -1)
				`,
			expected: "",
		},
		"slice_variable_bounds": {
			input: `
				xs = {1, 2, 3, 4}
				from = 1
				last = 3
				xs.(from to last - 1)
				`,
			expected: []any{float64(2), float64(3)},
		},
		"slice_leaves_source_unchanged": {
			input: `
				xs mutable = {1, 2, 3}
				ys mutable = xs.(0 to 1)
				ys.(0) = 9
				xs .. ys
				`,
			expected: []any{float64(1), float64(2), float64(3), float64(9), float64(2)},
		},
		"slice_piped": {
			input: `
				twice function<xs list<number> -> list<number>> = [xs..xs]
				{1, 2}:twice().(1 to 2)
				`,
			expected: []any{float64(2), float64(1)},
		},
		"slice_generic": {
			input: `
				firstTwo function<xs list<*T> -> list<*T>> = [xs.(0 to 1)]
				firstTwo({"a", "b", "c"})
				`,
			expected: []any{"a", "b"},
		},
		"slice_nested": {
			input: `
				{{1, 2}, {3, 4}}.(1 to 1).(0).(0 to 0)
				`,
			expected: []any{float64(3)},
		},
		"generic_identity": {
			input: `
				identity function<v *T -> *T> = [v]
				identity(5)
				`,
			expected: float64(5),
		},
		"generic_two_types": {
			input: `
				identity function<v *T -> *T> = [v]
				tostring(identity(5)) .. identity("a")
				`,
			expected: "5a",
		},
		"generic_sort_with_helper": {
			input: `
				sort function<xs list<*T>, less function<a *T, b *T -> bool> -> list<*T>> = [
					sorted mutable list<*T>
					each _, x in xs [
						smaller mutable list<*T>
						larger mutable list<*T>
						each _, s in sorted [
							match less(s, x) [
								true (smaller = smaller .. {s})
								false (larger = larger .. {s})
							]
						]
						sorted = smaller .. {x} .. larger
					]
					sorted
				]
				lessNumber function<a number, b number -> bool> = [a < b]
				{3, 1, 2}:sort(lessNumber)
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"generic_map_binds_output_var": {
			input: `
				map function<xs list<*T>, f function<x *T -> *R> -> list<*R>> = [
					result mutable list<*R>
					each _, x in xs [
						result = result .. {f(x)}
					]
					result
				]
				label function<n number -> string> = [tostring(n) .. "!"]
				{1, 2}:map(label)
				`,
			expected: []any{"1!", "2!"},
		},
		"generic_map_key": {
			input: `
				keyed function<k *T -> map<*T, number>> = [
					m mutable map<*T, number>
					m.(k) = 1
					m
				]
				match keyed("a").("a") [
					n number n
					missing none 0
				]
				`,
			expected: float64(1),
		},
		"generic_infer_from_declaration": {
			input: `
				empty function<-> list<*T>> = [
					xs list<*T>
					xs
				]
				names list<string> = empty()
				names .. {"a"}
				`,
			expected: []any{"a"},
		},
		"generic_infer_from_arg": {
			input: `
				empty function<-> list<*T>> = [
					xs list<*T>
					xs
				]
				count function<xs list<number> -> number> = [length(xs)]
				count(empty())
				`,
			expected: float64(0),
		},
		"generic_infer_from_return": {
			input: `
				empty function<-> list<*T>> = [
					xs list<*T>
					xs
				]
				f function<-> list<string>> = [empty()]
				length(f())
				`,
			expected: float64(0),
		},
		"generic_same_types_share_instance": {
			input: `
				identity function<v *T -> *T> = [v]
				identity(1) + identity(2)
				`,
			expected: float64(3),
		},
		"generic_recursion": {
			input: `
				repeat function<v *T, n number -> list<*T>> = [
					match n [
						0 {v}
						_ {v} .. repeat(v, n - 1)
					]
				]
				repeat("a", 2)
				`,
			expected: []any{"a", "a", "a"},
		},
		"generic_tail_call": {
			input: `
				last function<v *T, n number -> *T> = [
					match n [
						0 v
						_ last(v, n - 1)
					]
				]
				last("a", 100000)
				`,
			expected: "a",
		},
		"generic_closure_capture": {
			input: `
				suffix mutable = "!"
				shout function<v *T -> string> = [tostring(v) .. suffix]
				suffix = "?"
				shout(1)
				`,
			expected: "1?",
		},
		"generic_call_in_match_arm": {
			input: `
				identity function<v *T -> *T> = [v]
				flag = true
				a = match flag [
					true identity(1)
					false 2
				]
				a + identity(3)
				`,
			expected: float64(4),
		},
		"generic_call_in_loop": {
			input: `
				identity function<v *T -> *T> = [v]
				sum mutable = 0
				each _, n in {1, 2, 3} [
					sum = sum + identity(n)
				]
				sum
				`,
			expected: float64(6),
		},
		"generic_call_in_nested_function": {
			input: `
				identity function<v *T -> *T> = [v]
				f function<n number -> number> = [identity(n) + 1]
				g function<s string -> string> = [identity(s)]
				g(tostring(f(1)))
				`,
			expected: "2",
		},
		"generic_calls_generic": {
			input: `
				identity function<v *T -> *T> = [v]
				pair function<v *T -> tuple<*T, *T>> = [(identity(v), identity(v))]
				pair("a")
				`,
			expected: []any{"a", "a"},
		},
		"generic_nested_generic": {
			input: `
				outer function<v *T -> list<*T>> = [
					wrap function<w *U -> list<*U>> = [{w}]
					wrap(v)
				]
				outer(1)
				`,
			expected: []any{float64(1)},
		},
		"generic_pipe": {
			input: `
				twice function<v *T -> list<*T>> = [{v, v}]
				"a":twice()
				`,
			expected: []any{"a", "a"},
		},
		"generic_tuple_spread": {
			input: `
				swap function<a *T, b *R -> tuple<*R, *T>> = [(b, a)]
				swap((1, "a"))
				`,
			expected: []any{"a", float64(1)},
		},
		"generic_union_output": {
			input: `
				errEmpty error = "empty"
				first function<xs list<*T> -> *T or error> = [
					match length(xs) [
						0 errEmpty
						_ xs.(0)
					]
				]
				match first({"a"}) [
					s string s
					e error "error"
				]
				`,
			expected: "a",
		},
		"generic_union_flatten": {
			input: `
				errEmpty error = "empty"
				errBad error = "bad"
				first function<xs list<*T> -> *T or error> = [
					match length(xs) [
						0 errEmpty
						_ xs.(0)
					]
				]
				results list<number or error> = {errBad}
				match first(results) [
					n number "number"
					e error match [
						e == errBad "bad"
						_ "other"
					]
				]
				`,
			expected: "bad",
		},
		"generic_union_flatten_propagate": {
			input: `
				errBad error = "bad"
				first function<xs list<*T> -> *T or error> = [xs.(0)]
				f function<-> number or error> = [
					n = first({1})?
					n + 1
				]
				match f() [
					n number n
					e error 0
				]
				`,
			expected: float64(2),
		},
		"generic_success_propagate_union": {
			input: `
				errBad error = "bad"
				pass function<x *T, v *T or error -> *T or error> = [v!]
				r1 number or error = pass(1, 5)
				r2 number or error = pass(1, errBad)
				match r1 [
					n number match r2 [
						n2 number n + n2
						e2 error n
					]
					e error 0
				]
				`,
			expected: float64(5),
		},
		"generic_success_propagate_plain_value": {
			input: `
				head function<xs list<*T> -> list<*T> or error> = [xs!]
				match head({1, 2}) [
					xs list<number> length(xs)
					e error 0
				]
				`,
			expected: float64(2),
		},
		"generic_tostring": {
			input: `
				show function<v *T -> string> = [tostring(v)]
				show({1, 2})
				`,
			expected: "{1, 2}",
		},
		"generic_error_ids_shared_across_instances": {
			input: `
				fail function<v *T -> error> = [
					errInner error = "inner"
					errInner
				]
				fail(1) == fail("a")
				`,
			expected: true,
		},
		"enum_case_value": {
			input: `
				colors enum = [ red green blue ]
				colors.blue
				`,
			expected: 2,
		},
		"enum_multiline_definition": {
			input: `
				colors enum = [
					red
					green
				]
				tostring(colors.green)
				`,
			expected: "colors.green",
		},
		"enum_typed_binding": {
			input: `
				colors enum = [ red green blue ]
				c colors = colors.green
				tostring(c)
				`,
			expected: "colors.green",
		},
		"enum_declaration_first_case": {
			input: `
				colors enum = [ red green blue ]
				c colors
				tostring(c)
				`,
			expected: "colors.red",
		},
		"enum_mutable_reassign": {
			input: `
				colors enum = [ red green blue ]
				c mutable colors = colors.red
				c = colors.blue
				tostring(c)
				`,
			expected: "colors.blue",
		},
		"enum_equal": {
			input: `
				colors enum = [ red green ]
				colors.red == colors.red
				`,
			expected: true,
		},
		"enum_not_equal": {
			input: `
				colors enum = [ red green ]
				colors.red != colors.green
				`,
			expected: true,
		},
		"enum_tostring_list": {
			input: `
				colors enum = [ red green blue ]
				tostring({colors.red, colors.blue})
				`,
			expected: "{colors.red, colors.blue}",
		},
		"enum_tostring_record": {
			input: `
				colors enum = [ red green ]
				paint record = [color colors]
				p paint = {color=colors.green}
				tostring(p)
				`,
			expected: "paint{color=colors.green}",
		},
		"enum_record_field": {
			input: `
				colors enum = [ red green ]
				paint record = [color colors]
				p paint = {color=colors.green}
				p.color == colors.green
				`,
			expected: true,
		},
		"enum_function_param_and_result": {
			input: `
				colors enum = [ red green ]
				flip function<c colors -> colors> = [
					match c [
						colors.red colors.green
						colors.green colors.red
					]
				]
				tostring(flip(colors.red))
				`,
			expected: "colors.green",
		},
		"enum_union_member": {
			input: `
				colors enum = [ red green ]
				v colors or number = colors.green
				match v [
					c colors tostring(c)
					n number tostring(n)
				]
				`,
			expected: "colors.green",
		},
		"enum_map_key": {
			input: `
				colors enum = [ red green ]
				m = {(colors.red) = "stop", (colors.green) = "go"}
				match m.(colors.green) [
					s string s
					missing none "missing"
				]
				`,
			expected: "go",
		},
		"enum_match_all_cases": {
			input: `
				colors enum = [ red green blue ]
				c colors = colors.blue
				match c [
					colors.red "stop"
					colors.green "go"
					colors.blue "wait"
				]
				`,
			expected: "wait",
		},
		"enum_match_default": {
			input: `
				colors enum = [ red green blue ]
				match colors.green [
					colors.red "stop"
					_ "other"
				]
				`,
			expected: "other",
		},
		"enum_match_type_arm": {
			input: `
				colors enum = [ red green ]
				match colors.green [
					c colors tostring(c)
				]
				`,
			expected: "colors.green",
		},
		"enum_match_tail_position": {
			input: `
				colors enum = [ red green ]
				name function<c colors -> string> = [
					match c [
						colors.red "red"
						colors.green "green"
					]
				]
				name(colors.green)
				`,
			expected: "green",
		},
		"enum_match_piped": {
			input: `
				colors enum = [ red green ]
				colors.red:match [
					colors.red "stop"
					colors.green "go"
				]
				`,
			expected: "stop",
		},
		"match_number": {
			input: `
				match 2 [
					0 "zero"
					2 "two"
					_ "other"
				]
				`,
			expected: "two",
		},
		"match_default": {
			input: `
				match 5 [
					0 "zero"
					1 "one"
					_ "other"
				]
				`,
			expected: "other",
		},
		"match_string": {
			input: `
				match "b" [
					"a" 1
					"b" 2
					_ 3
				]
				`,
			expected: float64(2),
		},
		"match_bool_true": {
			input: `
				b = true
				match b [
					true "yes"
					false "no"
				]
				`,
			expected: "yes",
		},
		"match_bool_false": {
			input: `
				b = false
				match b [
					true "yes"
					false "no"
				]
				`,
			expected: "no",
		},
		"match_guard": {
			input: `
				big = false
				small = true
				match [
					big "big"
					small "small"
					_ "none"
				]
				`,
			expected: "small",
		},
		"match_guard_default": {
			input: `
				big = false
				match [
					big "big"
					_ "none"
				]
				`,
			expected: "none",
		},
		"match_assign": {
			input: `
				x = match 1 [
					1 10
					_ 20
				]
				x + 1
				`,
			expected: float64(11),
		},
		"match_in_operation": {
			input: `
				1 + match 2 [
					2 3
					_ 4
				]
				`,
			expected: float64(4),
		},
		"match_nested": {
			input: `
				match 1 [
					1 match 2 [
						2 "a"
						_ "b"
					]
					_ "c"
				]
				`,
			expected: "a",
		},
		"match_arm_block": {
			input: `
				match 1 [
					1 (y = 2; y * 3)
					_ 0
				]
				`,
			expected: float64(6),
		},
		"match_guard_arm_block_next_line": {
			input: `
				f function<n number -> bool> = [n > 0]
				x mutable = 0
				r = match [
					f(1)
					(
						x = 2
						x = x + 4
					)
					_ 0
				]
				(r, x)
				`,
			expected: []any{float64(6), float64(6)},
		},
		"match_default_arm_block_next_line": {
			input: `
				f function<n number -> bool> = [n > 0]
				match [
					f(0)
					(
						y = 1
						y
					)
					_
					(
						z = 2
						z + 3
					)
				]
				`,
			expected: float64(5),
		},
		"match_arm_mutates_outer": {
			input: `
				x mutable = 0
				match 2 [
					1 (x = 5)
					_ (x = 6)
				]
				x
				`,
			expected: float64(6),
		},
		"match_list_result": {
			input: `
				match 1 [
					1 {1, 2}
					_ {3, 4}
				].(1)
				`,
			expected: float64(2),
		},
		"match_one_line": {
			input:    `match 1 [_ "other"]`,
			expected: "other",
		},
		"string_index_ascii": {
			input:    `"hello".(1)`,
			expected: "e",
		},
		"string_index_multibyte": {
			input:    `"héllo".(1)`,
			expected: "é",
		},
		"string_index_emoji": {
			input:    `"a👍b".(1)`,
			expected: "👍",
		},
		"string_index_variable": {
			input: `
				s = "héllo"
				i = 4
				s.(i)
				`,
			expected: "o",
		},
		"string_index_length": {
			input:    `length("héllo".(1))`,
			expected: float64(1),
		},
		"string_index_concat": {
			input:    `"abc".(2).."abc".(0)`,
			expected: "ca",
		},
		"string_index_equal": {
			input:    `"abc".(1) == "b"`,
			expected: true,
		},
		"string_index_match": {
			input: `
				match "héllo".(1) [
					"é" "accent"
					_ "other"
				]
				`,
			expected: "accent",
		},
		"string_index_set": {
			input: `
				s mutable = "cat"
				s.(0) = "b"
				s
				`,
			expected: "bat",
		},
		"string_index_set_multibyte": {
			input: `
				s mutable = "héllo"
				s.(1) = "e"
				s.(4) = "ö"
				s
				`,
			expected: "hellö",
		},
		"string_index_set_in_list": {
			input: `
				names mutable = {"kirk", "picard"}
				names.(0).(0) = "K"
				names.(0)
				`,
			expected: "Kirk",
		},
		"string_index_set_in_tuple": {
			input: `
				t mutable = (1, "cat")
				t.(1).(0) = "h"
				t.(1)
				`,
			expected: "hat",
		},
		"each_string_values": {
			input: `
				out mutable = ""
				each _, c in "héllo" [
					out = c..out
				]
				out
				`,
			expected: "olléh",
		},
		"each_string_indexes": {
			input: `
				out mutable = ""
				each i, c in "abc" [
					out = out..c..tostring(i)
				]
				out
				`,
			expected: "a0b1c2",
		},
		"each_string_emoji_count": {
			input: `
				count mutable = 0
				each _, _ in "a👍🏽b" [
					count = count + 1
				]
				count
				`,
			expected: float64(4),
		},
		"each_string_empty": {
			input: `
				count mutable = 0
				each _, _ in "" [
					count = count + 1
				]
				count
				`,
			expected: float64(0),
		},
		"each_string_piped": {
			input: `
				out mutable = ""
				"abc":each _, c [
					out = c..out
				]
				out
				`,
			expected: "cba",
		},
		"each_list_values": {
			input: `
				sum mutable = 0
				each _, value in {1, 2, 3} [
					sum = sum + value
				]
				sum
				`,
			expected: float64(6),
		},
		"each_list_indexes": {
			input: `
				sum mutable = 0
				each i, _ in {5, 5, 5} [
					sum = sum + i
				]
				sum
				`,
			expected: float64(3),
		},
		"each_list_strings": {
			input: `
				s mutable = ""
				each _, name in {"a", "b", "c"} [
					s = s .. name
				]
				s
				`,
			expected: "abc",
		},
		"each_list_variable": {
			input: `
				l = {1, 2}
				sum mutable = 0
				each _, value in l [sum = sum + value]
				sum
				`,
			expected: float64(3),
		},
		"each_list_of_lists": {
			input: `
				sum mutable = 0
				each _, l in {{1, 2}, {3}} [
					sum = sum + l.(0)
				]
				sum
				`,
			expected: float64(4),
		},
		"each_range": {
			input: `
				sum mutable = 0
				each i in 0 to 5 [
					sum = sum + i
				]
				sum
				`,
			expected: float64(15),
		},
		"each_range_empty": {
			input: `
				count mutable = 0
				each i in 5 to 0 [
					count = count + 1
				]
				count
				`,
			expected: float64(0),
		},
		"each_nested": {
			input: `
				sum mutable = 0
				each i in 1 to 3 [
					each j in 1 to 2 [
						sum = sum + (i * j)
					]
				]
				sum
				`,
			expected: float64(18),
		},
		"match_mixed_arms_first": {
			input: `
				match 1 [
					1 "one"
					_ 0
				]
				`,
			expected: shared.UnionValue{Tag: 0, Value: "one"},
		},
		"match_mixed_arms_default": {
			input: `
				match 2 [
					1 "one"
					_ 0
				]
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(0)},
		},
		"match_mixed_arms_flatten_union": {
			input: `
				x = match 1 [
					1 tonumber("5")
					_ "none"
				]
				match x [
					n number n * 2
					s string 0
					e error -1
				]
				`,
			expected: float64(10),
		},
		"match_mixed_arms_duplicate_kinds": {
			input: `
				x = match 2 [
					1 1
					2 tonumber("7")
					_ 3
				]
				y number or error = x
				y
				`,
			expected: shared.UnionValue{Tag: 0, Value: float64(7)},
		},
		"match_mixed_arms_never_arm": {
			input: `
				r = match 1 [
					0 panic("zero")
					1 "a"
					_ true
				]
				match r [
					s string 1
					b bool 2
				]
				`,
			expected: float64(1),
		},
		"match_mixed_arms_guard": {
			input: `
				n = 5
				match [
					n < 0 "negative"
					_ n
				]
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(5)},
		},
		"match_mixed_arms_type_match": {
			input: `
				x = match 2 [
					1 "a"
					_ 2
				]
				match x [
					s string s
					n number tostring(n)
				]
				`,
			expected: "2",
		},
		"tail_match_mixed_arms": {
			input: `
				f function<n number -> number or string> = [
					match n [
						0 "zero"
						_ n
					]
				]
				(f(0), f(3))
				`,
			expected: []any{shared.UnionValue{Tag: 0, Value: "zero"}, shared.UnionValue{Tag: 1, Value: float64(3)}},
		},
		"union_widen_annotated_binding": {
			input: `
				v number or string or bool = match 2 [
					1 "a"
					_ 2
				]
				v
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(2)},
		},
		"union_widen_tail_call": {
			input: `
				g function<-> number or error> = [tonumber("4")]
				f function<-> number or string or error> = [g()]
				f()
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(4)},
		},
		"union_widen_argument": {
			input: `
				f function<v number or string or bool -> number> = [
					match v [
						b bool 0
						n number n
						s string 2
					]
				]
				x number or string = "hi"
				f(x)
				`,
			expected: float64(2),
		},
		"union_widen_record_field": {
			input: `
				item record = [value number or string or bool]
				x number or string = "a"
				i item = {value=x}
				i.value
				`,
			expected: shared.UnionValue{Tag: 0, Value: "a"},
		},
		"union_widen_mutable_reassign": {
			input: `
				v mutable number or string or bool = true
				x number or string = 3
				v = x
				v
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(3)},
		},
		"record_literal_in_typed_list": {
			input: `
				point record = [x number]
				ps list<point> = {{x=1}}
				ps.(0).x
				`,
			expected: float64(1),
		},
		"record_literal_in_typed_tuple": {
			input: `
				point record = [x number]
				t tuple<point, number> = ({x=1}, 2)
				t.(0).x
				`,
			expected: float64(1),
		},
		"union_widen_list_literal_member": {
			input: `
				l list<string or number> = {"a", 1}
				l
				`,
			expected: []any{shared.UnionValue{Tag: 0, Value: "a"}, shared.UnionValue{Tag: 1, Value: float64(1)}},
		},
		"union_widen_list_literal_superset": {
			input: `
				x number or string = 3
				l list<number or string or bool> = {x, true}
				l
				`,
			expected: []any{shared.UnionValue{Tag: 1, Value: float64(3)}, shared.UnionValue{Tag: 2, Value: true}},
		},
		"union_widen_nested_list_literal": {
			input: `
				l list<list<number or string>> = {{1}, {"a"}}
				l.(1)
				`,
			expected: []any{shared.UnionValue{Tag: 0, Value: "a"}},
		},
		"union_widen_tuple_literal": {
			input: `
				x number or string = "a"
				t tuple<number, number or string or bool> = (1, x)
				t
				`,
			expected: []any{float64(1), shared.UnionValue{Tag: 0, Value: "a"}},
		},
		"union_widen_tuple_literal_return": {
			input: `
				f function<-> tuple<number, number or string>> = [(1, 2)]
				f()
				`,
			expected: []any{float64(1), shared.UnionValue{Tag: 1, Value: float64(2)}},
		},
		"union_widen_list_literal_argument": {
			input: `
				f function<l list<number or string> -> number> = [length(l)]
				f({1, "a", 2})
				`,
			expected: float64(3),
		},
		"union_widen_list_literal_map_value": {
			input: `
				m map<string, list<number or string>> = {"k" = {1, "a"}}
				length(m)
				`,
			expected: float64(1),
		},
		"union_widen_list_literal_record_field": {
			input: `
				item record = [values list<number or string>]
				i item = {values={1, "a"}}
				i.values
				`,
			expected: []any{shared.UnionValue{Tag: 1, Value: float64(1)}, shared.UnionValue{Tag: 0, Value: "a"}},
		},
		"union_widen_list_set_tuple_literal": {
			input: `
				crew mutable list<tuple<string, number or string>> = {("Picard", 55)}
				crew.(0) = ("Kirk", "unknown")
				crew.(0)
				`,
			expected: []any{"Kirk", shared.UnionValue{Tag: 0, Value: "unknown"}},
		},
		"union_widen_concat_right_list_literal": {
			input: `
				x number or string = 3
				l list<number or string or bool> = {true}
				l .. {x}
				`,
			expected: []any{shared.UnionValue{Tag: 2, Value: true}, shared.UnionValue{Tag: 1, Value: float64(3)}},
		},
		"union_widen_concat_left_list_literal": {
			input: `
				x number or string = 3
				l list<number or string or bool> = {true}
				{x} .. l
				`,
			expected: []any{shared.UnionValue{Tag: 1, Value: float64(3)}, shared.UnionValue{Tag: 2, Value: true}},
		},
		"each_result_last_value": {
			input: `
				each i in 1 to 3 [
					i * 2
				]
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(6)},
		},
		"none_value": {
			input: `
				none
				`,
			expected: shared.NoneValue{},
		},
		"none_tostring": {
			input: `
				tostring(none)
				`,
			expected: "none",
		},
		"none_annotation": {
			input: `
				n none = none
				n
				`,
			expected: shared.NoneValue{},
		},
		"none_equal": {
			input: `
				none == none
				`,
			expected: true,
		},
		"none_union_holds_none": {
			input: `
				x string or none = none
				match x [
					s string s
					n none "unknown"
				]
				`,
			expected: "unknown",
		},
		"none_union_holds_string": {
			input: `
				x string or none = "hi"
				match x [
					s string s
					n none "unknown"
				]
				`,
			expected: "hi",
		},
		"none_union_tostring": {
			input: `
				x string or none = none
				tostring(x)
				`,
			expected: "none",
		},
		"none_function_result": {
			input: `
				f function<n number -> none> = [none]
				f(1)
				`,
			expected: shared.NoneValue{},
		},
		"none_or_error_result": {
			input: `
				errTooBig error = "too big"
				passed none or error = none
				failed none or error = errTooBig
				check function<n number -> none or error> = [
					match [
						n < 10 passed
						_ failed
					]
				]
				(tostring(check(1)), tostring(check(20)))
				`,
			expected: []any{"none", "too big"},
		},
		"none_question_mark_keeps_none": {
			input: `
				f function<-> none or error> = [none]
				g function<-> none or error> = [f()?]
				tostring(g())
				`,
			expected: "none",
		},
		"none_list": {
			input: `
				l list<none> = {none, none}
				tostring(l)
				`,
			expected: "{none, none}",
		},
		"none_map_values": {
			input: `
				s map<string, none> = {"a" = none, "b" = none}
				length(s)
				`,
			expected: float64(2),
		},
		"each_empty_string": {
			input: `
				each _, c in "" [c]
				`,
			expected: shared.UnionValue{Tag: 1, Value: shared.NoneValue{}},
		},
		"each_range_empty_result_none": {
			input: `
				each i in 3 to 1 [i]
				`,
			expected: shared.UnionValue{Tag: 0, Value: shared.NoneValue{}},
		},
		"each_body_none": {
			input: `
				each i in 1 to 3 [none]
				`,
			expected: shared.NoneValue{},
		},
		"each_body_never_zero_iterations": {
			input: `
				each i in 3 to 1 [panic("x")]
				`,
			expected: shared.NoneValue{},
		},
		"each_body_contains_none": {
			input: `
				each i in 1 to 2 [
					v number or none = i
					v
				]
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(2)},
		},
		"each_nested_resets_ran": {
			input: `
				results mutable list<string> = {"start"}
				each i in 1 to 2 [
					r = each j in i to 1 [j]
					results = results..{tostring(r)}
				]
				results
				`,
			expected: []any{"start", "1", "none"},
		},
		"each_typed_tail": {
			input: `
				f function<n number -> number or none> = [each i in 1 to n [i]]
				(tostring(f(0)), tostring(f(3)))
				`,
			expected: []any{"none", "3"},
		},
		"each_result_binding": {
			input:    `each i in 1 to 3 [i]`,
			expected: shared.UnionValue{Tag: 1, Value: float64(3)},
		},
		"each_match_body": {
			input: `
				count mutable = 0
				each i in 1 to 4 [
					count = count + match i [
						2 1
						4 1
						_ 0
					]
				]
				count
				`,
			expected: float64(2),
		},
		"break_range_last_completed": {
			input: `
				r = each i in 1 to 10 [
					match [
						i == 4 break
						_ i * 10
					]
				]
				tostring(r)
				`,
			expected: "30",
		},
		"break_list_last_completed": {
			input: `
				r = each _, v in {"a", "b", "c"} [
					match v [
						"c" break
						_ v..v
					]
				]
				tostring(r)
				`,
			expected: "bb",
		},
		"break_string": {
			input: `
				out mutable = ""
				each _, c in "hello" [
					match c [
						"l" break
						_ (out = out..c)
					]
				]
				out
				`,
			expected: "he",
		},
		"break_map": {
			input: `
				count mutable = 0
				each k, _ in {"a" = 1, "b" = 2, "c" = 3} [
					match k [
						"b" break
						_ (count = count + 1)
					]
				]
				count
				`,
			expected: float64(1),
		},
		"break_piped": {
			input: `
				r = {1, 2, 3}:each _, v [
					match v [
						3 break
						_ v
					]
				]
				tostring(r)
				`,
			expected: "2",
		},
		"break_first_iteration_none": {
			input: `
				r = each i in 1 to 3 [
					match [
						i == 1 break
						_ i
					]
				]
				tostring(r)
				`,
			expected: "none",
		},
		"break_body_always_breaks": {
			input: `
				each _, v in {5, 6} [break]
				`,
			expected: shared.NoneValue{},
		},
		"break_mid_body_keeps_previous_value": {
			input: `
				r = each i in 1 to 3 [
					x = i * 100
					match [
						i == 2 break
						_ none
					]
					x
				]
				tostring(r)
				`,
			expected: "100",
		},
		"break_no_break_unchanged": {
			input: `
				r = each i in 1 to 3 [
					match [
						i == 10 break
						_ i
					]
				]
				tostring(r)
				`,
			expected: "3",
		},
		"break_nested_inner_only": {
			input: `
				out mutable = ""
				each i in 1 to 2 [
					each j in 1 to 3 [
						match [
							j == 2 break
							_ (out = out..tostring(i)..tostring(j))
						]
					]
				]
				out
				`,
			expected: "1121",
		},
		"break_keeps_mutations": {
			input: `
				total mutable = 0
				each i in 1 to 10 [
					total = total + i
					match [
						i == 3 break
						_ none
					]
				]
				total
				`,
			expected: float64(6),
		},
		"break_in_block": {
			input: `
				r = each i in 1 to 5 [
					(
						match [
							i == 3 break
							_ none
						]
						i
					)
				]
				tostring(r)
				`,
			expected: "2",
		},
		"break_typed_binding": {
			input: `
				r number or none = each i in 1 to 5 [
					match [
						i == 2 break
						_ i
					]
				]
				tostring(r)
				`,
			expected: "1",
		},
		"break_in_function": {
			input: `
				countBelow function<l list<number>, n number -> number> = [
					count mutable = 0
					each _, v in l [
						match [
							v > n break
							_ (count = count + 1)
						]
					]
					count
				]
				countBelow({1, 2, 9, 3}, 4)
				`,
			expected: float64(2),
		},
		"while_condition_runs_every_iteration": {
			input: `
				count mutable = 0
				while count < 3 [
					count = count + 1
				]
				count
				`,
			expected: float64(3),
		},
		"while_result_last_completed": {
			input: `
				i mutable = 0
				while i < 3 [
					i = i + 1
					i * 2
				]
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(6)},
		},
		"while_false_condition_none": {
			input: `
				while false [1]
				`,
			expected: shared.UnionValue{Tag: 0, Value: shared.NoneValue{}},
		},
		"while_break_last_completed": {
			input: `
				i mutable = 0
				r = while i < 10 [
					i = i + 1
					match [
						i == 4 break
						_ i * 10
					]
				]
				tostring(r)
				`,
			expected: "30",
		},
		"while_break_first_iteration_none": {
			input: `
				r = while true [break]
				tostring(r)
				`,
			expected: "none",
		},
		"while_nested_resets_ran": {
			input: `
				results mutable list<string> = {"start"}
				each _, n in {1, 0} [
					i mutable = 0
					r = while i < n [
						i = i + 1
						7
					]
					results = results..{tostring(r)}
				]
				results
				`,
			expected: []any{"start", "7", "none"},
		},
		"while_nested_in_each_break_inner_only": {
			input: `
				out mutable = ""
				i mutable = 0
				while i < 2 [
					i = i + 1
					each j in 1 to 3 [
						match [
							j == 2 break
							_ (out = out..tostring(i)..tostring(j))
						]
					]
					out = out.."|"
				]
				out
				`,
			expected: "11|21|",
		},
		"while_condition_break_exits_enclosing_each": {
			input: `
				total mutable = 0
				each i in 1 to 3 [
					while break [
						100
					]
					total = total + i
				]
				total
				`,
			expected: float64(0),
		},
		"while_condition_side_effects_final_false_check": {
			input: `
				calls mutable = 0
				cond function<-> bool> = [
					calls = calls + 1
					calls < 3
				]
				i mutable = 0
				r = while cond() [
					i = i + 1
					i * 10
				]
				tostring(calls)..","..tostring(i)..","..tostring(r)
				`,
			expected: "3,2,20",
		},
		"while_zero_iterations_condition_side_effect_single_check": {
			input: `
				calls mutable = 0
				cond function<-> bool> = [
					calls = calls + 1
					calls < 0
				]
				r = while cond() [100]
				tostring(calls)..","..tostring(r)
				`,
			expected: "1,none",
		},
		"while_multiple_iterations_accumulate": {
			input: `
				i mutable = 0
				squares mutable list<number>
				while i < 4 [
					i = i + 1
					squares = squares..{i * i}
				]
				squares
				`,
			expected: []any{float64(1), float64(4), float64(9), float64(16)},
		},
		"while_result_union_body": {
			input: `
				i mutable = 0
				r = while i < 2 [
					i = i + 1
					v number or string = match i [
						1 1
						_ "two"
					]
					v
				]
				match r [
					n number "n:"..tostring(n)
					s string "s:"..s
					z none "none"
				]
				`,
			expected: "s:two",
		},
		"while_result_body_none": {
			input: `
				i mutable = 0
				while i < 3 [
					i = i + 1
					none
				]
				`,
			expected: shared.NoneValue{},
		},
		"while_result_body_contains_none": {
			input: `
				i mutable = 0
				while i < 2 [
					i = i + 1
					v number or none = match i [
						1 none
						_ i
					]
					v
				]
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(2)},
		},
		"while_typed_tail": {
			input: `
				f function<n number -> number or none> = [
					i mutable = 0
					while i < n [
						i = i + 1
						i
					]
				]
				(tostring(f(0)), tostring(f(3)))
				`,
			expected: []any{"none", "3"},
		},
		"while_nested_reentry_resets_inner_counter": {
			input: `
				out mutable list<string>
				outer mutable = 0
				while outer < 3 [
					outer = outer + 1
					inner mutable = 0
					r = while inner < (outer - 1) [
						inner = inner + 1
						inner
					]
					out = out..{tostring(outer)..":"..tostring(r)}
				]
				out
				`,
			expected: []any{"1:none", "2:1", "3:2"},
		},
		"while_in_function_resets_between_calls": {
			input: `
				count function<n number -> number or none> = [
					i mutable = 0
					while i < n [
						i = i + 1
						i
					]
				]
				(tostring(count(2)), tostring(count(0)), tostring(count(3)))
				`,
			expected: []any{"2", "none", "3"},
		},
		"while_inside_block_result": {
			input: `
				x = (
					i mutable = 0
					while i < 2 [
						i = i + 1
					]
					i
				)
				x
				`,
			expected: float64(2),
		},
		"while_break_before_completed_iteration_keeps_side_effects": {
			input: `
				i mutable = 0
				r = while i < 5 [
					i = i + 1
					break
				]
				tostring(i)..","..tostring(r)
				`,
			expected: "1,none",
		},
		"while_break_at_start_of_later_iteration": {
			input: `
				i mutable = 0
				r = while i < 10 [
					match [
						i == 2 break
						_ none
					]
					i = i + 1
					i
				]
				tostring(r)
				`,
			expected: "2",
		},
		"while_nested_in_while_break_inner_only": {
			input: `
				count mutable = 0
				outer mutable = 0
				while outer < 2 [
					outer = outer + 1
					inner mutable = 0
					while inner < 5 [
						inner = inner + 1
						count = count + 1
						match inner == 2 [
							true break
							false none
						]
					]
				]
				(tostring(count), tostring(outer))
				`,
			expected: []any{"4", "2"},
		},
		"while_inside_each_break_after_while": {
			input: `
				out mutable string
				each i in 1 to 3 [
					j mutable = 0
					while j < i [
						j = j + 1
						out = out..tostring(j)
					]
					match i == 2 [
						true break
						false none
					]
					out = out.."|"
				]
				out
				`,
			expected: "1|12",
		},
		"each_result_from_while_body": {
			input: `
				r = each i in 1 to 3 [
					j mutable = 0
					while j < i [
						j = j + 1
						j * 10
					]
				]
				match r [
					n number tostring(n)
					z none "none"
				]
				`,
			expected: "30",
		},
		"while_condition_break_exits_enclosing_while": {
			input: `
				i mutable = 0
				r = while i < 3 [
					i = i + 1
					while break [
						1
					]
					i
				]
				tostring(i)..","..tostring(r)
				`,
			expected: "1,none",
		},
		"while_condition_break_targets_innermost_each": {
			input: `
				out mutable string
				k mutable = 0
				while k < 2 [
					k = k + 1
					each j in 1 to 3 [
						while break [
							1
						]
						out = out..tostring(j)
					]
				]
				(tostring(k), out)
				`,
			expected: []any{"2", ""},
		},
		"while_condition_never_branch": {
			input: `
				f function<-> number> = [
					match [
						false while panic("x") [1]
						_ 2
					]
				]
				f()
				`,
			expected: float64(2),
		},
		"while_condition_break_nested_branch": {
			input: `
				f function<-> number> = [
					i mutable = 0
					while i < 3 [
						i = i + 1
						v number = match [
							i == 2 while break [1]
							_ i
						]
						v
					]
					i
				]
				f()
				`,
			expected: float64(2),
		},
		"while_error_propagate_body_success": {
			input: `
				ok function<-> number or error> = [1]
				f function<-> number or error> = [
					total mutable = 0
					i mutable = 0
					while i < 3 [
						i = i + 1
						total = total + ok()?
					]
					total
				]
				f():match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "3",
		},
		"while_error_propagate_body_error": {
			input: `
				errBad error = "bad"
				fail function<-> number or error> = [errBad]
				f function<-> number or error> = [
					total mutable = 0
					i mutable = 0
					while i < 3 [
						i = i + 1
						total = total + fail()?
					]
					total
				]
				f():match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "bad",
		},
		"while_error_propagate_condition_error": {
			input: `
				errBad error = "bad"
				fail function<-> number or error> = [errBad]
				f function<-> number or error> = [
					i mutable = 0
					while (fail()?) > 0 [
						i = i + 1
					]
					i
				]
				f():match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "bad",
		},
		"while_error_propagate_condition_later_iteration": {
			input: `
				errBad error = "bad"
				step function<n number -> number or error> = [
					match [
						n < 2 n
						_ errBad
					]
				]
				f function<-> number or error> = [
					i mutable = 0
					while (step(i)?) < 2 [
						i = i + 1
					]
					i
				]
				f():match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "bad",
		},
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
		"list_concat_numbers": {
			input:    `{1, 2, 3}..{4, 5, 6}`,
			expected: []any{float64(1), float64(2), float64(3), float64(4), float64(5), float64(6)},
		},
		"list_concat_equal": {
			input:    `{1, 2, 3}..{4, 5, 6} == {1, 2, 3, 4, 5, 6}`,
			expected: true,
		},
		"list_concat_strings_append": {
			input: `
				names mutable = {"Picard", "Kirk"}
				names = names..{"Janeway"}
				names
				`,
			expected: []any{"Picard", "Kirk", "Janeway"},
		},
		"list_concat_chain": {
			input:    `{1}..{2}..{3}`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"list_concat_self": {
			input: `
				l = {1, 2}
				l..l
				`,
			expected: []any{float64(1), float64(2), float64(1), float64(2)},
		},
		"list_concat_left_unchanged": {
			input: `
				a = {1}
				b = a..{2}
				a
				`,
			expected: []any{float64(1)},
		},
		"list_concat_nested": {
			input:    `{{1}}..{{2, 3}}`,
			expected: []any{[]any{float64(1)}, []any{float64(2), float64(3)}},
		},
		"list_concat_nested_no_alias": {
			input: `
				b mutable = {{2}}
				c mutable = {{1}}..b
				c.(1).(0) = 9
				b
				`,
			expected: []any{[]any{float64(2)}},
		},
		"list_concat_declared_empty": {
			input: `
				l mutable list<number>
				l = l..{1}
				l
				`,
			expected: []any{float64(1)},
		},
		"list_concat_in_each": {
			input: `
				crew mutable list<string>
				each _, name in {"Picard", "Kirk", "Janeway"} [
					crew = crew..{name}
				]
				crew
				`,
			expected: []any{"Picard", "Kirk", "Janeway"},
		},
		"list_concat_in_function": {
			input: `
				f function<l list<number> -> list<number>> = [l..{0}]
				f({1})
				`,
			expected: []any{float64(1), float64(0)},
		},
		"list_concat_index": {
			input:    `({1}..{2}).(1)`,
			expected: float64(2),
		},
		"list_concat_string_still_works": {
			input:    `"a".."b"`,
			expected: "ab",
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
		"typed_number": {
			input: `
				n number = 10
				n
				`,
			expected: float64(10),
		},
		"typed_string": {
			input: `
				name string = "Picard"
				name
				`,
			expected: "Picard",
		},
		"typed_bool": {
			input: `
				alive bool = true
				alive
				`,
			expected: true,
		},
		"typed_mutable": {
			input: `
				name mutable string = "Picard"
				name = "Kirk"
				name
				`,
			expected: "Kirk",
		},
		"typed_expression": {
			input: `
				n number = 1 + 2
				n
				`,
			expected: float64(3),
		},
		"typed_from_variable": {
			input: `
				x = 5
				y number = x
				y
				`,
			expected: float64(5),
		},
		"typed_no_spaces": {
			input: `
				n number=1
				n
				`,
			expected: float64(1),
		},
		"typed_list": {
			input: `
				names list<string> = {"Picard", "Kirk"}
				names
				`,
			expected: []any{"Picard", "Kirk"},
		},
		"typed_list_nested": {
			input: `
				l list<list<number>> = {{1, 2}, {3}}
				l
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(3)}},
		},
		"typed_tuple": {
			input: `
				t tuple<string, number, bool> = ("Picard", 55, true)
				t
				`,
			expected: []any{"Picard", float64(55), true},
		},
		"typed_tuple_single": {
			input: `
				t tuple<string> = ("Picard",)
				t
				`,
			expected: []any{"Picard"},
		},
		"typed_tuple_no_spaces": {
			input: `
				t tuple<string,number> = ("Picard", 55)
				t
				`,
			expected: []any{"Picard", float64(55)},
		},
		"typed_tuple_containing_list": {
			input: `
				t tuple<list<number>, string> = ({1, 2}, "nums")
				t
				`,
			expected: []any{[]any{float64(1), float64(2)}, "nums"},
		},
		"typed_list_of_tuples": {
			input: `
				crew list<tuple<string, number>> = {("Picard", 55), ("Kirk", 34)}
				crew
				`,
			expected: []any{[]any{"Picard", float64(55)}, []any{"Kirk", float64(34)}},
		},
		"typed_close_greater_equal": {
			input: `
				l list<number>= {1, 2}
				l
				`,
			expected: []any{float64(1), float64(2)},
		},
		"typed_nested_close_greater_equal": {
			input: `
				l list<list<number>>= {{1}}
				l
				`,
			expected: []any{[]any{float64(1)}},
		},
		"typed_mutable_list_set_index": {
			input: `
				names mutable list<string> = {"Picard", "Kirk"}
				names.(1) = "Spock"
				names
				`,
			expected: []any{"Picard", "Spock"},
		},
		"typed_in_block": {
			input:    `( width number = 10; width * 2 )`,
			expected: float64(20),
		},
		"typed_semicolons": {
			input:    `a number = 1; b string = "x"; a`,
			expected: float64(1),
		},
		"deepcopy_list": {
			input: `
					a mutable = {1, 2, 3}
					b mutable = a
					b.(1) = 10
					a
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"deepcopy_tuple": {
			input: `
					a mutable = ("name", 2, true)
					b mutable = a
					b.(1) = 10
					a
				`,
			expected: []any{"name", float64(2), true},
		},
		"union_assign_number": {
			input: `
					x string or number = 5
					x
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(5)},
		},
		"union_assign_string": {
			input: `
					x string or number = "hi"
					x
				`,
			expected: shared.UnionValue{Tag: 0, Value: "hi"},
		},
		"union_member_order": {
			input: `
					x mutable number or string = 5
					y string or number = "a"
					x = y
					x
				`,
			expected: shared.UnionValue{Tag: 0, Value: "a"},
		},
		"union_reassign_member": {
			input: `
					x mutable string or number = 5
					x = "hi"
					x
				`,
			expected: shared.UnionValue{Tag: 0, Value: "hi"},
		},
		"union_copy_variable": {
			input: `
					x string or number = 5
					y = x
					y
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(5)},
		},
		"union_list_annotation": {
			input: `
					a string or number = 1
					l list<number or string> = {a}
					l.(0)
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(1)},
		},
		"union_list_index_set": {
			input: `
					a string or number = "a"
					l mutable = {a}
					l.(0) = 3
					l
				`,
			expected: []any{shared.UnionValue{Tag: 1, Value: float64(3)}},
		},
		"union_tuple_index_set": {
			input: `
					b string or bool = "a"
					t mutable tuple<number, string or bool> = (1, b)
					t.(1) = true
					t
				`,
			expected: []any{float64(1), shared.UnionValue{Tag: 1, Value: true}},
		},
		"match_union_type_arms_number": {
			input: `
					x string or number = 5
					match x [
						s string "str"
						n number "num"
					]
				`,
			expected: "num",
		},
		"match_union_type_arms_string": {
			input: `
					x string or number = "a"
					match x [
						s string "str"
						n number "num"
					]
				`,
			expected: "str",
		},
		"match_union_binding_string": {
			input: `
					x string or number = "hi"
					match x [
						s string s .. "!"
						n number "num"
					]
				`,
			expected: "hi!",
		},
		"match_union_binding_number": {
			input: `
					x string or number = 4
					match x [
						s string 0
						n number n + 1
					]
				`,
			expected: float64(5),
		},
		"match_union_three_members": {
			input: `
					x number or string or bool = true
					match x [
						s string 1
						n number 2
						b bool 3
					]
				`,
			expected: float64(3),
		},
		"match_union_default": {
			input: `
					x number or string or bool = true
					match x [
						n number 1
						_ 2
					]
				`,
			expected: float64(2),
		},
		"match_union_list_member": {
			input: `
					x list<number> or string = {1, 2}
					match x [
						l list<number> l.(1)
						s string 0
					]
				`,
			expected: float64(2),
		},
		"match_union_binding_shadows": {
			input: `
					n = "outer"
					x string or number = 4
					match x [
						n number n * 2
						_ 0
					]
				`,
			expected: float64(8),
		},
		"match_type_arm_non_union": {
			input: `
					match 5 [
						n number n * 2
					]
				`,
			expected: float64(10),
		},
		"match_type_arm_whole_union": {
			input: `
					x string or number = 4
					match x [
						v number or string v
					]
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(4)},
		},
		"declare_number": {
			input: `
					n number
					n
				`,
			expected: float64(0),
		},
		"declare_string": {
			input: `
					s string
					s
				`,
			expected: "",
		},
		"declare_bool": {
			input: `
					b bool
					b
				`,
			expected: false,
		},
		"declare_list": {
			input: `
					l list<number>
					l
				`,
			expected: []any{},
		},
		"declare_tuple": {
			input: `
					t tuple<number, string>
					t
				`,
			expected: []any{float64(0), ""},
		},
		"declare_union": {
			input: `
					u string or number
					u
				`,
			expected: shared.UnionValue{Tag: 0, Value: ""},
		},
		"declare_is_result": {
			input:    `n number`,
			expected: float64(0),
		},
		"declare_semicolon": {
			input:    `n number; n`,
			expected: float64(0),
		},
		"declare_mutable_assign": {
			input: `
					n mutable number
					n = 5
					n
				`,
			expected: float64(5),
		},
		"declare_mutable_list_set": {
			input: `
					t mutable tuple<number, string>
					t.(1) = "a"
					t
				`,
			expected: []any{float64(0), "a"},
		},
		"declare_resets_in_loop": {
			input: `
					each i in 1 to 3 [
						n mutable number
						n = n + i
						n
					]
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(3)},
		},
		"record_declare": {
			input: `
					point record = [ x number y number ]
					p point
					p
				`,
			expected: []any{float64(0), float64(0)},
		},
		"record_declare_multiline": {
			input: `
					person record = [
						name string
						age number
					]
					p person
					p
				`,
			expected: []any{"", float64(0)},
		},
		"record_default_parses": {
			input:    `point record = [x number = 1]; 1`,
			expected: float64(1),
		},
		"record_default_one_line_mixed": {
			input:    `point record = [x number = 1 y number]; 1`,
			expected: float64(1),
		},
		"record_default_multiline": {
			input: `
					point record = [
						x number = 1
						y number
					]
					1
				`,
			expected: float64(1),
		},
		"record_default_list_type_params": {
			input:    `scores record = [values list<number>= {1}]; 1`,
			expected: float64(1),
		},
		"record_default_expression": {
			input: `
					n = 2
					point record = [x number = n * 3]
					1
				`,
			expected: float64(1),
		},
		"record_default_union": {
			input:    `item record = [value string or number = 5]; 1`,
			expected: float64(1),
		},
		"record_default_record_literal": {
			input: `
					point record = [x number y number]
					line record = [start point end point = {x=9, y=9}]
					1
				`,
			expected: float64(1),
		},
		"record_declare_semicolon": {
			input:    `point record = [x number]; p point; p`,
			expected: []any{float64(0)},
		},
		"record_declare_mutable": {
			input: `
					point record = [x number]
					p mutable point
					p
				`,
			expected: []any{float64(0)},
		},
		"record_nested_type": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line
					l
				`,
			expected: []any{[]any{float64(0), float64(0)}, []any{float64(0), float64(0)}},
		},
		"record_list_field": {
			input: `
					scores record = [values list<number>]
					s scores
					s
				`,
			expected: []any{[]any{}},
		},
		"record_union_field": {
			input: `
					item record = [value string or number]
					i item
					i
				`,
			expected: []any{shared.UnionValue{Tag: 0, Value: ""}},
		},
		"record_list_of_records": {
			input: `
					point record = [x number]
					ps list<point>
					ps
				`,
			expected: []any{},
		},
		"record_tuple_of_records": {
			input: `
					point record = [x number]
					t tuple<point, number>
					t
				`,
			expected: []any{[]any{float64(0)}, float64(0)},
		},
		"record_copy_variable": {
			input: `
					point record = [x number]
					p point
					q = p
					q
				`,
			expected: []any{float64(0)},
		},
		"record_annotated_copy": {
			input: `
					point record = [x number]
					p point
					q point = p
					q
				`,
			expected: []any{float64(0)},
		},
		"record_match_type": {
			input: `
					point record = [x number]
					p point
					match p [
						v point "point"
					]
				`,
			expected: "point",
		},
		"record_match_union": {
			input: `
					point record = [x number]
					size record = [w number]
					s size
					u point or size = s
					match u [
						p point "point"
						z size "size"
					]
				`,
			expected: "size",
		},
		"record_inner_scope": {
			input: `
					(
						point record = [x number]
						p point
						p
					)
				`,
			expected: []any{float64(0)},
		},
		"record_each_body": {
			input: `
					each i in 1 to 2 [
						point record = [x number]
						p point
						p
					]
				`,
			expected: shared.UnionValue{Tag: 1, Value: []any{float64(0)}},
		},
		"record_outer_type_in_inner_scope": {
			input: `
					point record = [x number]
					(
						p point
						p
					)
				`,
			expected: []any{float64(0)},
		},
		"record_default_literal_missing_field": {
			input: `
					point record = [x number = 1 y number]
					p point = {y=5}
					p
				`,
			expected: []any{float64(1), float64(5)},
		},
		"record_default_literal_overrides": {
			input: `
					point record = [x number = 1 y number = 2]
					p point = {x=7}
					p
				`,
			expected: []any{float64(7), float64(2)},
		},
		"record_default_literal_partial": {
			input: `
					person record = [name string = "Picard" age number title string]
					p person = {age=55}
					p
				`,
			expected: []any{"Picard", float64(55), ""},
		},
		"record_default_literal_bool": {
			input: `
					flag record = [on bool = true id number]
					f flag = {id=1}
					f.on
				`,
			expected: true,
		},
		"record_default_literal_list": {
			input: `
					scores record = [values list<number>= {1, 2} id number]
					s scores = {id=1}
					s.values
				`,
			expected: []any{float64(1), float64(2)},
		},
		"record_default_literal_expression": {
			input: `
					n = 2
					point record = [x number = n * 3 y number]
					p point = {y=1}
					p
				`,
			expected: []any{float64(6), float64(1)},
		},
		"record_default_literal_union": {
			input: `
					item record = [value string or number = 5 id number]
					i item = {id=1}
					i.value
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(5)},
		},
		"record_default_literal_record_literal": {
			input: `
					point record = [x number y number]
					line record = [start point end point = {x=9, y=9}]
					l line = {start={x=1, y=2}}
					l
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(9), float64(9)}},
		},
		"record_default_variable_evaluated_once": {
			input: `
					n mutable = 10
					cfg record = [size number = n * 2 id number]
					n = 0
					c cfg = {id=1}
					c.size
				`,
			expected: float64(20),
		},
		"record_default_copy_isolated": {
			input: `
					point record = [x number = 1 y number]
					a mutable point = {y=1}
					a.x = 5
					b point = {y=2}
					b
				`,
			expected: []any{float64(1), float64(2)},
		},
		"record_default_inner_scope": {
			input: `
					(
						point record = [x number = 3 y number]
						p point = {y=4}
						p
					)
				`,
			expected: []any{float64(3), float64(4)},
		},
		"record_default_outer_type_in_inner_scope": {
			input: `
					point record = [x number = 3 y number]
					(
						p point = {y=4}
						p
					)
				`,
			expected: []any{float64(3), float64(4)},
		},
		"record_default_each_body": {
			input: `
					total mutable = 0
					each i in 1 to 3 [
						point record = [x number = i y number]
						p point = {y=0}
						total = total + p.x
					]
					total
				`,
			expected: float64(6),
		},
		"record_default_declare": {
			input: `
					point record = [x number = 1 y number = 2]
					p point
					p
				`,
			expected: []any{float64(1), float64(2)},
		},
		"record_default_declare_partial": {
			input: `
					person record = [name string = "Picard" age number]
					p person
					p
				`,
			expected: []any{"Picard", float64(0)},
		},
		"record_default_declare_semicolon": {
			input:    `point record = [x number = 1]; p point; p`,
			expected: []any{float64(1)},
		},
		"record_default_declare_mutable_field_set": {
			input: `
					point record = [x number = 1 y number = 2]
					p mutable point
					p.x = 5
					q point
					(p, q)
				`,
			expected: []any{[]any{float64(5), float64(2)}, []any{float64(1), float64(2)}},
		},
		"record_default_declare_mutable_reassign": {
			input: `
					point record = [x number = 1 y number = 2]
					p mutable point
					p = {y=7}
					p
				`,
			expected: []any{float64(1), float64(7)},
		},
		"record_default_declare_inner_scope": {
			input: `
					point record = [x number = 3]
					(
						p point
						p
					)
				`,
			expected: []any{float64(3)},
		},
		"record_default_declare_list_of_records": {
			input: `
					point record = [x number = 3]
					ps list<point>
					ps
				`,
			expected: []any{},
		},
		"record_default_nested_inherit": {
			input: `
					point record = [x number = 1 y number = 2]
					line record = [start point end point]
					l line
					l
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(1), float64(2)}},
		},
		"record_default_nested_override": {
			input: `
					point record = [x number = 1 y number = 2]
					line record = [start point = {x=5} end point]
					l line
					l
				`,
			expected: []any{[]any{float64(5), float64(2)}, []any{float64(1), float64(2)}},
		},
		"record_default_nested_literal": {
			input: `
					point record = [x number = 1 y number = 2]
					line record = [start point end point]
					l line = {end={x=9}}
					l
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(9), float64(2)}},
		},
		"record_default_nested_deep": {
			input: `
					a record = [v number = 4]
					b record = [inner a]
					c record = [middle b]
					x c
					x
				`,
			expected: []any{[]any{[]any{float64(4)}}},
		},
		"record_default_nested_isolated": {
			input: `
					point record = [x number = 1 y number = 2]
					line record = [start point end point]
					l mutable line
					l.start.x = 7
					m line
					(l, m)
				`,
			expected: []any{
				[]any{[]any{float64(7), float64(2)}, []any{float64(1), float64(2)}},
				[]any{[]any{float64(1), float64(2)}, []any{float64(1), float64(2)}},
			},
		},
		"record_default_tuple": {
			input: `
					pair record = [values tuple<number, string> = (1, "a") id number]
					p pair
					p.values
				`,
			expected: []any{float64(1), "a"},
		},
		"record_default_match": {
			input: `
					label record = [
						text string = match 1 [
							1 "one"
							_ "other"
						]
						id number
					]
					l label
					l.text
				`,
			expected: "one",
		},
		"record_default_block": {
			input: `
					point record = [x number = (n = 2; n * 2)]
					p point
					p.x
				`,
			expected: float64(4),
		},
		"record_default_multiline_record_literal": {
			input: `
					point record = [x number y number]
					line record = [
						start point = {
							x=1,
							y=2
						}
						end point
					]
					l line
					l.start
				`,
			expected: []any{float64(1), float64(2)},
		},
		"record_default_union_override": {
			input: `
					item record = [value string or number = 5 id number]
					i item = {value="hi"}
					i.value
				`,
			expected: shared.UnionValue{Tag: 0, Value: "hi"},
		},
		"record_literal": {
			input: `
					point record = [x number y number]
					p point = {x=1, y=2}
					p
				`,
			expected: []any{float64(1), float64(2)},
		},
		"record_literal_field_order": {
			input: `
					point record = [x number y number]
					p point = {y=2, x=1}
					p
				`,
			expected: []any{float64(1), float64(2)},
		},
		"record_literal_missing_field": {
			input: `
					person record = [name string age number]
					p person = {age=55}
					p
				`,
			expected: []any{"", float64(55)},
		},
		"record_literal_multiline": {
			input: `
					person record = [name string age number]
					p person = {
						name="Picard",
						age=55
					}
					p
				`,
			expected: []any{"Picard", float64(55)},
		},
		"record_literal_expression_values": {
			input: `
					person record = [name string age number]
					n = 50
					p person = {name="Jean-Luc" .. " Picard", age=n + 5}
					p
				`,
			expected: []any{"Jean-Luc Picard", float64(55)},
		},
		"record_literal_nested": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					l
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(3), float64(4)}},
		},
		"record_literal_nested_partial": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {end={y=4}}
					l
				`,
			expected: []any{[]any{float64(0), float64(0)}, []any{float64(0), float64(4)}},
		},
		"record_literal_record_variable_field": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					p point = {x=1, y=2}
					l line = {start=p}
					l
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(0), float64(0)}},
		},
		"record_literal_union_field": {
			input: `
					item record = [value string or number]
					i item = {value=5}
					i
				`,
			expected: []any{shared.UnionValue{Tag: 1, Value: float64(5)}},
		},
		"record_literal_list_field": {
			input: `
					scores record = [values list<number>]
					s scores = {values={1, 2}}
					s
				`,
			expected: []any{[]any{float64(1), float64(2)}},
		},
		"record_literal_tuple_field": {
			input: `
					pair record = [value tuple<number, string>]
					p pair = {value=(1, "a")}
					p
				`,
			expected: []any{[]any{float64(1), "a"}},
		},
		"record_literal_reassign": {
			input: `
					point record = [x number y number]
					p mutable point = {x=1, y=1}
					p = {y=2}
					p
				`,
			expected: []any{float64(0), float64(2)},
		},
		"record_literal_reassign_declared": {
			input: `
					point record = [x number y number]
					p mutable point
					p = {x=3}
					p
				`,
			expected: []any{float64(3), float64(0)},
		},
		"record_literal_reassign_annotated": {
			input: `
					point record = [x number]
					p mutable point
					p point = {x=3}
					p
				`,
			expected: []any{float64(3)},
		},
		"record_literal_in_loop": {
			input: `
					point record = [x number y number]
					each i in 1 to 3 [
						p point = {x=i}
						p
					]
				`,
			expected: shared.UnionValue{Tag: 1, Value: []any{float64(3), float64(0)}},
		},
		"record_literal_copied_into_union": {
			input: `
					point record = [x number]
					p point = {x=1}
					u point or number = p
					u
				`,
			expected: shared.UnionValue{Tag: 1, Value: []any{float64(1)}},
		},
		"record_literal_list_still_list": {
			input: `
					x = 1
					l = {x, 2}
					l
				`,
			expected: []any{float64(1), float64(2)},
		},
		"field_access": {
			input: `
					point record = [x number y number]
					p point = {x=1, y=2}
					p.y
				`,
			expected: float64(2),
		},
		"field_access_string": {
			input: `
					person record = [name string age number]
					p person = {name="Picard", age=55}
					p.name
				`,
			expected: "Picard",
		},
		"field_access_zero_value": {
			input: `
					point record = [x number]
					p point
					p.x
				`,
			expected: float64(0),
		},
		"field_access_nested": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					l.end.y
				`,
			expected: float64(4),
		},
		"field_access_record_value": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}}
					l.start
				`,
			expected: []any{float64(1), float64(2)},
		},
		"field_access_assign_annotated": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}}
					p point = l.start
					p.x
				`,
			expected: float64(1),
		},
		"field_access_in_list_literal": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1}, end={x=2}}
					ps list<point> = {l.start, l.end}
					ps.(1).x
				`,
			expected: float64(2),
		},
		"field_access_list_field_index": {
			input: `
					scores record = [values list<number>]
					s scores = {values={1, 2, 3}}
					s.values.(1)
				`,
			expected: float64(2),
		},
		"field_access_list_element": {
			input: `
					point record = [x number]
					a point = {x=1}
					b point = {x=2}
					ps = {a, b}
					ps.(1).x
				`,
			expected: float64(2),
		},
		"field_access_tuple_element": {
			input: `
					point record = [x number]
					p point = {x=7}
					t = (p, 1)
					t.(0).x
				`,
			expected: float64(7),
		},
		"field_access_tuple_field": {
			input: `
					pair record = [value tuple<number, string>]
					p pair = {value=(1, "a")}
					p.value.(1)
				`,
			expected: "a",
		},
		"field_access_union_field": {
			input: `
					item record = [value string or number]
					i item = {value=5}
					i.value
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(5)},
		},
		"field_access_operation": {
			input: `
					point record = [x number y number]
					p point = {x=1, y=2}
					p.x + p.y
				`,
			expected: float64(3),
		},
		"field_access_concat": {
			input: `
					person record = [first string last string]
					p person = {first="Jean-Luc", last="Picard"}
					p.first .. " " .. p.last
				`,
			expected: "Jean-Luc Picard",
		},
		"field_access_block": {
			input: `
					point record = [x number]
					p point = {x=3}
					(p).x
				`,
			expected: float64(3),
		},
		"field_access_literal_value": {
			input: `
					point record = [x number]
					a point = {x=3}
					b point = {x=a.x + 1}
					b
				`,
			expected: []any{float64(4)},
		},
		"field_access_match_value": {
			input: `
					point record = [x number]
					p point = {x=1}
					match p.x [
						1 "one"
						_ "other"
					]
				`,
			expected: "one",
		},
		"field_access_match_union": {
			input: `
					item record = [value string or number]
					i item = {value="a"}
					match i.value [
						n number "number"
						s string s
					]
				`,
			expected: "a",
		},
		"field_access_match_binding": {
			input: `
					point record = [x number]
					size record = [w number]
					z size = {w=4}
					u point or size = z
					match u [
						p point p.x
						s size s.w
					]
				`,
			expected: float64(4),
		},
		"field_access_each": {
			input: `
					scores record = [values list<number>]
					s scores = {values={1, 2, 3}}
					total mutable = 0
					each _, v in s.values [
						total = total + v
					]
					total
				`,
			expected: float64(6),
		},
		"field_access_copy": {
			input: `
					point record = [x number]
					line record = [start point]
					l line = {start={x=1}}
					p mutable = l.start
					p = {x=2}
					l.start.x
				`,
			expected: float64(1),
		},
		"field_set": {
			input: `
					point record = [x number y number]
					p mutable point = {x=1, y=2}
					p.x = 5
					p
				`,
			expected: []any{float64(5), float64(2)},
		},
		"field_set_declared": {
			input: `
					person record = [ name string age number ]
					picard mutable person
					picard.name = "Picard"
					picard
				`,
			expected: []any{"Picard", float64(0)},
		},
		"field_set_is_result": {
			input: `
					point record = [x number y number]
					p mutable point
					p.y = 3
				`,
			expected: []any{float64(0), float64(3)},
		},
		"field_set_uses_field": {
			input: `
					point record = [x number]
					p mutable point = {x=1}
					p.x = p.x + 1
					p.x
				`,
			expected: float64(2),
		},
		"field_set_nested": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l mutable line = {start={x=1, y=2}, end={x=3, y=4}}
					l.end.y = 9
					l
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(3), float64(9)}},
		},
		"field_set_record_variable": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					p point = {x=5, y=6}
					l mutable line
					l.start = p
					l
				`,
			expected: []any{[]any{float64(5), float64(6)}, []any{float64(0), float64(0)}},
		},
		"field_set_record_literal": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l mutable line = {start={x=1, y=2}}
					l.start = {y=3}
					l.start
				`,
			expected: []any{float64(0), float64(3)},
		},
		"field_set_from_own_field": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l mutable line = {end={x=1, y=2}}
					l.start = l.end
					l.start
				`,
			expected: []any{float64(1), float64(2)},
		},
		"field_set_union_field": {
			input: `
					item record = [value string or number]
					i mutable item = {value=1}
					i.value = "a"
					i.value
				`,
			expected: shared.UnionValue{Tag: 0, Value: "a"},
		},
		"field_set_list_field_index": {
			input: `
					scores record = [values list<number>]
					s mutable scores = {values={1, 2, 3}}
					s.values.(1) = 9
					s
				`,
			expected: []any{[]any{float64(1), float64(9), float64(3)}},
		},
		"field_set_list_field": {
			input: `
					scores record = [values list<number>]
					s mutable scores
					s.values = {4, 5}
					s
				`,
			expected: []any{[]any{float64(4), float64(5)}},
		},
		"field_set_list_element": {
			input: `
					point record = [x number]
					a point = {x=1}
					b point = {x=2}
					ps mutable = {a, b}
					ps.(1).x = 9
					ps
				`,
			expected: []any{[]any{float64(1)}, []any{float64(9)}},
		},
		"field_set_tuple_element": {
			input: `
					point record = [x number]
					p point = {x=1}
					t mutable = (p, 2)
					t.(0).x = 9
					t
				`,
			expected: []any{[]any{float64(9)}, float64(2)},
		},
		"field_set_tuple_field_index": {
			input: `
					pair record = [value tuple<number, string>]
					p mutable pair = {value=(1, "a")}
					p.value.(1) = "b"
					p
				`,
			expected: []any{[]any{float64(1), "b"}},
		},
		"field_set_copy_independent": {
			input: `
					point record = [x number]
					p1 point = {x=1}
					p2 mutable = p1
					p2.x = 9
					p1
				`,
			expected: []any{float64(1)},
		},
		"field_set_copy_changed": {
			input: `
					point record = [x number]
					p1 point = {x=1}
					p2 mutable = p1
					p2.x = 9
					p2
				`,
			expected: []any{float64(9)},
		},
		"field_set_list_copy_independent": {
			input: `
					point record = [x number]
					p mutable point = {x=1}
					ps = {p}
					p.x = 9
					ps.(0).x
				`,
			expected: float64(1),
		},
		"field_set_in_loop": {
			input: `
					point record = [x number]
					p mutable point
					each i in 1 to 3 [
						p.x = p.x + i
					]
					p.x
				`,
			expected: float64(6),
		},
		"field_set_inner_scope": {
			input: `
					point record = [x number]
					p mutable point
					(
						p.x = 2
						0
					)
					p.x
				`,
			expected: float64(2),
		},
		"list_set_record_literal": {
			input: `
					point record = [x number]
					a point = {x=1}
					ps mutable = {a}
					ps.(0) = {x=5}
					ps
				`,
			expected: []any{[]any{float64(5)}},
		},
		"tuple_set_record_literal": {
			input: `
					point record = [x number]
					t mutable tuple<point, number>
					t.(0) = {x=5}
					t
				`,
			expected: []any{[]any{float64(5)}, float64(0)},
		},
		"with_single_field": {
			input: `
					point record = [x number y number]
					p point = {x=10, y=10}
					p with {y=20}
				`,
			expected: []any{float64(10), float64(20)},
		},
		"with_multiple_fields": {
			input: `
					point record = [x number y number]
					p point
					p with {x=1, y=2}
				`,
			expected: []any{float64(1), float64(2)},
		},
		"with_original_unchanged": {
			input: `
					point record = [x number y number]
					p point = {x=10, y=10}
					q = p with {y=20}
					p
				`,
			expected: []any{float64(10), float64(10)},
		},
		"with_mutable_target": {
			input: `
					point record = [x number y number]
					p mutable point
					q = p with {x=1}
					p.x = 5
					q
				`,
			expected: []any{float64(1), float64(0)},
		},
		"with_result_mutable": {
			input: `
					point record = [x number y number]
					p point
					q mutable = p with {x=1}
					q.y = 3
					q
				`,
			expected: []any{float64(1), float64(3)},
		},
		"with_annotated": {
			input: `
					point record = [x number y number]
					p point
					q point = p with {x=1}
					q
				`,
			expected: []any{float64(1), float64(0)},
		},
		"with_copied_into_union": {
			input: `
					point record = [x number y number]
					p point
					v point or string = p with {x=1}
					match v [
						q point q.x
						s string 0
					]
				`,
			expected: float64(1),
		},
		"with_reads_original": {
			input: `
					point record = [x number y number]
					p point = {x=1, y=2}
					p with {x = p.y, y = p.x}
				`,
			expected: []any{float64(2), float64(1)},
		},
		"with_chained": {
			input: `
					point record = [x number y number]
					p point
					p with {x=1} with {y=2}
				`,
			expected: []any{float64(1), float64(2)},
		},
		"with_field_access": {
			input: `
					point record = [x number y number]
					p point
					(p with {x=5}).x
				`,
			expected: float64(5),
		},
		"with_field_access_postfix": {
			input: `
					point record = [x number y number]
					p point
					p with {x=5}.x
				`,
			expected: float64(5),
		},
		"with_multiline": {
			input: `
					point record = [x number y number]
					p point
					p with {
						x = 1,
						y = 2
					}
				`,
			expected: []any{float64(1), float64(2)},
		},
		"with_expression_value": {
			input: `
					point record = [x number y number]
					p point = {x=1, y=2}
					p with {x = p.x + 10}
				`,
			expected: []any{float64(11), float64(2)},
		},
		"with_record_literal_value": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					l with {start = {x=0, y=0}}
				`,
			expected: []any{[]any{float64(0), float64(0)}, []any{float64(3), float64(4)}},
		},
		"with_record_literal_value_partial": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					l with {start = {x=5}}
				`,
			expected: []any{[]any{float64(5), float64(0)}, []any{float64(3), float64(4)}},
		},
		"with_record_variable_value": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					p point = {x=7, y=8}
					l with {start = p}
				`,
			expected: []any{[]any{float64(7), float64(8)}, []any{float64(3), float64(4)}},
		},
		"with_nested_path": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					l with {end.y = 9}
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(3), float64(9)}},
		},
		"with_nested_path_original_unchanged": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					m = l with {end.y = 9}
					l
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(3), float64(4)}},
		},
		"with_nested_same_parent": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					l with {end.x = 7, end.y = 8}
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(7), float64(8)}},
		},
		"with_nested_and_top_level": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					l with {end.y = 9, start = {x=0, y=0}}
				`,
			expected: []any{[]any{float64(0), float64(0)}, []any{float64(3), float64(9)}},
		},
		"with_nested_reads_original": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					l with {end.y = l.start.x + l.end.y}
				`,
			expected: []any{[]any{float64(1), float64(2)}, []any{float64(3), float64(5)}},
		},
		"with_deep_path": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					box record = [a line n number]
					b box = {a=l, n=1}
					b with {a.end.y = 42, n = 2}
				`,
			expected: []any{[]any{[]any{float64(1), float64(2)}, []any{float64(3), float64(42)}}, float64(2)},
		},
		"with_union_field_string": {
			input: `
					item record = [value string or number]
					i item
					(i with {value="a"}).value
				`,
			expected: shared.UnionValue{Tag: 0, Value: "a"},
		},
		"with_union_field_number": {
			input: `
					item record = [value string or number]
					i item = {value="a"}
					(i with {value=5}).value
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(5)},
		},
		"with_nested_union_field": {
			input: `
					item record = [value string or number]
					holder record = [i item]
					h holder
					h with {i.value = "s"}
				`,
			expected: []any{[]any{shared.UnionValue{Tag: 0, Value: "s"}}},
		},
		"with_list_field": {
			input: `
					scores record = [values list<number>]
					s scores = {values={1}}
					(s with {values = {4, 5}}).values
				`,
			expected: []any{float64(4), float64(5)},
		},
		"with_tuple_field": {
			input: `
					pair record = [t tuple<number, string>]
					p pair
					(p with {t = (1, "a")}).t
				`,
			expected: []any{float64(1), "a"},
		},
		"with_field_target": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l line = {start={x=1, y=2}, end={x=3, y=4}}
					l.start with {x=5}
				`,
			expected: []any{float64(5), float64(2)},
		},
		"with_block_target": {
			input: `
					point record = [x number y number]
					p point
					(p) with {x=3}
				`,
			expected: []any{float64(3), float64(0)},
		},
		"with_in_list_literal": {
			input: `
					point record = [x number y number]
					p point
					ps list<point> = {p, p with {x=9}}
					ps.(1).x
				`,
			expected: float64(9),
		},
		"with_in_tuple_literal": {
			input: `
					point record = [x number y number]
					p point
					t = (p, p with {x=9})
					t.(1).x
				`,
			expected: float64(9),
		},
		"with_match_body": {
			input: `
					point record = [x number y number]
					p point = {x=1, y=2}
					match p.x [
						1 p with {y=5}
						_ p
					]
				`,
			expected: []any{float64(1), float64(5)},
		},
		"with_each_body": {
			input: `
					point record = [x number y number]
					p mutable point
					each i in 1 to 3 [
						p = p with {x = p.x + i}
					]
					p
				`,
			expected: []any{float64(6), float64(0)},
		},
		"with_reassign": {
			input: `
					point record = [x number y number]
					p mutable point = {x=1, y=2}
					p = p with {y=9}
					p
				`,
			expected: []any{float64(1), float64(9)},
		},
		"with_list_set": {
			input: `
					point record = [x number y number]
					p point
					ps mutable = {p}
					ps.(0) = p with {x=4}
					ps.(0).x
				`,
			expected: float64(4),
		},
		"with_field_set": {
			input: `
					point record = [x number y number]
					line record = [start point end point]
					l mutable line
					l.end = l.end with {y=6}
					l
				`,
			expected: []any{[]any{float64(0), float64(0)}, []any{float64(0), float64(6)}},
		},
		"with_keeps_defaults": {
			input: `
					point record = [x number = 1 y number = 2]
					p point
					p with {y=5}
				`,
			expected: []any{float64(1), float64(5)},
		},
		"record_embed_literal": {
			input: `
				vector2 record = [x number y number]
				vector3 record = [
					embed vector2
					z number
				]
				v vector3 = {x=1, y=2, z=3}
				v
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"record_embed_one_line": {
			input: `
				vector2 record = [x number y number]
				vector3 record = [embed vector2 z number]
				v vector3 = {x=1, y=2, z=3}
				v
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"record_embed_order_middle": {
			input: `
				inner record = [x number y number]
				outer record = [
					a number
					embed inner
					b number
				]
				v outer = {a=1, x=2, y=3, b=4}
				v
				`,
			expected: []any{float64(1), float64(2), float64(3), float64(4)},
		},
		"record_embed_order_end": {
			input: `
				inner record = [x number]
				outer record = [a number embed inner]
				v outer = {x=2, a=1}
				v
				`,
			expected: []any{float64(1), float64(2)},
		},
		"record_embed_multiple": {
			input: `
				named record = [name string]
				aged record = [age number]
				person record = [
					embed named
					embed aged
				]
				p person = {name="bo", age=3}
				p
				`,
			expected: []any{"bo", float64(3)},
		},
		"record_embed_only": {
			input: `
				point record = [x number]
				wrapper record = [embed point]
				w wrapper = {x=5}
				w
				`,
			expected: []any{float64(5)},
		},
		"record_embed_transitive": {
			input: `
				a record = [x number]
				b record = [embed a y number]
				c record = [embed b z number]
				v c = {x=1, y=2, z=3}
				v
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"record_embed_declared_zero": {
			input: `
				vector2 record = [x number y number]
				vector3 record = [embed vector2 z number]
				v vector3
				v
				`,
			expected: []any{float64(0), float64(0), float64(0)},
		},
		"record_embed_defaults": {
			input: `
				vector2 record = [x number y number = 5]
				vector3 record = [embed vector2 z number]
				v vector3 = {x=1, z=3}
				v
				`,
			expected: []any{float64(1), float64(5), float64(3)},
		},
		"record_embed_defaults_declared": {
			input: `
				vector2 record = [x number = 1 y number = 2]
				vector3 record = [z number = 3 embed vector2]
				v vector3
				v
				`,
			expected: []any{float64(3), float64(1), float64(2)},
		},
		"record_embed_defaults_transitive": {
			input: `
				a record = [x number = 1]
				b record = [embed a y number = 2]
				c record = [embed b z number = 3]
				v c
				v
				`,
			expected: []any{float64(1), float64(2), float64(3)},
		},
		"record_embed_default_expression": {
			input: `
				n = 2
				a record = [x number = n * 3]
				b record = [embed a]
				v b
				v.x
				`,
			expected: float64(6),
		},
		"record_embed_nested_record_default": {
			input: `
				point record = [x number = 4]
				labeled record = [pt point n string = "hi"]
				wrapper record = [embed labeled]
				w wrapper
				w
				`,
			expected: []any{[]any{float64(4)}, "hi"},
		},
		"record_embed_literal_overrides_default": {
			input: `
				a record = [x number = 1]
				b record = [embed a]
				v b = {x=8}
				v.x
				`,
			expected: float64(8),
		},
		"record_embed_source_unchanged": {
			input: `
				a record = [x number = 1]
				b record = [embed a y number = 2]
				v a
				v
				`,
			expected: []any{float64(1)},
		},
		"record_embed_union_field": {
			input: `
				a record = [value string or number = 5]
				b record = [embed a]
				v b
				v.value
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(5)},
		},
		"record_embed_field_access": {
			input: `
				vector2 record = [x number y number]
				vector3 record = [embed vector2 z number]
				v vector3 = {x=1, y=2, z=3}
				v.y
				`,
			expected: float64(2),
		},
		"record_embed_field_set": {
			input: `
				vector2 record = [x number y number]
				vector3 record = [embed vector2 z number]
				v mutable vector3 = {x=1, y=2, z=3}
				v.x = 9
				v
				`,
			expected: []any{float64(9), float64(2), float64(3)},
		},
		"record_embed_with": {
			input: `
				vector2 record = [x number y number]
				vector3 record = [embed vector2 z number]
				v vector3 = {x=1, y=2, z=3}
				v with {y=7, z=8}
				`,
			expected: []any{float64(1), float64(7), float64(8)},
		},
		"record_embed_with_nested_path": {
			input: `
				point record = [x number]
				labeled record = [pt point]
				wrapper record = [embed labeled]
				w wrapper = {pt={x=1}}
				w with {pt.x=9}
				`,
			expected: []any{[]any{float64(9)}},
		},
		"record_embed_in_block": {
			input: `
				a record = [x number = 1]
				v = (
					b record = [embed a y number = 2]
					w b
					w
				)
				v
				`,
			expected: []any{float64(1), float64(2)},
		},
		"function_no_params": {
			input: `
				ten function<-> number> = [10]
				ten()
				`,
			expected: float64(10),
		},
		"function_one_param": {
			input: `
				inc function<n number -> number> = [n + 1]
				inc(4)
				`,
			expected: float64(5),
		},
		"function_two_params": {
			input: `
				add function<a number, b number -> number> = [a + b]
				add(1, 2)
				`,
			expected: float64(3),
		},
		"function_multiline_body": {
			input: `
				f function<a number, b number -> number> = [
					c = a * 2
					c + b
				]
				f(5, 1)
				`,
			expected: float64(11),
		},
		"function_multiline_args": {
			input: `
				add function<a number, b number -> number> = [a + b]
				add(
					1,
					2
				)
				`,
			expected: float64(3),
		},
		"function_multiple_outputs": {
			input: `
				incDec function<n number -> number, number> = [(n - 1, n + 1)]
				incDec(10)
				`,
			expected: []any{float64(9), float64(11)},
		},
		"function_multiple_outputs_index": {
			input: `
				incDec function<n number -> number, number> = [(n - 1, n + 1)]
				incDec(10).(1)
				`,
			expected: float64(11),
		},
		"function_tuple_spread_variable": {
			input: `
				add function<a number, b number -> number> = [a + b]
				pair = (3, 4)
				add(pair)
				`,
			expected: float64(7),
		},
		"function_tuple_spread_inline": {
			input: `
				add function<a number, b number -> number> = [a + b]
				add((5, 6))
				`,
			expected: float64(11),
		},
		"function_tuple_param_multiple_args": {
			input: `
				sum function<t tuple<number, number> -> number> = [t.(0) + t.(1)]
				sum(1, 2)
				`,
			expected: float64(3),
		},
		"function_union_output": {
			input: `
				f function<-> number or string> = ["a"]
				match f() [
					n number "number"
					s string s
				]
				`,
			expected: "a",
		},
		"function_union_arg": {
			input: `
				f function<v number or string -> string> = [
					match v [
						n number "number"
						s string s
					]
				]
				f("hi") .. f(1)
				`,
			expected: "hinumber",
		},
		"function_union_arg_multiple_params": {
			input: `
				f function<v number or string, w number -> number> = [w]
				f("x", 2)
				`,
			expected: float64(2),
		},
		"function_record_literal_output": {
			input: `
				point record = [
					x number = 1
					y number
				]
				f function<-> point> = [{y = 2}]
				p = f()
				p.x + p.y
				`,
			expected: float64(3),
		},
		"function_record_arg": {
			input: `
				point record = [x number]
				p point = {x = 2}
				getX function<q point -> number> = [q.x]
				getX(p)
				`,
			expected: float64(2),
		},
		"function_arg_value_semantics": {
			input: `
				l = {1}
				f function<v list<number> -> list<number>> = [
					w mutable = v
					w.(0) = 5
					w
				]
				f(l).(0) + l.(0)
				`,
			expected: float64(6),
		},
		"function_param_shadows_outer": {
			input: `
				n = 100
				f function<n number -> number> = [n + 1]
				f(1)
				`,
			expected: float64(2),
		},
		"function_closure_read": {
			input: `
				x = 5
				f function<-> number> = [x + 1]
				f()
				`,
			expected: float64(6),
		},
		"function_closure_mutate": {
			input: `
				count mutable = 0
				inc function<-> number> = [count = count + 1]
				inc()
				inc()
				count
				`,
			expected: float64(2),
		},
		"function_closure_nested": {
			input: `
				x mutable = 1
				outer function<-> number> = [
					inner function<-> number> = [x = x * 3]
					inner()
					inner()
				]
				outer()
				x
				`,
			expected: float64(9),
		},
		"function_closure_index_set": {
			input: `
				l mutable = {1, 2}
				f function<-> list<number>> = [l.(0) = 9]
				f()
				l
				`,
			expected: []any{float64(9), float64(2)},
		},
		"function_closure_field_set": {
			input: `
				inner record = [v number]
				outer record = [i inner]
				o mutable outer
				f function<-> number> = [
					o.i.v = 7
					0
				]
				f()
				o.i.v
				`,
			expected: float64(7),
		},
		"function_closure_record_default": {
			input: `
				point record = [x number = 4]
				f function<-> number> = [
					p point
					p.x
				]
				f()
				`,
			expected: float64(4),
		},
		"function_closure_captures_param": {
			input: `
				adder function<a number -> function<b number -> number>> = [
					f function<b number -> number> = [a + b]
					f
				]
				add5 = adder(5)
				add5(1) + adder(10)(1)
				`,
			expected: float64(17),
		},
		"function_recursion": {
			input: `
				fact function<n number -> number> = [
					match n [
						0 1
						_ n * fact(n - 1)
					]
				]
				fact(5)
				`,
			expected: float64(120),
		},
		"function_as_arg": {
			input: `
				apply function<f function<n number -> number>, v number -> number> = [f(v)]
				double function<n number -> number> = [n * 2]
				apply(double, 4)
				`,
			expected: float64(8),
		},
		"function_returns_function": {
			input: `
				make function<-> function<n number -> number>> = [
					inner function<n number -> number> = [n * 3]
					inner
				]
				make()(2)
				`,
			expected: float64(6),
		},
		"function_copy": {
			input: `
				f function<-> number> = [7]
				g = f
				g()
				`,
			expected: float64(7),
		},
		"function_param_mutable_reassign": {
			input: `
				a = 1
				inc function<n mutable number -> number> = [
					n = n + 1
					n
				]
				inc(a) * 10 + a
				`,
			expected: float64(21),
		},
		"function_param_mutable_one_of_many": {
			input: `
				f function<a mutable number, b number -> number> = [
					a = a + b
					a
				]
				f(1, 2)
				`,
			expected: float64(3),
		},
		"function_param_mutable_list_set": {
			input: `
				set function<xs mutable list<number>, x number -> list<number>> = [
					xs.(0) = x
					xs
				]
				l = {1, 2}
				set(l, 9).(0) * 10 + l.(0)
				`,
			expected: float64(91),
		},
		"function_param_mutable_record_set": {
			input: `
				point record = [x number]
				move function<p mutable point -> point> = [
					p.x = 5
					p
				]
				q point = {x=1}
				move(q).x * 10 + q.x
				`,
			expected: float64(51),
		},
		"function_param_mutable_closure": {
			input: `
				count function<n mutable number -> number> = [
					bump function<-> number> = [n = n + 1]
					bump()
					bump()
					n
				]
				count(1)
				`,
			expected: float64(3),
		},
		"function_param_mutable_tail_call": {
			input: `
				down function<n mutable number, acc number -> number> = [
					n = n - 1
					match n < 0 [
						true acc
						false down(n, acc + 1)
					]
				]
				down(5, 0)
				`,
			expected: float64(5),
		},
		"function_param_mutable_generic": {
			input: `
				first function<xs mutable list<*T> -> *T> = [
					xs = {xs.(1)}
					xs.(0)
				]
				first({5, 6})
				`,
			expected: float64(6),
		},
		"function_param_mutable_not_part_of_type": {
			input: `
				f mutable function<n number -> number> = [n]
				f function<n mutable number -> number> = [
					n = n + 1
					n
				]
				g mutable function<n mutable number -> number> = [n]
				h function<n number -> number> = [n * 2]
				g = h
				f(1) * 10 + g(3)
				`,
			expected: float64(26),
		},
		"function_mutable_reassign": {
			input: `
				f mutable function<-> number> = [1]
				f function<-> number> = [2]
				f()
				`,
			expected: float64(2),
		},
		"tail_call_accumulator_factorial": {
			input: `
				fact function<n number, total number -> number> = [
					match n <= 1 [
						true total
						false fact(n - 1, total * n)
					]
				]
				fact(5, 1)
				`,
			expected: float64(120),
		},
		"tail_call_deep_recursion": {
			input: `
				count function<n number -> number> = [
					match n [
						0 0
						_ count(n - 1)
					]
				]
				count(100000)
				`,
			expected: float64(0),
		},
		"tail_call_mutual_recursion": {
			input: `
				isOdd mutable function<n number -> bool> = [false]
				isEven function<n number -> bool> = [
					match n [
						0 true
						_ isOdd(n - 1)
					]
				]
				isOdd function<n number -> bool> = [
					match n [
						0 false
						_ isEven(n - 1)
					]
				]
				isEven(100)
				`,
			expected: true,
		},
		"tail_call_nested_block": {
			input: `
				g function<n number -> number> = [n + 1]
				f function<n number -> number> = [(m = n * 2; g(m))]
				f(3)
				`,
			expected: float64(7),
		},
		"tail_call_match_guard": {
			input: `
				f function<n number -> number> = [
					match [
						n == 0 42
						_ (m = n - 1; f(m))
					]
				]
				f(10)
				`,
			expected: float64(42),
		},
		"tail_call_match_type_binding": {
			input: `
				g function<n number -> string> = ["num"]
				f function<v number or string -> string> = [
					match v [
						n number g(n)
						s string s
					]
				]
				f(1) .. f("x")
				`,
			expected: "numx",
		},
		"tail_call_nested_match": {
			input: `
				f function<n number -> number> = [
					match n > 5 [
						true match n > 10 [
							true f(n - 1)
							false n
						]
						false 0
					]
				]
				f(20)
				`,
			expected: float64(10),
		},
		"tail_call_closure": {
			input: `
				count function<n number -> number> = [
					c function<m number -> number> = [m * 2]
					c(n)
				]
				count(7)
				`,
			expected: float64(14),
		},
		"tail_call_no_param_function": {
			input: `
				g function<-> number> = [4]
				f function<-> number> = [g()]
				f()
				`,
			expected: float64(4),
		},
		"tail_call_tuple_args": {
			input: `
				sub function<a number, b number -> number> = [a - b]
				f function<a number, b number -> number> = [sub(b, a)]
				f(2, 10)
				`,
			expected: float64(8),
		},
		"tail_call_union_result_converts": {
			input: `
				g function<n number -> number> = [n]
				f function<n number -> number or string> = [g(n)]
				f(3)
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(3)},
		},
		"tail_call_match_union_result_converts": {
			input: `
				g function<n number -> number> = [n]
				f function<n number -> number or string> = [
					match n [
						0 g(n)
						_ g(n + 1)
					]
				]
				f(1)
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(2)},
		},
		"equal_number_true": {
			input:    `1 + 2 == 3`,
			expected: true,
		},
		"equal_number_false": {
			input:    `1 == 2`,
			expected: false,
		},
		"equal_bool": {
			input:    `true == false`,
			expected: false,
		},
		"not_equal_string": {
			input:    `"a".."b" != "ab"`,
			expected: false,
		},
		"equal_list": {
			input:    `{1, 2} == {1, 2}`,
			expected: true,
		},
		"not_equal_list": {
			input:    `{1, 2} != {1, 3}`,
			expected: true,
		},
		"equal_tuple": {
			input:    `(1, "a") == (1, "b")`,
			expected: false,
		},
		"equal_record": {
			input: `
				point record = [
					x number
					y number
				]
				a point = {x = 1, y = 2}
				b point = {x = 1, y = 2}
				a == b
				`,
			expected: true,
		},
		"equal_union": {
			input: `
				a number or string = 5
				b number or string = 5
				a == b
				`,
			expected: true,
		},
		"equal_union_different_member": {
			input: `
				a number or string = 5
				b number or string = "5"
				a == b
				`,
			expected: false,
		},
		"equal_chain": {
			input:    `true == true == true`,
			expected: true,
		},
		"less_than": {
			input:    `3 < 4`,
			expected: true,
		},
		"less_than_false": {
			input:    `4 < 4`,
			expected: false,
		},
		"less_than_equal": {
			input:    `4 <= 4`,
			expected: true,
		},
		"greater_than": {
			input:    `5 > 6`,
			expected: false,
		},
		"greater_than_equal": {
			input:    `7 >= 6`,
			expected: true,
		},
		"comparison_assign_bool": {
			input: `
				b bool = 1 < 2
				b
				`,
			expected: true,
		},
		"comparison_match_guard": {
			input: `
				x = 0
				match [
					x < 0 "negative"
					x == 0 "zero"
					_ "positive"
				]
				`,
			expected: "zero",
		},
		"not": {
			input:    `(not true, not false, not not true)`,
			expected: []any{false, true, true},
		},
		"not_applies_to_unary": {
			input:    `not true == false`,
			expected: true,
		},
		"not_parenthesized": {
			input: `
				x = 4
				not (x == 4)
				`,
			expected: false,
		},
		"and": {
			input:    `(true and true, true and false, false and true, false and false)`,
			expected: []any{true, false, false, false},
		},
		"or": {
			input:    `(true or true, true or false, false or true, false or false)`,
			expected: []any{true, true, true, false},
		},
		"logical_left_to_right": {
			input:    `(true and false or true, not true or true)`,
			expected: []any{true, true},
		},
		"logical_comparisons": {
			input: `
				x = 4
				(x > 0) and (x < 10)
				`,
			expected: true,
		},
		"and_short_circuit": {
			input: `
				count mutable = 0
				result = false and (count = 1; true)
				(result, count)
				`,
			expected: []any{false, float64(0)},
		},
		"and_evaluates_right": {
			input: `
				count mutable = 0
				result = true and (count = 1; false)
				(result, count)
				`,
			expected: []any{false, float64(1)},
		},
		"or_short_circuit": {
			input: `
				count mutable = 0
				result = true or (count = 1; false)
				(result, count)
				`,
			expected: []any{true, float64(0)},
		},
		"or_evaluates_right": {
			input: `
				count mutable = 0
				result = false or (count = 1; true)
				(result, count)
				`,
			expected: []any{true, float64(1)},
		},
		"logical_in_function": {
			input: `
				inRange function<x number -> bool> = [(x > 0) and (x < 10)]
				(inRange(5), inRange(11), inRange(0))
				`,
			expected: []any{true, false, false},
		},
		"or_in_type_is_union": {
			input: `
				x bool or number = true
				match x [
					b bool b
					_ false
				]
				`,
			expected: true,
		},
		"destructure_tuple_literal": {
			input: `
					a, b = (1, 2)
					(a, b)
				`,
			expected: []any{float64(1), float64(2)},
		},
		"destructure_function_outputs": {
			input: `
					incDec function<n number -> number, number> = [(n - 1, n + 1)]
					lo, hi = incDec(10)
					(lo, hi)
				`,
			expected: []any{float64(9), float64(11)},
		},
		"destructure_function_call_with_args": {
			input: `
					f function<a number, b number -> number, number> = [(a * 2, b * 3)]
					a, b = (1, 2)
					x, y = f(a, b)
					(x, y)
				`,
			expected: []any{float64(2), float64(6)},
		},
		"destructure_three_values": {
			input: `
					a, b, c = (1, "two", true)
					(c, b, a)
				`,
			expected: []any{true, "two", float64(1)},
		},
		"destructure_skip_underscore": {
			input: `
					incDec function<n number -> number, number> = [(n - 1, n + 1)]
					_, hi = incDec(10)
					hi
				`,
			expected: float64(11),
		},
		"destructure_skip_middle": {
			input: `
					a, _, c = (1, 2, 3)
					a + c
				`,
			expected: float64(4),
		},
		"destructure_skip_all": {
			input:    `_, _ = (1, 2)`,
			expected: []any{float64(1), float64(2)},
		},
		"destructure_nested_tuple_element": {
			input: `
					a, inner = (1, (2, 3))
					inner.(1)
				`,
			expected: float64(3),
		},
		"destructure_list_element": {
			input: `
					l, n = ({1, 2}, 3)
					l.(1) + n
				`,
			expected: float64(5),
		},
		"destructure_record_element": {
			input: `
					point record = [ x number y number ]
					p point = {x = 1}
					q, n = (p, 2)
					q.x + n
				`,
			expected: float64(3),
		},
		"destructure_variable_tuple": {
			input: `
					pair = (3, 4)
					a, b = pair
					a * b
				`,
			expected: float64(12),
		},
		"destructure_copies_value": {
			input: `
					pair = ({1}, 2)
					l mutable, _ = pair
					l.(0) = 9
					(pair.(0).(0), l.(0))
				`,
			expected: []any{float64(1), float64(9)},
		},
		"destructure_mutable_target": {
			input: `
					a mutable, b = (1, 2)
					a = a + b
					a
				`,
			expected: float64(3),
		},
		"destructure_existing_mutable": {
			input: `
					a mutable = 1
					a, b = (5, 6)
					a + b
				`,
			expected: float64(11),
		},
		"destructure_swap": {
			input: `
					a mutable = 1
					b mutable = 2
					a, b = (b, a)
					(a, b)
				`,
			expected: []any{float64(2), float64(1)},
		},
		"destructure_annotated": {
			input: `
					a number, b string = (1, "s")
					(a, b)
				`,
			expected: []any{float64(1), "s"},
		},
		"destructure_union_annotation": {
			input: `
					v number or string, n = ("s", 2)
					v
				`,
			expected: shared.UnionValue{Tag: 0, Value: "s"},
		},
		"destructure_existing_union": {
			input: `
					v mutable number or string = 1
					v, n = ("s", 2)
					v
				`,
			expected: shared.UnionValue{Tag: 0, Value: "s"},
		},
		"destructure_function_element": {
			input: `
					add function<a number, b number -> number> = [a + b]
					f, x = (add, 3)
					f(x, x)
				`,
			expected: float64(6),
		},
		"destructure_function_type_annotation": {
			input: `
					inc function<n number -> number> = [n + 1]
					f function<n number -> number>, x = (inc, 1)
					f(x)
				`,
			expected: float64(2),
		},
		"destructure_type_closing_greater_equal": {
			input: `
					a, b list<number>= (1, {2})
					b.(0)
				`,
			expected: float64(2),
		},
		"destructure_in_block": {
			input: `
					(
						n = 0
						a, b = (1, 2)
						a + b
					)
				`,
			expected: float64(3),
		},
		"destructure_paren_block_first_statement_mutable": {
			input:    `(a mutable, b = (1, 2); a + b)`,
			expected: float64(3),
		},
		"destructure_first_statement_in_paren_block": {
			input: `
					a mutable = 0
					b mutable = 0
					(a, b = (1, 2)
					a + b)
					`,
			expected: float64(3),
		},
		"destructure_first_statement_in_paren_block_underscore": {
			input: `
					b mutable = 0
					(_, b = (1, 2)
					b)
					`,
			expected: float64(2),
		},
		"destructure_first_statement_in_paren_block_mutable_target": {
			input: `
					a mutable = 0
					(a, b mutable = (1, 2)
					a + b)
					`,
			expected: float64(3),
		},
		"destructure_in_function_body": {
			input: `
					f function<n number -> number> = [
						lo, hi = (n - 1, n + 1)
						lo * hi
					]
					f(3)
				`,
			expected: float64(8),
		},
		"destructure_closure_outer_mutable": {
			input: `
					count mutable = 0
					inc function<-> number> = [
						count, _ = (count + 1, 0)
						count
					]
					inc()
					inc()
					count
				`,
			expected: float64(2),
		},
		"destructure_in_each": {
			input: `
					total mutable = 0
					each i in 1 to 3 [
						lo, hi = (i, i * 10)
						total = total + lo + hi
					]
					total
				`,
			expected: float64(66),
		},
		"destructure_result_is_tuple": {
			input:    `a, b = (1, 2)`,
			expected: []any{float64(1), float64(2)},
		},
		"destructure_semicolon": {
			input:    `a, b = (1, 2); a + b`,
			expected: float64(3),
		},
		"tail_match_first_arm": {
			input: `
				f function<n number -> string> = [
					match n [
						0 "zero"
						_ "other"
					]
				]
				f(0)
				`,
			expected: "zero",
		},
		"tail_match_default_arm": {
			input: `
				f function<n number -> string> = [
					match n [
						0 "zero"
						_ "other"
					]
				]
				f(1)
				`,
			expected: "other",
		},
		"tail_match_guard": {
			input: `
				f function<n number -> string> = [
					match [
						n > 10 "big"
						_ "small"
					]
				]
				f(20)
				`,
			expected: "big",
		},
		"tail_match_type_binding": {
			input: `
				f function<v number or string -> string> = [
					match v [
						n number "number"
						s string s
					]
				]
				f("hi")
				`,
			expected: "hi",
		},
		"tail_match_union_result_first_arm": {
			input: `
				f function<b bool -> number or string> = [
					match b [
						true 1
						false 2
					]
				]
				f(true)
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(1)},
		},
		"tail_match_union_result_second_arm": {
			input: `
				f function<b bool -> number or string> = [
					match b [
						true 1
						false 2
					]
				]
				f(false)
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(2)},
		},
		"tail_match_nested_inner_value": {
			input: `
				f function<n number -> number> = [
					match n [
						0 0
						_ match n > 10 [
							true 10
							false f(n - 1)
						]
					]
				]
				f(20)
				`,
			expected: float64(10),
		},
		"tail_match_nested_inner_tail_call": {
			input: `
				f function<n number -> number> = [
					match n [
						0 0
						_ match n > 10 [
							true 10
							false f(n - 1)
						]
					]
				]
				f(5)
				`,
			expected: float64(0),
		},
		"tail_match_value_and_tail_call": {
			input: `
				f function<n number -> string> = [
					match n [
						0 "done"
						_ f(n - 1)
					]
				]
				f(100000)
				`,
			expected: "done",
		},
		"pipe_single_param": {
			input: `
				inc function<n number -> number> = [n + 1]
				4:inc()
				`,
			expected: float64(5),
		},
		"pipe_extra_args": {
			input: `
				sub function<a number, b number -> number> = [a - b]
				10:sub(3)
				`,
			expected: float64(7),
		},
		"pipe_chain": {
			input: `
				inc function<n number -> number> = [n + 1]
				double function<n number -> number> = [n * 2]
				4:inc():double()
				`,
			expected: float64(10),
		},
		"pipe_multiline_chain": {
			input: `
				inc function<n number -> number> = [n + 1]
				4
					:inc()
					# comment

					:inc()
				`,
			expected: float64(6),
		},
		"pipe_tuple_spread": {
			input: `
				sub function<a number, b number -> number> = [a - b]
				(10, 3):sub()
				`,
			expected: float64(7),
		},
		"pipe_tuple_param_multiple_args": {
			input: `
				sum function<t tuple<number, number> -> number> = [t.(0) + t.(1)]
				1:sum(2)
				`,
			expected: float64(3),
		},
		"pipe_binds_tighter_than_operator": {
			input: `
				inc function<n number -> number> = [n + 1]
				2 * 3:inc()
				`,
			expected: float64(8),
		},
		"pipe_binds_tighter_than_not": {
			input: `
				alwaysFalse function<b bool -> bool> = [false]
				not true:alwaysFalse()
				`,
			expected: true,
		},
		"pipe_field_after_call": {
			input: `
				point record = [x number y number]
				mk function<n number -> point> = [{x = n, y = 0}]
				3:mk().x
				`,
			expected: float64(3),
		},
		"pipe_index_after_call": {
			input: `
				incDec function<n number -> number, number> = [(n - 1, n + 1)]
				10:incDec().(1)
				`,
			expected: float64(11),
		},
		"pipe_returned_function": {
			input: `
				makeAdder function<n number -> function<m number -> number>> = [
					add function<m number -> number> = [n + m]
					add
				]
				5:makeAdder(1)()
				`,
			expected: float64(6),
		},
		"pipe_indexed_function": {
			input: `
				inc function<n number -> number> = [n + 1]
				fs = {inc}
				1:fs.(0)()
				`,
			expected: float64(2),
		},
		"pipe_record_literal_subject": {
			input: `
				point record = [x number y number]
				area function<p point -> number> = [p.x * p.y]
				{x = 2, y = 3}:area()
				`,
			expected: float64(6),
		},
		"pipe_union_param": {
			input: `
				f function<v number or string -> string> = [
					match v [
						n number "number"
						s string s
					]
				]
				1:f()
				`,
			expected: "number",
		},
		"pipe_with_after": {
			input: `
				point record = [x number y number]
				mk function<n number -> point> = [{x = n, y = 0}]
				p = 3:mk() with {y = 2}
				p.y
				`,
			expected: float64(2),
		},
		"pipe_match_value": {
			input: `
				2:match [
					0 "zero"
					2 "two"
					_ "other"
				]
				`,
			expected: "two",
		},
		"pipe_match_default": {
			input: `
				5:match [
					0 "zero"
					_ "other"
				]
				`,
			expected: "other",
		},
		"pipe_match_type": {
			input: `
				x number or string = "big"
				x:match [
					n number "number"
					s string s
				]
				`,
			expected: "big",
		},
		"pipe_match_after_call": {
			input: `
				inc function<n number -> number> = [n + 1]
				4:inc():match [
					5 "five"
					_ "other"
				]
				`,
			expected: "five",
		},
		"pipe_match_then_pipe": {
			input: `
				inc function<n number -> number> = [n + 1]
				1:match [
					1 10
					_ 0
				]:inc()
				`,
			expected: float64(11),
		},
		"pipe_match_multiline": {
			input: `
				2
					:match [
						2 "two"
						_ "other"
					]
				`,
			expected: "two",
		},
		"pipe_match_binds_tighter_than_operator": {
			input: `
				1 + 2:match [
					2 10
					_ 0
				]
				`,
			expected: float64(11),
		},
		"pipe_match_tail_call_deep_recursion": {
			input: `
				f function<n number -> number> = [
					n:match [
						0 0
						_ (n - 1):f()
					]
				]
				f(100000)
				`,
			expected: float64(0),
		},
		"pipe_each_values": {
			input: `
				sum mutable = 0
				{1, 2, 3}:each _, value [
					sum = sum + value
				]
				sum
				`,
			expected: float64(6),
		},
		"pipe_each_indexes": {
			input: `
				sum mutable = 0
				{5, 5, 5}:each i, _ [sum = sum + i]
				sum
				`,
			expected: float64(3),
		},
		"pipe_each_after_call": {
			input: `
				pair function<n number -> list<number>> = [{n, n}]
				sum mutable = 0
				3:pair():each _, v [sum = sum + v]
				sum
				`,
			expected: float64(6),
		},
		"pipe_each_variable": {
			input: `
				l = {1, 2}
				sum mutable = 0
				l:each _, v [sum = sum + v]
				sum
				`,
			expected: float64(3),
		},
		"pipe_tail_call_deep_recursion": {
			input: `
				f function<n number -> number> = [
					match n [
						0 0
						_ (n - 1):f()
					]
				]
				f(100000)
				`,
			expected: float64(0),
		},
		"tostring_number": {
			input:    `tostring(3.5)`,
			expected: "3.5",
		},
		"tostring_whole_number": {
			input:    `tostring(10)`,
			expected: "10",
		},
		"tostring_nan": {
			input:    `tostring(0 / 0)`,
			expected: "nan",
		},
		"tostring_inf": {
			input:    `tostring(1 / 0)`,
			expected: "inf",
		},
		"tostring_bool": {
			input:    `tostring(true)`,
			expected: "true",
		},
		"tostring_string": {
			input:    `tostring("hi")`,
			expected: "hi",
		},
		"tostring_list": {
			input:    `tostring({1, 2})`,
			expected: "{1, 2}",
		},
		"tostring_list_of_string": {
			input:    `tostring({"a", "b"})`,
			expected: `{"a", "b"}`,
		},
		"tostring_tuple": {
			input:    `tostring((1, "a"))`,
			expected: `(1, "a")`,
		},
		"tostring_record": {
			input: `
				point record = [x number y number]
				p point = {x=1, y=2}
				tostring(p)
				`,
			expected: "point{x=1, y=2}",
		},
		"tostring_union": {
			input: `
				x string or number = 5
				tostring(x)
				`,
			expected: "5",
		},
		"tostring_function": {
			input: `
				f function<n number -> number> = [n]
				tostring(f)
				`,
			expected: "function",
		},
		"tostring_pipe": {
			input:    `5:tostring()`,
			expected: "5",
		},
		"tostring_concat": {
			input:    `"n=" .. tostring(1)`,
			expected: "n=1",
		},
		"tostring_tail_position": {
			input: `
				f function<n number -> string> = [tostring(n)]
				f(2)
				`,
			expected: "2",
		},
		"length_string": {
			input:    `length("hello")`,
			expected: float64(5),
		},
		"length_multibyte_string": {
			input:    `length("héllo")`,
			expected: float64(5),
		},
		"length_list": {
			input:    `length({1, 2, 3})`,
			expected: float64(3),
		},
		"length_tuple": {
			input:    `length((1, "a"))`,
			expected: float64(2),
		},
		"length_record": {
			input: `
				point record = [x number y number]
				p point
				length(p)
				`,
			expected: float64(2),
		},
		"length_pipe": {
			input:    `{1, 2}:length()`,
			expected: float64(2),
		},
		"length_tail_position": {
			input: `
				f function<l list<number> -> number> = [length(l)]
				f({1, 2, 3})
				`,
			expected: float64(3),
		},
		"panic_first_arm_not_hit": {
			input: `
				match 1 [
					0 panic("zero")
					_ "other"
				]
				`,
			expected: "other",
		},
		"panic_last_arm_not_hit": {
			input: `
				match 1 [
					1 "one"
					_ panic("other")
				]
				`,
			expected: "one",
		},
		"panic_tail_arm_not_hit": {
			input: `
				safe function<a number, b number -> number> = [
					match b [
						0 panic("div by zero")
						_ a / b
					]
				]
				safe(6, 2)
				`,
			expected: float64(3),
		},
		"panic_tail_union_arm_not_hit": {
			input: `
				f function<n number -> string or number> = [
					match n [
						0 panic("zero")
						1 "one"
						_ "many"
					]
				]
				f(1)
				`,
			expected: shared.UnionValue{Tag: 0, Value: "one"},
		},
		"panic_operation_not_reached": {
			input: `
				match false [
					true 1 + panic("x")
					_ 2
				]
				`,
			expected: float64(2),
		},
		"panic_logical_short_circuit": {
			input:    `false and panic("x")`,
			expected: false,
		},
		"error_declaration": {
			input: `
				errA error = "failed"
				tostring(errA)
				`,
			expected: "failed",
		},
		"error_concat_part": {
			input: `
				errA error = "failed to open file"
				tostring(errA.."filename")
				`,
			expected: "failed to open file: filename",
		},
		"error_concat_parts": {
			input: `
				errA error = "failed"
				tostring(errA.."a".."b")
				`,
			expected: "failed: a, b",
		},
		"error_concat_parenthesised_part": {
			input: `
				errA error = "failed"
				tostring(errA..("n: "..tostring(1)))
				`,
			expected: "failed: n: 1",
		},
		"error_concat_error": {
			input: `
				errFailOpenFile error = "failed to open file"
				errFailReadFile error = "failed to read file"
				err mutable = errFailOpenFile.."filename"
				err = err..errFailReadFile
				tostring(err)
				`,
			expected: "failed to open file: filename; failed to read file",
		},
		"error_concat_part_after_wrap": {
			input: `
				errA error = "a"
				errB error = "b"
				tostring(errA..errB.."x")
				`,
			expected: "a; b: x",
		},
		"error_concat_value_semantics": {
			input: `
				errA error = "a"
				withPart = errA.."x"
				tostring(errA)
				`,
			expected: "a",
		},
		"error_equal_same": {
			input: `
				errA error = "a"
				errA == errA
				`,
			expected: true,
		},
		"error_equal_same_message_different_declaration": {
			input: `
				errA error = "a"
				errB error = "a"
				errA == errB
				`,
			expected: false,
		},
		"error_equal_ignores_parts": {
			input: `
				errA error = "a"
				(errA.."x") == (errA.."y")
				`,
			expected: true,
		},
		"error_equal_shared_id_after_wrap": {
			input: `
				errA error = "a"
				errB error = "b"
				errA..errB == errB
				`,
			expected: true,
		},
		"error_equal_different": {
			input: `
				errA error = "a"
				errB error = "b"
				errA == errB
				`,
			expected: false,
		},
		"error_not_equal_same": {
			input: `
				errA error = "a"
				errA..errA != errA
				`,
			expected: false,
		},
		"error_not_equal_different": {
			input: `
				errA error = "a"
				errB error = "b"
				errA != errB
				`,
			expected: true,
		},
		"error_length_single": {
			input: `
				errA error = "a"
				length(errA.."x")
				`,
			expected: float64(1),
		},
		"error_length_joined": {
			input: `
				errA error = "a"
				errB error = "b"
				length(errA..errB)
				`,
			expected: float64(2),
		},
		"error_index": {
			input: `
				errA error = "a"
				errB error = "b"
				err = errA.."x"..errB
				tostring(err.(0)).."|"..tostring(err.(1))
				`,
			expected: "a: x|b",
		},
		"error_index_equal": {
			input: `
				errA error = "a"
				errB error = "b"
				err = errA..errB
				(err.(1) == errB) and (err.(0) != errB)
				`,
			expected: true,
		},
		"error_each": {
			input: `
				errA error = "a"
				errB error = "b"
				s mutable = ""
				each i, e in errA..errB [
					s = s..tostring(i)..tostring(e)
				]
				s
				`,
			expected: "0a1b",
		},
		"error_each_piped": {
			input: `
				errA error = "a"
				errB error = "b"
				count mutable = 0
				(errA..errB):each _, e [
					count = count + length(e)
				]
				count
				`,
			expected: float64(2),
		},
		"error_mutable_reassign": {
			input: `
				errA error = "a"
				errB error = "b"
				err mutable = errA
				err = errB
				tostring(err)
				`,
			expected: "b",
		},
		"error_union_return": {
			input: `
				errTooBig error = "too big"
				f function<n number -> number or error> = [errTooBig..tostring(n)]
				f(20):match [
					n number "ok"
					e error tostring(e)
				]
				`,
			expected: "too big: 20",
		},
		"error_union_return_value": {
			input: `
				errTooBig error = "too big"
				f function<n number -> number or error> = [n]
				f(5):match [
					n number "ok"
					e error tostring(e)
				]
				`,
			expected: "ok",
		},
		"error_match_guard": {
			input: `
				errA error = "a"
				errB error = "b"
				e = errA.."x"
				match [
					e == errB "b"
					e == errA "a"
					_ "other"
				]
				`,
			expected: "a",
		},
		"error_in_list": {
			input: `
				errA error = "a"
				tostring({errA.."x"})
				`,
			expected: "{a: x}",
		},
		"remainder": {
			input: `
				7 % 3
				`,
			expected: float64(1),
		},
		"remainder_negative_dividend": {
			input: `
				(0 - 7) % 3
				`,
			expected: float64(-1),
		},
		"remainder_negative_divisor": {
			input: `
				7 % (0 - 3)
				`,
			expected: float64(1),
		},
		"remainder_fraction": {
			input: `
				5.5 % 2
				`,
			expected: float64(1.5),
		},
		"remainder_zero_divisor": {
			input: `
				tostring(7 % 0)
				`,
			expected: "nan",
		},
		"modulo": {
			input: `
				7 %% 3
				`,
			expected: float64(1),
		},
		"modulo_negative_dividend": {
			input: `
				(0 - 7) %% 3
				`,
			expected: float64(2),
		},
		"modulo_negative_divisor": {
			input: `
				7 %% (0 - 3)
				`,
			expected: float64(-2),
		},
		"modulo_both_negative": {
			input: `
				(0 - 7) %% (0 - 3)
				`,
			expected: float64(-1),
		},
		"modulo_zero_result_negative_dividend": {
			input: `
				tostring((0 - 6) %% 3)
				`,
			expected: "0",
		},
		"modulo_zero_divisor": {
			input: `
				tostring(7 %% 0)
				`,
			expected: "nan",
		},
		"remainder_left_to_right": {
			input: `
				7 % 3 + 1
				`,
			expected: float64(2),
		},
		"modulo_left_to_right": {
			input: `
				2 + 7 %% 3
				`,
			expected: float64(0),
		},
		"remainder_then_modulo": {
			input: `
				(0 - 7) % 4 %% 4
				`,
			expected: float64(1),
		},
		"integer_division": {
			input: `
				7 // 2
				`,
			expected: float64(3),
		},
		"integer_division_no_spaces": {
			input: `
				7//2
				`,
			expected: float64(3),
		},
		"integer_division_negative_dividend": {
			input: `
				(0 - 7) // 2
				`,
			expected: float64(-4),
		},
		"integer_division_negative_divisor": {
			input: `
				7 // (0 - 2)
				`,
			expected: float64(-4),
		},
		"integer_division_both_negative": {
			input: `
				(0 - 7) // (0 - 2)
				`,
			expected: float64(3),
		},
		"integer_division_exact": {
			input: `
				6 // 3
				`,
			expected: float64(2),
		},
		"integer_division_fractional": {
			input: `
				7.5 // 2
				`,
			expected: float64(3),
		},
		"integer_division_zero_divisor": {
			input: `
				tostring(7 // 0)
				`,
			expected: "inf",
		},
		"integer_division_negative_zero_divisor": {
			input: `
				tostring((0 - 7) // 0)
				`,
			expected: "-inf",
		},
		"integer_division_zero_by_zero": {
			input: `
				tostring(0 // 0)
				`,
			expected: "nan",
		},
		"integer_division_left_to_right": {
			input: `
				2 + 7 // 2
				`,
			expected: float64(4),
		},
		"integer_division_pairs_with_modulo": {
			input: `
				((0 - 7) // 2) * 2 + ((0 - 7) %% 2)
				`,
			expected: float64(-7),
		},
		"power": {
			input: `
				2 ^ 10
				`,
			expected: float64(1024),
		},
		"power_no_spaces": {
			input: `
				2^10
				`,
			expected: float64(1024),
		},
		"power_negative_literal_exponent": {
			input: `
				2 ^ -1
				`,
			expected: float64(0.5),
		},
		"power_negative_literal_base": {
			input: `
				-2 ^ 2
				`,
			expected: float64(4),
		},
		"power_negative_base_odd": {
			input: `
				(0 - 2) ^ 3
				`,
			expected: float64(-8),
		},
		"power_half": {
			input: `
				9 ^ 0.5
				`,
			expected: float64(3),
		},
		"power_fractional": {
			input: `
				2 ^ 1.5
				`,
			expected: float64(2.82842712474619),
		},
		"power_zero_exponent": {
			input: `
				0 ^ 0
				`,
			expected: float64(1),
		},
		"power_left_to_right": {
			input: `
				2 ^ 3 ^ 2
				`,
			expected: float64(64),
		},
		"power_after_addition": {
			input: `
				2 + 3 ^ 2
				`,
			expected: float64(25),
		},
		"power_zero_negative_exponent": {
			input: `
				tostring(0 ^ -1)
				`,
			expected: "inf",
		},
		"power_negative_base_fractional": {
			input: `
				tostring((0 - 8) ^ 1.5)
				`,
			expected: "nan",
		},
		"tonumber_number": {
			input: `
				tonumber("3.5"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "3.5",
		},
		"tonumber_whole_number": {
			input: `
				tonumber("42"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "42",
		},
		"tonumber_negative": {
			input: `
				tonumber("-0.25"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "-0.25",
		},
		"tonumber_nan": {
			input: `
				tonumber("nan"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "nan",
		},
		"tonumber_inf": {
			input: `
				tonumber("inf"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "inf",
		},
		"tonumber_negative_inf": {
			input: `
				tonumber("-inf"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "-inf",
		},
		"tonumber_invalid": {
			input: `
				tonumber("abc"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: abc",
		},
		"builtin_error_matches_tonumber_call_sites": {
			input: `
				first = tonumber("x"):match [
					n number false
					e error e == errInvalidNumber
				]
				second = tonumber("y"):match [
					n number false
					e error e == errInvalidNumber
				]
				tostring(first)..tostring(second)
				`,
			expected: "truetrue",
		},
		"builtin_error_renders": {
			input:    `tostring(errInvalidNumber)`,
			expected: "invalid number",
		},
		"builtin_error_not_equal_declared": {
			input: `
				errFoo error = "foo"
				errFoo == errInvalidNumber
				`,
			expected: false,
		},
		"tonumber_empty": {
			input: `
				tonumber(""):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: ",
		},
		"tonumber_leading_space": {
			input: `
				tonumber(" 1"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number:  1",
		},
		"tonumber_trailing_space": {
			input: `
				tonumber("1 "):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: 1 ",
		},
		"tonumber_plus_sign": {
			input: `
				tonumber("+1"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: +1",
		},
		"tonumber_exponent": {
			input: `
				tonumber("1e5"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: 1e5",
		},
		"tonumber_leading_decimal": {
			input: `
				tonumber(".5"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: .5",
		},
		"tonumber_trailing_decimal": {
			input: `
				tonumber("5."):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: 5.",
		},
		"tonumber_hex": {
			input: `
				tonumber("0x1p3"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: 0x1p3",
		},
		"tonumber_underscore": {
			input: `
				tonumber("1_000"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: 1_000",
		},
		"tonumber_capitalised_inf": {
			input: `
				tonumber("Inf"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: Inf",
		},
		"tonumber_infinity": {
			input: `
				tonumber("infinity"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: infinity",
		},
		"tonumber_variable": {
			input: `
				s = "8"
				match tonumber(s) [
					n number n * 2
					e error 0
				]
				`,
			expected: float64(16),
		},
		"tonumber_round_trip": {
			input: `
				x = (0 - 1) / 3
				match tonumber(tostring(x)) [
					n number n == x
					e error false
				]
				`,
			expected: true,
		},
		"tonumber_piped": {
			input: `
				"12":tonumber():match [
					n number n
					e error 0
				]
				`,
			expected: float64(12),
		},
		"tonumber_annotated": {
			input: `
				x number or error = tonumber("5")
				match x [
					n number n
					e error 0
				]
				`,
			expected: float64(5),
		},
		"tonumber_propagate_success": {
			input: `
				double function<s string -> number or error> = [
					n = tonumber(s)?
					n * 2
				]
				double("4"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "8",
		},
		"tonumber_propagate_error": {
			input: `
				double function<s string -> number or error> = [
					n = tonumber(s)?
					n * 2
				]
				double("x"):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "invalid number: x",
		},
		"tonumber_function_result": {
			input: `
				parse function<s string -> number or error> = [tonumber(s)]
				parse("7"):match [
					n number n
					e error 0
				]
				`,
			expected: float64(7),
		},
		"tonumber_error_context": {
			input: `
				match tonumber("x") [
					n number ""
					e error tostring(e..("line 3"))
				]
				`,
			expected: "invalid number: x, line 3",
		},
		"error_propagate_top_level": {
			input: `
				ok function<-> number or error> = [1]
				n = ok()?
				n + 1
				`,
			expected: float64(2),
		},
		"error_propagate_top_level_narrow_union": {
			input: `
				read function<-> number or string or error> = ["x"]
				v = read()?
				match v [
					n number "number"
					s string s
				]
				`,
			expected: "x",
		},
		"error_propagate_success": {
			input: `
				errBad error = "bad"
				ok function<-> number or error> = [1]
				fail function<-> number or error> = [errBad]
				f function<-> number or error> = [
					n = ok()?
					n * 2
				]
				f():match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "2",
		},
		"error_propagate_error": {
			input: `
				errBad error = "bad"
				ok function<-> number or error> = [1]
				fail function<-> number or error> = [errBad]
				f function<-> number or error> = [
					n = fail()?
					n * 2
				]
				f():match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "bad",
		},
		"error_propagate_nested_block": {
			input: `
				errBad error = "bad"
				ok function<-> number or error> = [1]
				fail function<-> number or error> = [errBad]
				f function<-> number or error> = [
					x = (
						n = fail()?
						n + 1
					)
					x * 10
				]
				f():match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "bad",
		},
		"error_propagate_match_arm": {
			input: `
				errBad error = "bad"
				ok function<-> number or error> = [1]
				fail function<-> number or error> = [errBad]
				f function<go bool -> number or error> = [
					match go [
						true fail()? + 1
						false 0
					]
				]
				f(true):match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "bad",
		},
		"error_propagate_each_body": {
			input: `
				errBad error = "bad"
				ok function<-> number or error> = [1]
				fail function<-> number or error> = [errBad]
				f function<-> number or error> = [
					total mutable = 0
					each _, g in {ok, fail} [
						total = total + g()?
					]
					total
				]
				f():match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "bad",
		},
		"error_propagate_error_result": {
			input: `
				errBad error = "bad"
				ok function<-> number or error> = [1]
				fail function<-> number or error> = [errBad]
				check function<-> error> = [
					n = fail()?
					errBad..tostring(n)
				]
				tostring(check())
				`,
			expected: "bad",
		},
		"error_propagate_tuple_destructure": {
			input: `
				pair function<-> tuple<number, string> or error> = [(1, "a")]
				f function<-> string or error> = [
					a, b = pair()?
					b..tostring(a)
				]
				f():match [
					s string s
					e error tostring(e)
				]
				`,
			expected: "a1",
		},
		"error_propagate_pipe": {
			input: `
				errBad error = "bad"
				ok function<-> number or error> = [1]
				fail function<-> number or error> = [errBad]
				f function<-> string or error> = [ok()?:tostring()]
				f():match [
					s string s
					e error tostring(e)
				]
				`,
			expected: "1",
		},
		"error_propagate_tail": {
			input: `
				errBad error = "bad"
				ok function<-> number or error> = [1]
				fail function<-> number or error> = [errBad]
				f function<-> number or error> = [fail()?]
				f():match [
					n number tostring(n)
					e error tostring(e)
				]
				`,
			expected: "bad",
		},
		"error_propagate_narrow_union": {
			input: `
				read function<-> number or string or error> = ["one"]
				f function<-> string or error> = [
					v = read()?
					v:match [
						n number tostring(n)
						s string s
					]
				]
				f():match [
					s string s
					e error tostring(e)
				]
				`,
			expected: "one",
		},
		"error_propagate_nearest_function": {
			input: `
				errBad error = "bad"
				ok function<-> number or error> = [1]
				fail function<-> number or error> = [errBad]
				outer function<-> string> = [
					inner function<-> number or error> = [fail()?]
					inner():match [
						n number "value"
						e error "inner returned "..tostring(e)
					]
				]
				outer()
				`,
			expected: "inner returned bad",
		},
		"success_propagate_literal": {
			input: `
				f function<-> number or error> = [1!]
				match f() [
					n number n
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_plain_value": {
			input: `
				f function<s string -> string> = [s!]
				f("ok")
				`,
			expected: "ok",
		},
		"success_propagate_none": {
			input: `
				f function<-> none or error> = [none!]
				match f() [
					n none true
					e error false
				]
				`,
			expected: true,
		},
		"success_propagate_nested_error_value": {
			input: `
				errBad error = "bad"
				f function<xs list<error> -> list<error> or number> = [xs!]
				match f({errBad}) [
					xs list<error> length(xs)
					n number 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_plain_error_continues": {
			input: `
				errBad error = "bad"
				f function<-> string> = [
					e = errBad!
					tostring(e)
				]
				f()
				`,
			expected: "bad",
		},
		"success_propagate_error_result": {
			input: `
				errBad error = "bad"
				f function<-> error> = [errBad!]
				tostring(f())
				`,
			expected: "bad",
		},
		"success_propagate_single_non_error_member": {
			input: `
				errBad error = "bad"
				source function<ok bool -> number or error> = [
					match ok [
						true 7
						false errBad
					]
				]
				f function<ok bool -> number or error> = [
					e = source(ok)!
					e
				]
				a = match f(true) [
					n number tostring(n)
					e error tostring(e)
				]
				b = match f(false) [
					n number tostring(n)
					e error tostring(e)
				]
				a .. "|" .. b
				`,
			expected: "7|bad",
		},
		"success_propagate_multiple_non_error_members": {
			input: `
				errBad error = "bad"
				source function<which number -> number or string or error> = [
					match which [
						0 1
						1 "hi"
						_ errBad
					]
				]
				f function<which number -> number or string or error> = [
					e = source(which)!
					e
				]
				label function<which number -> string> = [
					match f(which) [
						n number tostring(n)
						s string s
						e error tostring(e)
					]
				]
				label(0) .. "|" .. label(1) .. "|" .. label(2)
				`,
			expected: "1|hi|bad",
		},
		"success_propagate_widened_result": {
			input: `
				errBad error = "bad"
				source function<which number -> number or string or error> = [
					match which [
						0 1
						1 "hi"
						_ errBad
					]
				]
				f function<which number -> number or string or bool or error> = [
					e = source(which)!
					e
				]
				label function<which number -> string> = [
					match f(which) [
						n number tostring(n)
						s string s
						b bool "bool"
						e error tostring(e)
					]
				]
				label(0) .. "|" .. label(1) .. "|" .. label(2)
				`,
			expected: "1|hi|bad",
		},
		"success_propagate_nearest_function": {
			input: `
				inner function<-> number or error> = [1!]
				outer function<-> string or error> = [
					match inner() [
						n number tostring(n)
						e error tostring(e)
					]
				]
				match outer() [
					s string s
					e error "err"
				]
				`,
			expected: "1",
		},
		"success_propagate_single_evaluation": {
			input: `
				count mutable = 0
				next function<-> number or error> = [
					count = count + 1
					7
				]
				f function<-> number or error> = [next()!]
				match f() [
					n number count
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_single_evaluation_error": {
			input: `
				errBad error = "bad"
				count mutable = 0
				next function<-> number or error> = [
					count = count + 1
					errBad
				]
				f function<-> number or error> = [
					e = next()!
					e
				]
				match f() [
					n number 0
					e error count
				]
				`,
			expected: float64(1),
		},
		"success_propagate_block_after_exit": {
			input: `
				f function<-> number or error> = [
					1!
					"ignored"
				]
				match f() [
					n number n
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_match_arm_after_exit": {
			input: `
				f function<-> number or error> = [
					match true [
						true (
							1!
							"ignored"
						)
						false 2
					]
				]
				match f() [
					n number n
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_while_condition_after_exit": {
			input: `
				f function<-> number or error> = [
					while (
						1!
						true
					) [0]
					"ignored"
				]
				match f() [
					n number n
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_short_circuit_after_exit": {
			input: `
				f function<-> number or error> = [
					(1! and true)
					"ignored"
				]
				match f() [
					n number n
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_index_literal": {
			input: `
				f function<-> number> = [{5, 6}.(1!)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_tostring_arg": {
			input: `
				f function<-> number> = [tostring(1!)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_list_literal": {
			input: `
				f function<-> number> = [length({1!, 2})]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_tuple_literal": {
			input: `
				f function<-> number> = [(1!, 2).(1)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_map_literal": {
			input: `
				f function<-> number> = [length({"a" = 1!})]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_call_arg": {
			input: `
				g function<n number -> number> = [n]
				f function<-> number> = [g(1!)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_spawn_arg": {
			input: `
				g function<n number -> number> = [n]
				f function<-> number> = [
					h = spawn g(1!)
					2
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_record_literal_assignment": {
			input: `
				point record = [x number = 1]
				f function<-> number> = [
					p point = {x = 1!}
					"ignored"
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_assign_index_value": {
			input: `
				f function<-> number> = [
					xs mutable list<number> = {1, 2}
					xs.(0) = 1!
					9
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_assign_index_operand": {
			input: `
				f function<-> number> = [
					xs mutable list<number> = {1, 2}
					xs.(1!) = 2
					9
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_each_range_never": {
			input: `
				f function<-> number> = [each i in 1! to 2 [i]]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_match_subject_operation": {
			input: `
				f function<-> number> = [
					match (1! + 1) [
						_ "ignored"
					]
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_match_subject_pattern": {
			input: `
				f function<-> number> = [
					match 1! [
						1 2
						_ 3
					]
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_match_subject_typed_arm": {
			input: `
				f function<-> number> = [
					match 1! [
						n number n
						_ 2
					]
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_then_error_propagate": {
			input: `
				f function<-> number> = [1!?]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_both_operands": {
			input: `
				f function<-> number> = [1! + 2!]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_both_never_concat": {
			input: `
				f function<-> number> = [1! .. 2!]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_record_default_never": {
			input: `
				f function<-> number> = [
					point record = [x number = 1!]
					"ignored"
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_unreachable_tail_context": {
			input: `
				point record = [x number = 1]
				f function<-> point> = [
					p point
					p!
					{x = 2}
				]
				f().x
				`,
			expected: float64(1),
		},
		"success_propagate_unreachable_tail_union_context": {
			input: `
				point record = [x number = 1]
				f function<-> point or error> = [
					p point
					p!
					{x = 2}
				]
				match f() [
					p point p.x
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_destructure_never": {
			input: `
				f function<-> number> = [
					a number, b number = 1!
					a
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_destructure_never_unannotated": {
			input: `
				f function<-> number> = [
					a, b = 1!
					a
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_record_literal_context": {
			input: `
				point record = [x number]
				f function<-> point or error> = [{x = 1}!]
				match f() [
					p point p.x
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_generic_output_inference": {
			input: `
				empty function<-> list<*T>> = [
					xs list<*T>
					xs
				]
				f function<-> list<number> or error> = [empty()!]
				match f() [
					xs list<number> length(xs) + 1
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_unreachable_tail_generic_output": {
			input: `
				empty function<-> list<*T>> = [
					xs list<*T>
					xs
				]
				f function<-> list<number> or error> = [
					xs list<number> = {1}
					xs!
					empty()
				]
				match f() [
					xs list<number> length(xs)
					e error 0
				]
				`,
			expected: float64(1),
		},
		"success_propagate_short_circuit_right_never": {
			input: `
				f function<-> bool or number> = [false and 1!]
				match f() [
					b bool b
					n number false
				]
				`,
			expected: false,
		},
		"success_propagate_match_guard_exits": {
			input: `
				f function<-> number> = [match [
					1! "x"
					_ "y"
				]]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_match_guard_after_reachable_arm": {
			input: `
				f function<-> number> = [match [
					false 0
					1! 0
					_ 0
				]]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_match_guard_statement": {
			input: `
				f function<-> number> = [
					match [
						1! "x"
						_ "y"
					]
					2
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_tuple_index_never": {
			input: `
				f function<-> number> = [(4, 5).(1!)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_tuple_target_never": {
			input: `
				f function<-> number> = [(1!).(0)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_field_target_never": {
			input: `
				point record = [x number]
				f function<-> number> = [(1!).x]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_call_target_never": {
			input: `
				f function<-> number> = [(1!)()]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_slice_target_never": {
			input: `
				f function<-> number> = [(1!).(0 to 1)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_generic_never_arg_other_infers": {
			input: `
				same function<a *T, b *T -> *T> = [a]
				f function<-> number> = [same(1!, "x")]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_generic_never_arg_context_infers": {
			input: `
				only function<a *T -> *T> = [a]
				f function<-> number> = [only(1!)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_generic_never_arg_second": {
			input: `
				same function<a *T, b *T -> *T> = [a]
				f function<-> number> = [same("x", 1!)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_unreachable_spawn_not_waited": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					1!
					h = spawn double(2)
					wait(h)
					h
					2
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_unreachable_operand_exit": {
			input: `
				f function<-> number> = [1! + "x"!]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_unreachable_call_arg_exit": {
			input: `
				add2 function<a number, b number -> number> = [a + b]
				f function<-> number> = [add2(1!, "x"!)]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_unreachable_list_element_exit": {
			input: `
				f function<-> number> = [{1!, "x"!}]
				f()
				`,
			expected: float64(1),
		},
		"negative_literal": {
			input:    `-20`,
			expected: float64(-20),
		},
		"negative_decimal": {
			input:    `-1.5`,
			expected: -1.5,
		},
		"negative_assign_typed": {
			input: `
				x number = -1
				x
				`,
			expected: float64(-1),
		},
		"subtract_negative": {
			input:    `5 - -3`,
			expected: float64(8),
		},
		"subtract_tight": {
			input:    `5-3`,
			expected: float64(2),
		},
		"subtract_space_before": {
			input:    `5 -3`,
			expected: float64(2),
		},
		"subtract_variable_tight": {
			input: `
				x = 5
				x-3
				`,
			expected: float64(2),
		},
		"negative_in_list": {
			input:    `{-1, -2}`,
			expected: []any{float64(-1), float64(-2)},
		},
		"negative_call_arg": {
			input: `
				inc function<n number -> number> = [n + 1]
				inc(-1)
				`,
			expected: float64(0),
		},
		"negative_pipe": {
			input: `
				double function<n number -> number> = [n * 2]
				-2:double()
				`,
			expected: float64(-4),
		},
		"subtract_negative_pipe": {
			input: `
				double function<n number -> number> = [n * 2]
				10 -2:double()
				`,
			expected: float64(6),
		},
		"negative_match_pattern": {
			input: `
				match -1 [
					-1 "neg"
					0 "zero"
					_ "pos"
				]
				`,
			expected: "neg",
		},
		"negative_match_arm_body": {
			input: `
				match 1 [
					1 -1
					_ 0
				]
				`,
			expected: float64(-1),
		},
		"negative_tostring": {
			input:    `tostring(-20)`,
			expected: "-20",
		},
		"map_literal_lookup": {
			input: `
				captains map<string, string> = {"Picard" = "Patrick Stewart", "Kirk" = "William Shatner"}
				match captains.("Picard") [
					s string s
					missing none "unknown"
				]
				`,
			expected: "Patrick Stewart",
		},
		"map_inferred_literal_lookup": {
			input: `
				m = {"a" = 1, "b" = 2}
				match m.("b") [
					n number n
					missing none 0
				]
				`,
			expected: float64(2),
		},
		"map_lookup_missing_tostring": {
			input: `
				m = {"Picard" = "Patrick Stewart"}
				match m.("Janeway") [
					s string s
					missing none tostring(missing)
				]
				`,
			expected: "none",
		},
		"map_lookup_missing_is_none": {
			input: `
				m = {"a" = 1}
				match m.("z") [
					n number false
					missing none missing == none
				]
				`,
			expected: true,
		},
		"map_lookup_number_key": {
			input: `
				m = {1 = "one", -2 = "minus two"}
				match m.(-2) [
					s string s
					missing none "missing"
				]
				`,
			expected: "minus two",
		},
		"map_lookup_negative_zero_key": {
			input: `
				m = {-0 = "zero"}
				match m.(0) [
					s string s
					missing none "missing"
				]
				`,
			expected: "zero",
		},
		"map_set_insert_and_update": {
			input: `
				scores mutable = {"a" = 1, "b" = 2}
				scores.("c") = 3
				scores.("a") = 10
				tostring(scores)
				`,
			expected: `{"a" = 10, "b" = 2, "c" = 3}`,
		},
		"map_set_from_closure": {
			input: `
				scores mutable = {"a" = 1}
				add function<k string, v number -> number> = [
					scores.(k) = v
					v
				]
				add("b", 2)
				tostring(scores)
				`,
			expected: `{"a" = 1, "b" = 2}`,
		},
		"map_set_expression_key": {
			input: `
				m mutable map<string, number> = {"a" = 1}
				k = "b"
				m.(k .. "c") = 2
				tostring(m)
				`,
			expected: `{"a" = 1, "bc" = 2}`,
		},
		"map_value_semantics": {
			input: `
				a = {"a" = 1}
				b mutable = a
				b.("b") = 2
				(length(a), length(b))
				`,
			expected: []any{float64(1), float64(2)},
		},
		"map_length": {
			input:    `length({"a" = 1, "b" = 2, "c" = 3})`,
			expected: float64(3),
		},
		"interpolation_variable": {
			input: `
				name = "Picard"
				"name: %(name)"
				`,
			expected: `name: Picard`,
		},
		"interpolation_operation": {
			input:    `"total: %(1 + 2)"`,
			expected: `total: 3`,
		},
		"interpolation_only": {
			input:    `"%(1)"`,
			expected: `1`,
		},
		"interpolation_adjacent": {
			input:    `"%(1)%(2)"`,
			expected: `12`,
		},
		"interpolation_text_around": {
			input:    `"a%(1)b%(true)c"`,
			expected: `a1btruec`,
		},
		"interpolation_list": {
			input:    `"ids: %({1, 2})"`,
			expected: `ids: {1, 2}`,
		},
		"interpolation_none": {
			input:    `"%(none)"`,
			expected: `none`,
		},
		"interpolation_nested": {
			input: `
				name = "Picard"
				"a %("b %(name)")"
				`,
			expected: `a b Picard`,
		},
		"interpolation_parens": {
			input:    `"%((1 + 2) * 3)"`,
			expected: `9`,
		},
		"interpolation_index": {
			input:    `"%({5, 6}.(1))"`,
			expected: `6`,
		},
		"interpolation_modulo": {
			input:    `"%(7 % 3)"`,
			expected: `1`,
		},
		"interpolation_percent_alone": {
			input:    `"100%"`,
			expected: `100%`,
		},
		"interpolation_percent_before": {
			input:    `"%%(1)"`,
			expected: `%1`,
		},
		"interpolation_literal": {
			input:    `"\%(name)"`,
			expected: `%(name)`,
		},
		"interpolation_multiline": {
			input: `
				"x %(
				1
				)"
				`,
			expected: `x 1`,
		},
		"interpolation_pipe": {
			input: `
				double function<n number -> number> = [n * 2]
				"%(4:double())"
				`,
			expected: `8`,
		},
		"interpolation_pipe_subject": {
			input: `
				size = "n=%(10)":length()
				tostring(size)
				`,
			expected: `4`,
		},
		"interpolation_closure": {
			input: `
				name = "Picard"
				greet function<-> string> = ["hi %(name)"]
				greet()
				`,
			expected: `hi Picard`,
		},
		"interpolation_generic": {
			input: `
				show function<v *T -> string> = ["<%(v)>"]
				show(1) .. show("a")
				`,
			expected: `<1><a>`,
		},
		"interpolation_match": {
			input: `
				"%(match 1 [
				1 "one"
				_ "other"
				])"
				`,
			expected: `one`,
		},
		"interpolation_operator_order": {
			input:    `"a" .. "b%(1)" .. "c"`,
			expected: `ab1c`,
		},
		"interpolation_map_key_parens": {
			input:    `tostring({("k%(1)") = 2})`,
			expected: `{"k1" = 2}`,
		},
		"interpolation_error_value": {
			input: `
				errBad error = "bad"
				"%(errBad.."%(1)")"
				`,
			expected: `bad: 1`,
		},
		"interpolation_tostring_nested_escaped": {
			input:    `tostring({"a\%(b", "c%d"})`,
			expected: `{"a\%(b", "c%d"}`,
		},
		"string_escape_newline": {
			input:    `"a\nb"`,
			expected: "a\nb",
		},
		"string_escape_carriage_return": {
			input:    `"a\rb"`,
			expected: "a\rb",
		},
		"string_escape_tab": {
			input:    `"a\tb"`,
			expected: "a\tb",
		},
		"string_escape_quote": {
			input:    `"say \"hi\""`,
			expected: `say "hi"`,
		},
		"string_escape_backslash": {
			input:    `"C:\\new"`,
			expected: `C:\new`,
		},
		"string_escape_length": {
			input:    `length("\t\"\\")`,
			expected: float64(3),
		},
		"string_escape_equal": {
			input:    `"\"" == ("" .. "\"")`,
			expected: true,
		},
		"string_raw_newline": {
			input: `"a
b"`,
			expected: "a\nb",
		},
		"string_escape_tostring_top_level_raw": {
			input:    `tostring("a\"b")`,
			expected: `a"b`,
		},
		"string_escape_tostring_list": {
			input:    `tostring({"a\"b", "c\\d", "e\nf\tg\rh"})`,
			expected: `{"a\"b", "c\\d", "e\nf\tg\rh"}`,
		},
		"string_escape_tostring_tuple": {
			input:    `tostring((1, "x\ny"))`,
			expected: `(1, "x\ny")`,
		},
		"string_escape_tostring_record": {
			input: `
				note record = [text string]
				n note = {text="say \"hi\""}
				tostring(n)
				`,
			expected: `note{text="say \"hi\""}`,
		},
		"string_escape_tostring_map": {
			input:    `tostring({"k\"" = "v\t"})`,
			expected: `{"k\"" = "v\t"}`,
		},
		"map_tostring_nested": {
			input:    `tostring({"a" = {1, 2}, "b" = {3}})`,
			expected: `{"a" = {1, 2}, "b" = {3}}`,
		},
		"map_equal_unordered": {
			input:    `{"a" = 1, "b" = 2} == {"b" = 2, "a" = 1}`,
			expected: true,
		},
		"map_not_equal_values": {
			input:    `{"a" = 1} != {"a" = 2}`,
			expected: true,
		},
		"map_not_equal_sizes": {
			input:    `{"a" = 1} == {"a" = 1, "b" = 2}`,
			expected: false,
		},
		"map_each_insertion_order": {
			input: `
				m = {"z" = 1, "a" = 2, "m" = 3}
				keys mutable = ""
				total mutable = 0
				each k, v in m [
					keys = keys .. k
					total = total + v
				]
				(keys, total)
				`,
			expected: []any{"zam", float64(6)},
		},
		"map_each_piped_discard_key": {
			input: `
				total mutable = 0
				{"a" = 1, "b" = 2}:each _, v [
					total = total + v
				]
				total
				`,
			expected: float64(3),
		},
		"map_each_after_update": {
			input: `
				m mutable = {"a" = 1, "b" = 2}
				m.("a") = 3
				keys mutable = ""
				each k, _ in m [
					keys = keys .. k
				]
				keys
				`,
			expected: "ab",
		},
		"map_bare_declaration_empty": {
			input: `
				m mutable map<string, number>
				before = length(m)
				m.("x") = 1
				(before, tostring(m))
				`,
			expected: []any{float64(0), `{"x" = 1}`},
		},
		"map_function_input_and_output": {
			input: `
				withOne function<m map<string, number> -> map<string, number>> = [
					copy mutable = m
					copy.("one") = 1
					copy
				]
				tostring(withOne({"zero" = 0}))
				`,
			expected: `{"zero" = 0, "one" = 1}`,
		},
		"map_match_type": {
			input: `
				pick function<n number -> map<string, number> or number> = [{"a" = n}]
				match pick(5) [
					m map<string, number> length(m)
					n number n
				]
				`,
			expected: float64(1),
		},
		"map_union_value": {
			input: `
				m map<string, number or string> = {"a" = 1, "b" = "x"}
				match m.("b") [
					s string s
					n number tostring(n)
					missing none "missing"
				]
				`,
			expected: "x",
		},
		"map_value_contains_none": {
			input: `
				m map<string, number or none> = {"a" = none}
				(tostring(m.("a")), tostring(m.("z")))
				`,
			expected: []any{"none", "none"},
		},
		"map_record_values": {
			input: `
				point record = [x number y number]
				points map<string, point> = {"origin" = {x = 0, y = 0}}
				tostring(points)
				`,
			expected: `{"origin" = point{x=0, y=0}}`,
		},
		"map_function_values": {
			input: `
				double function<n number -> number> = [n * 2]
				fs map<string, function<n number -> number>> = {"double" = double}
				match fs.("double") [
					f function<n number -> number> f(4)
					missing none 0
				]
				`,
			expected: float64(8),
		},
		"map_union_keys": {
			input: `
				k = "b"
				m map<number or string, bool> = {1 = true, "1" = false, (k) = true}
				tostring(m)
				`,
			expected: `{1 = true, "1" = false, "b" = true}`,
		},
		"map_parenthesised_duplicate_last_wins": {
			input: `
				k = "a"
				tostring({(k) = 1, "a" = 2})
				`,
			expected: `{"a" = 2}`,
		},
		"map_tuple_key": {
			input: `
				m = {(1, "a") = true}
				match m.((1, "a")) [
					b bool b
					missing none false
				]
				`,
			expected: true,
		},
		"map_multiline_literal": {
			input: `
				m = {
					"a" = 1,
					"b" = 2
				}
				length(m)
				`,
			expected: float64(2),
		},
		"recursive_record_linked_list": {
			input: `
				node record = [
					value number
					next node or none
				]
				second node = {value=2}
				n node = {value=1, next=second}
				tostring(n)
				`,
			expected: "node{value=1, next=node{value=2, next=none}}",
		},
		"recursive_record_sum": {
			input: `
				node record = [
					value number
					next node or none
				]
				sum function<n node -> number> = [
					match n.next [
						rest node n.value + sum(rest)
						end none n.value
					]
				]
				third node = {value=3}
				second node = {value=2, next=third}
				l node = {value=1, next=second}
				sum(l)
				`,
			expected: float64(6),
		},
		"recursive_record_tree_list_children": {
			input: `
				tree record = [
					value number
					children list<tree>
				]
				leaf tree = {value=2}
				t tree = {value=1, children={leaf, leaf}}
				length(t.children)
				`,
			expected: float64(2),
		},
		"recursive_record_mutual": {
			input: `
				expr record = [value number or add]
				add record = [
					left expr
					right expr
				]
				eval function<e expr -> number> = [
					match e.value [
						n number n
						a add eval(a.left) + eval(a.right)
					]
				]
				one expr = {value=1}
				two expr = {value=2}
				three expr = {value=3}
				inner add = {left=two, right=three}
				innerExpr expr = {value=inner}
				outer add = {left=one, right=innerExpr}
				e expr = {value=outer}
				eval(e)
				`,
			expected: float64(6),
		},
		"recursive_record_forward_enum": {
			input: `
				shape record = [
					kind kinds
					next shape or none
				]
				kinds enum = [circle square]
				s shape = {kind=kinds.square}
				tostring(s)
				`,
			expected: "shape{kind=kinds.square, next=none}",
		},
		"recursive_record_missing_field_none": {
			input: `
				node record = [
					value number
					next node or none
				]
				n node = {value=1}
				tostring(n)
				`,
			expected: "node{value=1, next=none}",
		},
		"recursive_record_missing_field_empty_list": {
			input: `
				tree record = [
					value number
					children list<tree>
				]
				t tree = {value=1}
				length(t.children)
				`,
			expected: float64(0),
		},
		"recursive_record_explicit_default": {
			input: `
				node record = [
					value number
					next node or none = none
				]
				n node = {value=1}
				tostring(n)
				`,
			expected: "node{value=1, next=none}",
		},
		"recursive_record_equal": {
			input: `
				node record = [
					value number
					next node or none
				]
				second node = {value=2}
				a node = {value=1, next=second}
				b node = {value=1, next=second}
				a == b
				`,
			expected: true,
		},
		"recursive_record_not_equal": {
			input: `
				node record = [
					value number
					next node or none
				]
				second node = {value=2}
				third node = {value=3}
				a node = {value=1, next=second}
				b node = {value=1, next=third}
				a == b
				`,
			expected: false,
		},
		"recursive_record_map_key": {
			input: `
				node record = [
					value number
					next node or none
				]
				second node = {value=2}
				k node = {value=1, next=second}
				m = {(k) = "found"}
				tostring(m.(k))
				`,
			expected: "found",
		},
		"recursive_record_in_function_block": {
			input: `
				f function<-> number> = [
					node record = [
						value number
						next node or none
					]
					second node = {value=5}
					n node = {value=4, next=second}
					match n.next [
						rest node rest.value
						end none 0
					]
				]
				f()
				`,
			expected: float64(5),
		},
		"recursive_record_embed_earlier": {
			input: `
				base record = [value number]
				node record = [
					embed base
					next node or none
				]
				second node = {value=2}
				n node = {value=1, next=second}
				tostring(n)
				`,
			expected: "node{value=1, next=node{value=2, next=none}}",
		},
		"routine_mutable_arg_reassigned_after_move": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h mutable = spawn double(2)
					consume(h, (h = spawn double(3); wait(h); 42))
				]
				f()
				`,
			expected: float64(46),
		},
		"routine_mutable_reassign_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h mutable = spawn double(2)
					x = wait(h)
					h = spawn double(3)
					wait(h) + x
				]
				f()
				`,
			expected: float64(10),
		},
		"routine_mutable_move_then_reassign": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h mutable = spawn double(2)
					h2 = h
					h = spawn double(3)
					wait(h) + wait(h2)
				]
				f()
				`,
			expected: float64(10),
		},
		"routine_mutable_reuse_in_call_arg_loop": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h mutable = spawn double(2)
					consume(h, (each i in 1 to 3 [h = spawn double(3); wait(h); break]; 5))
				]
				f()
				`,
			expected: float64(9),
		},
		"while_condition_success_propagate_body_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					while 1! [h = spawn double(2)]
					0
				]
				f()
				`,
			expected: float64(1),
		},
		"while_condition_success_propagate_body_exits": {
			input: `
				f function<-> number> = [
					while 1! ["oops"!]
					0
				]
				f()
				`,
			expected: float64(1),
		},
		"each_range_start_success_propagate_body_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					each i in 1! to 3 [h = spawn double(2)]
					0
				]
				f()
				`,
			expected: float64(1),
		},
		"each_range_start_success_propagate_end_dead": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					each i in 1! to (panic("x")) [h = spawn double(2)]
					0
				]
				f()
				`,
			expected: float64(1),
		},
		"each_list_success_propagate_body_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					each _, x in (1!; {1}) [h = spawn double(2)]
					0
				]
				f()
				`,
			expected: float64(1),
		},
		"break_success_propagate_with_in_flight_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h mutable = spawn double(2)
					consume(h, (each i in 1 to 3 [break?]; 5))
				]
				f()
				`,
			expected: float64(9),
		},
		"generic_two_never_args": {
			input: `
				same function<a *T, b *T -> *T> = [a]
				f function<-> number> = [same(1!, 2!)]
				f()
				`,
			expected: float64(1),
		},
		"generic_never_arg_unbound_output": {
			input: `
				ignore function<x *T -> number> = [1]
				f function<-> number> = [ignore(1!)]
				f()
				`,
			expected: float64(1),
		},
		"generic_never_arg_concrete_output_from_enum": {
			input: `
				colors enum = [red green]
				choose function<x *T -> colors> = [colors.red]
				f function<-> number> = [match choose(1!) [
					colors.red 2
					colors.green 3
				]]
				f()
				`,
			expected: float64(1),
		},
		"generic_never_arg_unbound_output_fallback": {
			input: `
				identity function<v *T -> *T> = [v]
				f function<-> number> = [
					match identity(1!) [
						n number 2
						_ 3
					]
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_dead_assign_target": {
			input: `
				f function<-> number> = [
					xs mutable list<list<number>> = {{1}}
					xs.("x"!).(0) = 1!
					0
				]
				f()
				`,
			expected: float64(1),
		},
		"match_never_linear_subject": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [match (1!; spawn double(2)) [
					_ 3
				]]
				f()
				`,
			expected: float64(1),
		},
		"while_never_body_error_success_propagate": {
			input: `
				double function<n number -> number> = [n * 2]
				errBad error = "bad"
				f function<-> number> = [
					while 1! [
						h = spawn double(1)
						e = errBad!
						wait(h)
					]
					0
				]
				f()
				`,
			expected: float64(1),
		},
		"success_propagate_dead_generic_nested_list_type_var": {
			input: `
				f function<x list<*T> -> number> = [1!; x!]
				f({1})
				`,
			expected: float64(1),
		},
		"error_propagate_dead_union_top_level_type_var": {
			input: `
				f function<x *T or number -> number> = [1!; x?]
				1
				`,
			expected: float64(1),
		},
		"context_parenthesized_record_success_propagate": {
			input: `
				point record = [x number = 1]
				f function<-> point or error> = [({x = 1})!]
				match f() [
					p point p.x
					e error 0
				]
				`,
			expected: float64(1),
		},
		"context_parenthesized_record_assignment": {
			input: `
				point record = [x number = 1]
				take function<r point -> number> = [r.x]
				f function<-> number> = [
					p point = ({x = 7})
					q point = (y = 2; {x = y + 1})
					p.x + q.x + take(({x = 4}))
				]
				f()
				`,
			expected: float64(14),
		},
		"function_equal_same": {
			input: `
				f function<x number -> number> = [x]
				f == f
				`,
			expected: true,
		},
		"function_not_equal": {
			input: `
				f function<-> number> = [1]
				g function<-> number> = [2]
				f == g
				`,
			expected: false,
		},
		"function_not_equal_new_closure": {
			input: `
				make function<-> function<-> number>> = [
					f function<-> number> = [1]
					f
				]
				make() == make()
				`,
			expected: false,
		},
		"function_equal_list": {
			input: `
				f function<x number -> number> = [x]
				{f, f} == {f, f}
				`,
			expected: true,
		},
		"function_not_equal_list": {
			input: `
				f function<x number -> number> = [x]
				g function<x number -> number> = [x + 1]
				{f} != {g}
				`,
			expected: true,
		},
		"function_equal_map_value": {
			input: `
				f function<-> number> = [1]
				{"a" = f} == {"a" = f}
				`,
			expected: true,
		},
		"generic_equal": {
			input: `
				same function<a *T, b *T -> bool> = [a == b]
				same(1, 1)
				`,
			expected: true,
		},
		"generic_not_equal": {
			input: `
				same function<a *T, b *T -> bool> = [a == b]
				same(1, 2)
				`,
			expected: false,
		},
		"generic_equal_list": {
			input: `
				same function<a list<*T>, b list<*T> -> bool> = [a == b]
				same({1, 2}, {1, 2})
				`,
			expected: true,
		},
		"generic_equal_functions": {
			input: `
				same function<a *T, b *T -> bool> = [a == b]
				f function<-> number> = [1]
				same(f, f)
				`,
			expected: true,
		},
		"generic_not_equal_functions": {
			input: `
				same function<a *T, b *T -> bool> = [a == b]
				f function<-> number> = [1]
				g function<-> number> = [2]
				same(f, g)
				`,
			expected: false,
		},
		"generic_equal_list_of_functions": {
			input: `
				same function<a *T, b *T -> bool> = [a == b]
				f function<-> number> = [1]
				same({f}, {f})
				`,
			expected: true,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			actual, err := Run(tc.input, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_Compile_GenericInstances(t *testing.T) {
	testCases := map[string]struct {
		input          string
		expectedBlocks int
	}{
		"generic_never_called": {
			input: `
				identity function<v *T -> *T> = [v]
				1
				`,
			expectedBlocks: 1,
		},
		"generic_one_instance_per_type": {
			input: `
				identity function<v *T -> *T> = [v]
				a = identity(1) + identity(2)
				identity("a")
				`,
			expectedBlocks: 3,
		},
		"generic_never_call_no_instance": {
			input: `
				same function<a *T, b *T -> *T> = [a]
				f function<-> number> = [same(1!, 2!)]
				f()
				`,
			expectedBlocks: 2,
		},
		"generic_never_arg_no_instance": {
			input: `
				same function<a *T, b *T -> *T> = [a]
				f function<-> number> = [same(1!, "x")]
				f()
				`,
			expectedBlocks: 2,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			block, err := frontend.Parse(frontend.NewLexer(tc.input))
			require.NoError(t, err)
			program, err := frontend.Compile(block, nil)
			require.NoError(t, err)
			assert.Len(t, program.Blocks, tc.expectedBlocks)
		})
	}
}

func Test_Run_Error(t *testing.T) {

	testCases := map[string]struct {
		input    string
		expected error
	}{
		"compound_not_mutable": {
			input: `
				a = 1
				a += 1
				a
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"compound_undefined": {
			input: `
				a += 1
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"compound_invalid_target": {
			input: `
				1 += 2
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"increment_not_mutable": {
			input: `
				a = 1
				a++
				a
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"increment_undefined": {
			input: `
				a++
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"increment_invalid_target": {
			input: `
				1++
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"slice_tuple": {
			input: `
				t = (1, 2)
				t.(0 to 1)
				`,
			expected: shared.ErrNotSliceable,
		},
		"slice_map": {
			input: `
				m = {"a" = 1}
				m.(0 to 0)
				`,
			expected: shared.ErrNotSliceable,
		},
		"slice_error": {
			input: `
				e error = "failed"
				e.(0 to 0)
				`,
			expected: shared.ErrNotSliceable,
		},
		"slice_number": {
			input: `
				n = 5
				n.(0 to 0)
				`,
			expected: shared.ErrNotSliceable,
		},
		"slice_from_not_number": {
			input: `
				{1, 2}.("a" to 1)
				`,
			expected: shared.ErrSliceBoundNotNumber,
		},
		"slice_to_not_number": {
			input: `
				{1, 2}.(0 to "b")
				`,
			expected: shared.ErrSliceBoundNotNumber,
		},
		"slice_assign": {
			input: `
				xs mutable = {1, 2}
				xs.(0 to 0) = {3}
				xs
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"generic_unknown_type_var": {
			input: `
				x list<*T>
				1
				`,
			expected: shared.ErrUnknownTypeVar,
		},
		"generic_less_than": {
			input: `
				less function<a *T, b *T -> bool> = [a < b]
				1
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"generic_length": {
			input: `
				size function<a *T -> number> = [length(a)]
				1
				`,
			expected: shared.ErrTypeVarOperation,
		},
		"generic_map_key_invalid_kind": {
			input: `
				keyed function<k *T -> map<*T, number>> = [
					m mutable map<*T, number>
					m.(k) = 1
					m
				]
				double function<n number -> number> = [n * 2]
				keyed(double)
				1
				`,
			expected: shared.ErrMapKeyKind,
		},
		"generic_as_value": {
			input: `
				identity function<v *T -> *T> = [v]
				f = identity
				1
				`,
			expected: shared.ErrGenericFunctionValue,
		},
		"generic_mutable": {
			input: `
				identity mutable function<v *T -> *T> = [v]
				1
				`,
			expected: shared.ErrGenericFunctionMutable,
		},
		"generic_extern": {
			input: `
				identity function<v *T -> *T> = extern "identity"
				1
				`,
			expected: shared.ErrGenericExtern,
		},
		"generic_arg_type_clash": {
			input: `
				pair function<a *T, b *T -> list<*T>> = [{a, b}]
				pair(1, "a")
				`,
			expected: shared.ErrTypeMismatch,
		},
		"generic_cannot_infer": {
			input: `
				empty function<-> list<*T>> = [
					xs list<*T>
					xs
				]
				x = empty()
				1
				`,
			expected: shared.ErrCannotInferTypeVar,
		},
		"generic_polymorphic_recursion": {
			input: `
				nest function<v *T, n number -> number> = [
					match n [
						0 0
						_ nest({v}, n - 1)
					]
				]
				nest(1, 3)
				`,
			expected: shared.ErrPolymorphicRecursion,
		},
		"interpolation_error_declaration": {
			input: `
				x = 1
				e error = "bad %(x)"
				e
				`,
			expected: shared.ErrTypeMismatch,
		},
		"interpolation_match_pattern": {
			input: `
				match "a1" [
				"a%(1)" 1
				_ 2
				]
				`,
			expected: shared.ErrMatchInvalidPattern,
		},
		"interpolation_map_key": {
			input:    `{"k%(1)" = 2}`,
			expected: shared.ErrMapKeyNotLiteral,
		},
		"interpolation_use_path": {
			input: `
				sys = use "%(1)"
				1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"interpolation_extern_name": {
			input: `
				f function<-> number> = extern "%(1)"
				1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"interpolation_empty": {
			input:    `"%()"`,
			expected: shared.ErrUnexpectedToken,
		},
		"interpolation_two_expressions": {
			input:    `"%(1, 2)"`,
			expected: shared.ErrUnexpectedToken,
		},
		"interpolation_unclosed_paren": {
			input:    `"a %(1`,
			expected: shared.ErrUnexpectedToken,
		},
		"interpolation_unclosed_string": {
			input:    `"a %(1)`,
			expected: shared.ErrUnexpectedEOF,
		},
		"interpolation_pipe_target": {
			input:    `1:"%(2)"`,
			expected: shared.ErrPipeTargetNotCall,
		},
		"interpolation_undefined_variable": {
			input:    `"%(missing)"`,
			expected: shared.ErrVariableNotDefined,
		},
		"string_invalid_escape": {
			input:    `"\q"`,
			expected: shared.ErrInvalidEscape,
		},
		"string_escape_at_eof": {
			input:    `"abc\`,
			expected: shared.ErrUnexpectedEOF,
		},
		"enum_no_cases": {
			input: `
				colors enum = [ ]
				1
				`,
			expected: shared.ErrEnumNoCases,
		},
		"enum_duplicate_case": {
			input: `
				colors enum = [ red red ]
				1
				`,
			expected: shared.ErrEnumDuplicateCase,
		},
		"enum_mutable": {
			input: `
				colors mutable enum = [ red ]
				1
				`,
			expected: shared.ErrEnumMutable,
		},
		"enum_unknown_case": {
			input: `
				colors enum = [ red ]
				colors.purple
				`,
			expected: shared.ErrEnumNoCase,
		},
		"enum_already_defined": {
			input: `
				colors enum = [ red ]
				colors enum = [ blue ]
				1
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"enum_record_same_label": {
			input: `
				colors record = [x number]
				colors enum = [ red ]
				1
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"enum_builtin_type_label": {
			input: `
				number enum = [ red ]
				1
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"enum_builtin_function_label": {
			input: `
				tostring enum = [ red ]
				1
				`,
			expected: shared.ErrBuiltinReserved,
		},
		"enum_block_ends_with_definition": {
			input: `
				colors enum = [ red ]
				`,
			expected: shared.ErrBlockEndsWithType,
		},
		"enum_public_outside_module": {
			input: `
				colors public enum = [ red ]
				1
				`,
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"enum_then_variable_same_label": {
			input: `
				colors enum = [ red ]
				colors = 1
				`,
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"variable_then_enum_same_label": {
			input: `
				colors = 1
				colors enum = [ red ]
				1
				`,
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"param_named_like_type": {
			input: `
				colors enum = [ red ]
				f function<colors number -> number> = [colors]
				f(1)
				`,
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"enum_compare_different_enums": {
			input: `
				colors enum = [ red ]
				shades enum = [ red ]
				match colors.red [
					shades.red 1
					_ 2
				]
				`,
			expected: shared.ErrMatchPatternKind,
		},
		"enum_assign_number": {
			input: `
				colors enum = [ red ]
				c colors = 1
				`,
			expected: shared.ErrTypeMismatch,
		},
		"enum_less_than": {
			input: `
				colors enum = [ red green ]
				colors.red < colors.green
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"enum_add": {
			input: `
				colors enum = [ red green ]
				colors.red + colors.green
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"enum_length": {
			input: `
				colors enum = [ red ]
				length(colors.red)
				`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"match_field_access_pattern": {
			input: `
				point record = [x number]
				p point = {x=1}
				match 1 [
					p.x 1
					_ 2
				]
				`,
			expected: shared.ErrMatchInvalidPattern,
		},
		"enum_match_not_exhaustive": {
			input: `
				colors enum = [ red green ]
				match colors.red [
					colors.red "stop"
				]
				`,
			expected: shared.ErrMatchNotExhaustive,
		},
		"enum_match_duplicate_case": {
			input: `
				colors enum = [ red green ]
				match colors.red [
					colors.red "stop"
					colors.red "again"
					colors.green "go"
				]
				`,
			expected: shared.ErrMatchRedundantArm,
		},
		"enum_match_redundant_default": {
			input: `
				colors enum = [ red green ]
				match colors.red [
					colors.red "stop"
					colors.green "go"
					_ "other"
				]
				`,
			expected: shared.ErrMatchRedundantArm,
		},
		"record_type_and_variable_same_label": {
			input: `
				point record = [x number]
				point = 1
				`,
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"variable_and_record_type_same_label": {
			input: `
				point = 1
				point record = [x number]
				`,
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"empty": {
			input:    ``,
			expected: shared.ErrEmptyBlock,
		},
		"string_index_set_not_string": {
			input: `
				s mutable = "cat"
				s.(0) = 1
				`,
			expected: shared.ErrRegisterNotString,
		},
		"string_index_set_not_mutable": {
			input: `
				s = "cat"
				s.(0) = "b"
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"break_top_level": {
			input:    `break`,
			expected: shared.ErrBreakOutsideEach,
		},
		"break_in_function_without_each": {
			input: `
				f function<-> number> = [
					break
					1
				]
				f()
				`,
			expected: shared.ErrBreakOutsideEach,
		},
		"break_in_function_literal_inside_each": {
			input: `
				each i in 1 to 3 [
					f function<-> number> = [
						break
						1
					]
					f()
				]
				`,
			expected: shared.ErrBreakOutsideEach,
		},
		"break_is_reserved": {
			input:    `break = 1`,
			expected: shared.ErrInvalidAssignment,
		},
		"each_string_one_binding": {
			input:    `each c in "abc" [c]`,
			expected: shared.ErrUnexpectedToken,
		},
		"each_not_list": {
			input:    `each _, value in 1 [value]`,
			expected: shared.ErrEachNotIterable,
		},
		"while_condition_not_bool": {
			input: `
				while 1 [1]
				`,
			expected: shared.ErrWhileConditionNotBool,
		},
		"while_condition_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				while spawn double(1) [1]
				`,
			expected: shared.ErrRoutineOperation,
		},
		"while_empty_body": {
			input: `
				while true []
				`,
			expected: shared.ErrEmptyBlock,
		},
		"while_condition_never_body_empty": {
			input: `
				while panic("x") []
				`,
			expected: shared.ErrEmptyBlock,
		},
		"while_break_in_condition_top_level": {
			input: `
				while break [1]
				`,
			expected: shared.ErrBreakOutsideEach,
		},
		"while_condition_waits_outer": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				while wait(h) == 2 [1]
				0
				`,
			expected: shared.ErrRoutineMovedInLoop,
		},
		"while_condition_leaks_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				while (h = spawn double(1)) == none [1]
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"while_body_breaks_with_pending_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				while true [
					h = spawn double(1)
					break
				]
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"while_condition_none": {
			input: `
				while none [1]
				`,
			expected: shared.ErrWhileConditionNotBool,
		},
		"while_condition_string": {
			input: `
				while "true" [1]
				`,
			expected: shared.ErrWhileConditionNotBool,
		},
		"while_condition_list": {
			input: `
				while {1} [1]
				`,
			expected: shared.ErrWhileConditionNotBool,
		},
		"while_condition_function_result": {
			input: `
				f function<-> number> = [1]
				while f() [1]
				`,
			expected: shared.ErrWhileConditionNotBool,
		},
		"while_condition_uses_body_label": {
			input: `
				while x < 2 [
					x = 1
				]
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"while_body_label_scope": {
			input: `
				i mutable = 0
				while i < 2 [
					i = i + 1
					j = i
				]
				j
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"while_condition_never_body_label_scope": {
			input: `
				while panic("x") [
					j = 1
				]
				j
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"while_condition_block_label_scope": {
			input: `
				i mutable = 0
				while (n = i < 2) [
					i = i + 1
				]
				n
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"while_body_moves_outer_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				i mutable = 0
				while i < 2 [
					i = i + 1
					wait(h)
				]
				0
				`,
			expected: shared.ErrRoutineMovedInLoop,
		},
		"while_body_spawn_not_waited": {
			input: `
				double function<n number -> number> = [n * 2]
				i mutable = 0
				while i < 2 [
					i = i + 1
					spawn double(i)
				]
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"while_body_overwrites_outer_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				h mutable = spawn double(1)
				i mutable = 0
				while i < 2 [
					i = i + 1
					h = spawn double(i)
				]
				wait(h)
				`,
			expected: shared.ErrRoutineOverwritten,
		},
		"list_concat_kind_mismatch": {
			input:    `{1}..{"a"}`,
			expected: shared.ErrConcatKindMismatch,
		},
		"list_concat_single_value": {
			input:    `{1}..2`,
			expected: shared.ErrConcatKindMismatch,
		},
		"list_concat_value_list": {
			input: `
				n = 1
				n..{2}
				`,
			expected: shared.ErrConcatKindMismatch,
		},
		"list_concat_string_list": {
			input:    `"a"..{"b"}`,
			expected: shared.ErrConcatKindMismatch,
		},
		"list_concat_nested_depth": {
			input:    `{{1}}..{1}`,
			expected: shared.ErrConcatKindMismatch,
		},
		"each_range_not_number": {
			input:    `each i in "a" to 5 [i]`,
			expected: shared.ErrEachRangeNotNumber,
		},
		"each_list_one_binding": {
			input:    `each i in {1} [i]`,
			expected: shared.ErrUnexpectedToken,
		},
		"each_empty_body": {
			input:    `each i in 1 to 2 []`,
			expected: shared.ErrEmptyBlock,
		},
		"each_binding_scope": {
			input: `
				each i in 1 to 2 [i]
				i
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"each_binding_immutable": {
			input:    `each i in 1 to 2 [i = 5]`,
			expected: shared.ErrVariableNotMutable,
		},
		"match_no_arms": {
			input:    `match 1 []`,
			expected: shared.ErrMatchNoArms,
		},
		"match_default_not_last": {
			input: `
				match 1 [
					_ 1
					1 2
				]
				`,
			expected: shared.ErrMatchDefaultNotLast,
		},
		"match_not_exhaustive": {
			input: `
				match 1 [
					1 2
				]
				`,
			expected: shared.ErrMatchNotExhaustive,
		},
		"match_guard_not_exhaustive": {
			input: `
				b = true
				match [
					b 1
				]
				`,
			expected: shared.ErrMatchNotExhaustive,
		},
		"match_guard_not_bool": {
			input: `
				match [
					1 2
					_ 3
				]
				`,
			expected: shared.ErrMatchGuardNotBool,
		},
		"match_pattern_kind": {
			input: `
				match 1 [
					"a" 2
					_ 3
				]
				`,
			expected: shared.ErrMatchPatternKind,
		},
		"match_arm_scope": {
			input: `
				match 1 [
					1 (y = 2)
					_ (y = 3)
				]
				y
				`,
			expected: shared.ErrVariableNotDefined,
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
			expected: shared.ErrTypeMismatch,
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
			expected: shared.ErrTypeMismatch,
		},
		"tuple_reassign_different_length": {
			input: `
				person mutable = ("Picard", 55)
				person = ("Picard", 55, true)
				`,
			expected: shared.ErrTypeMismatch,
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
			expected: shared.ErrTypeMismatch,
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
		"typed_mutable_after_type": {
			input:    `n number mutable = 1`,
			expected: shared.ErrUnexpectedToken,
		},
		"typed_newline_before_equal": {
			input: `
				n number
				= 1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"typed_newline_inside_type": {
			input: `
				l list<
				number> = {1}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"typed_unclosed_type": {
			input:    `l list<number = {1}`,
			expected: shared.ErrUnexpectedToken,
		},
		"typed_empty_type_params": {
			input:    `t tuple<> = (1,)`,
			expected: shared.ErrUnexpectedToken,
		},
		"typed_trailing_comma_type_params": {
			input:    `t tuple<number,> = (1,)`,
			expected: shared.ErrUnexpectedToken,
		},
		"typed_mismatch_number_string": {
			input:    `n number = "hello"`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_mismatch_string_number": {
			input:    `s string = 1`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_mismatch_bool": {
			input:    `b bool = 1`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_mismatch_mutable": {
			input:    `name mutable string = 5`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_mismatch_list_sub_kind": {
			input:    `l list<string> = {1, 2}`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_mismatch_list_not_list": {
			input:    `l list<number> = 1`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_mismatch_tuple_order": {
			input:    `t tuple<number, string> = ("Picard", 55)`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_mismatch_tuple_length": {
			input:    `t tuple<string> = ("Picard", 55)`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_mismatch_tuple_is_list": {
			input:    `t tuple<number> = {1}`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_mismatch_reassign": {
			input: `
				x mutable number = 1
				x number = "a"
				`,
			expected: shared.ErrTypeMismatch,
		},
		"typed_unknown_type": {
			input:    `x foo = 1`,
			expected: shared.ErrUnknownType,
		},
		"typed_unknown_nested_type": {
			input:    `l list<foo> = {1}`,
			expected: shared.ErrUnknownType,
		},
		"typed_list_no_params": {
			input:    `l list = {1}`,
			expected: shared.ErrInvalidTypeParams,
		},
		"typed_list_two_params": {
			input:    `l list<number, string> = {1}`,
			expected: shared.ErrInvalidTypeParams,
		},
		"typed_tuple_no_params": {
			input:    `t tuple = (1,)`,
			expected: shared.ErrInvalidTypeParams,
		},
		"typed_number_with_params": {
			input:    `n number<string> = 1`,
			expected: shared.ErrInvalidTypeParams,
		},
		"typed_index_set": {
			input: `
				l mutable = {1}
				l.(0) number = 2
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"typed_literal_target": {
			input:    `1 number = 1`,
			expected: shared.ErrInvalidAssignment,
		},
		"union_duplicate_kind": {
			input: `
				x string or string = "a"
				`,
			expected: shared.ErrUnionDuplicateKind,
		},
		"union_duplicate_nested_kind": {
			input: `
				x list<number or bool> or list<bool or number> = 1
				`,
			expected: shared.ErrUnionDuplicateKind,
		},
		"union_unknown_member": {
			input: `
				x string or foo = 1
				`,
			expected: shared.ErrUnknownType,
		},
		"union_missing_member": {
			input: `
				x string or = 1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"union_assign_not_member": {
			input: `
				x string or number = true
				`,
			expected: shared.ErrTypeMismatch,
		},
		"union_reassign_not_member": {
			input: `
				x mutable string or number = 1
				x = true
				`,
			expected: shared.ErrTypeMismatch,
		},
		"union_reassign_annotation_mismatch": {
			input: `
				x mutable string or number = 1
				x string = "a"
				`,
			expected: shared.ErrTypeMismatch,
		},
		"union_list_set_not_member": {
			input: `
				a string or number = "a"
				l mutable = {a}
				l.(0) = true
				`,
			expected: shared.ErrRegisterNotListKind,
		},
		"union_tuple_set_not_member": {
			input: `
				b string or bool = "a"
				t mutable = (1, b)
				t.(1) = 2
				`,
			expected: shared.ErrRegisterNotTupleKind,
		},
		"match_union_arm_not_member": {
			input: `
				x string or number = 1
				match x [
					b bool 1
					_ 0
				]
				`,
			expected: shared.ErrMatchPatternKind,
		},
		"match_type_arm_non_union_mismatch": {
			input: `
				match 5 [
					s string 1
					_ 0
				]
				`,
			expected: shared.ErrMatchPatternKind,
		},
		"match_union_literal_arm": {
			input: `
				x string or number = 1
				match x [
					1 "one"
					_ "other"
				]
				`,
			expected: shared.ErrMatchPatternKind,
		},
		"match_union_not_exhaustive": {
			input: `
				x string or number = 1
				match x [
					s string 1
				]
				`,
			expected: shared.ErrMatchNotExhaustive,
		},
		"match_union_duplicate_arms_not_exhaustive": {
			input: `
				x string or number = 1
				match x [
					s string 1
					t string 2
				]
				`,
			expected: shared.ErrMatchNotExhaustive,
		},
		"match_union_binding_scope": {
			input: `
				x string or number = 1
				match x [
					n number 1
					s string 2
				]
				n
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"declare_immutable_assign": {
			input: `
				n number
				n = 5
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"declare_existing_variable": {
			input: `
				n = 1
				n number
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"declare_twice": {
			input: `
				n number
				n number
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"declare_mutable_no_type": {
			input:    `n mutable`,
			expected: shared.ErrUnexpectedToken,
		},
		"declare_non_label": {
			input:    `(1) number`,
			expected: shared.ErrInvalidAssignment,
		},
		"declare_index": {
			input: `
				l mutable = {1}
				l.(0) number
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"declare_unknown_type": {
			input:    `n foo`,
			expected: shared.ErrUnknownType,
		},
		"declare_invalid_type_params": {
			input:    `n number<string>`,
			expected: shared.ErrInvalidTypeParams,
		},
		"record_mutable": {
			input:    `point mutable record = [x number]`,
			expected: shared.ErrRecordMutable,
		},
		"record_field_mutable": {
			input:    `person record = [ name mutable string age number ]`,
			expected: shared.ErrRecordFieldMutable,
		},
		"record_field_mutable_multiline": {
			input: `
				person record = [
					name string
					age mutable number
				]
				`,
			expected: shared.ErrRecordFieldMutable,
		},
		"record_default_missing_value": {
			input:    `point record = [x number =]`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_default_mutable": {
			input:    `point record = [x mutable number = 1]`,
			expected: shared.ErrRecordFieldMutable,
		},
		"record_default_wrong_kind": {
			input: `
				point record = [x number = "a"]
				1
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_default_union_wrong_kind": {
			input: `
				item record = [value string or number = true]
				1
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_default_undefined_variable": {
			input: `
				point record = [x number = n]
				1
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"record_default_self_reference": {
			input: `
				point record = [x number = (p point; p.x)]
				1
				`,
			expected: shared.ErrUnknownType,
		},
		"record_default_literal_unknown_field": {
			input: `
				point record = [x number = 1]
				p point = {z=1}
				`,
			expected: shared.ErrRecordNoField,
		},
		"record_default_literal_wrong_field_kind": {
			input: `
				point record = [x number = 1 y number]
				p point = {y="a"}
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_default_duplicate_field": {
			input:    `point record = [x number = 1 x number = 2]`,
			expected: shared.ErrRecordDuplicateField,
		},
		"record_default_double_equal": {
			input:    `point record = [x number = 1 = 2]`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_default_references_field": {
			input: `
				point record = [x number = 1 y number = x]
				1
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"record_default_block_scope": {
			input: `
				point record = [x number = (n = 1; n)]
				n
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"record_default_literal_non_record_field": {
			input: `
				point record = [x number = {y=1}]
				1
				`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"record_default_nested_unknown_field": {
			input: `
				point record = [x number]
				line record = [start point = {z=1}]
				1
				`,
			expected: shared.ErrRecordNoField,
		},
		"record_default_nested_wrong_field_kind": {
			input: `
				point record = [x number]
				line record = [start point = {x="a"}]
				1
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_no_fields": {
			input:    `point record = []`,
			expected: shared.ErrRecordNoFields,
		},
		"record_no_fields_multiline": {
			input: `
				point record = [

				]
				`,
			expected: shared.ErrRecordNoFields,
		},
		"record_duplicate_field": {
			input:    `point record = [ x number x string ]`,
			expected: shared.ErrRecordDuplicateField,
		},
		"record_non_label_target": {
			input:    `(1) record = [x number]`,
			expected: shared.ErrInvalidAssignment,
		},
		"record_no_equal": {
			input:    `point record`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_no_bracket": {
			input:    `point record = 1`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_field_no_type": {
			input:    `point record = [x]`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_field_not_label": {
			input:    `point record = [1 number]`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_field_semicolon": {
			input:    `point record = [x number; y number]`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_unclosed": {
			input:    `point record = [x number`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_block_ends_with_type": {
			input:    `point record = [x number]`,
			expected: shared.ErrBlockEndsWithType,
		},
		"record_paren_ends_with_type": {
			input:    `x = (point record = [x number])`,
			expected: shared.ErrBlockEndsWithType,
		},
		"record_each_ends_with_type": {
			input:    `each i in 1 to 2 [point record = [x number]]`,
			expected: shared.ErrBlockEndsWithType,
		},
		"record_redefined": {
			input: `
				point record = [x number]
				point record = [y number]
				1
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"record_redefined_inner_scope": {
			input: `
				point record = [x number]
				(
					point record = [y number]
					1
				)
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"record_builtin_label": {
			input: `
				number record = [x number]
				1
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"record_record_label": {
			input: `
				record record = [x number]
				1
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"record_type_scope": {
			input: `
				(
					point record = [x number]
					1
				)
				p point
				`,
			expected: shared.ErrUnknownType,
		},
		"record_used_before_defined": {
			input: `
				p point
				point record = [x number]
				1
				`,
			expected: shared.ErrUnknownType,
		},
		"record_unknown_field_type": {
			input: `
				point record = [x foo]
				1
				`,
			expected: shared.ErrUnknownType,
		},
		"record_self_reference": {
			input: `
				node record = [next node]
				1
				`,
			expected: shared.ErrRecordNoBaseCase,
		},
		"record_field_invalid_type_params": {
			input: `
				point record = [x number<string>]
				1
				`,
			expected: shared.ErrInvalidTypeParams,
		},
		"record_type_params": {
			input: `
				point record = [x number]
				p point<number>
				`,
			expected: shared.ErrInvalidTypeParams,
		},
		"record_assign_wrong_kind": {
			input: `
				point record = [x number]
				p point = 1
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_same_fields_different_label": {
			input: `
				point record = [x number]
				size record = [x number]
				p point
				s size = p
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_immutable_reassign": {
			input: `
				point record = [x number]
				p point
				q point
				p = q
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"record_literal_no_type": {
			input: `
				point record = [x number]
				p = {x=1}
				`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"record_literal_bare": {
			input:    `{x=1}`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"record_literal_non_record_type": {
			input:    `n number = {x=1}`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"record_literal_union_type": {
			input: `
				point record = [x number]
				u point or number = {x=1}
				`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"union_widen_list_literal_wrong_member": {
			input:    `l list<string> = {1, "a"}`,
			expected: shared.ErrTypeMismatch,
		},
		"union_widen_list_literal_not_member": {
			input:    `l list<string or number> = {true}`,
			expected: shared.ErrTypeMismatch,
		},
		"union_widen_tuple_literal_length": {
			input:    `t tuple<string> = ("a", 1)`,
			expected: shared.ErrTypeMismatch,
		},
		"union_widen_untyped_mixed_list": {
			input:    `l = {1, "a"}`,
			expected: shared.ErrListMixedKinds,
		},
		"union_widen_concat_list_literal_not_member": {
			input: `
				l list<number or string> = {1}
				l .. {true}
				`,
			expected: shared.ErrConcatKindMismatch,
		},
		"union_widen_concat_list_literal_not_list": {
			input:    `"a" .. {1}`,
			expected: shared.ErrConcatKindMismatch,
		},
		"record_literal_non_record_field": {
			input: `
				point record = [x number]
				p point = {x={y=1}}
				`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"record_literal_unknown_field": {
			input: `
				point record = [x number]
				p point = {y=1}
				`,
			expected: shared.ErrRecordNoField,
		},
		"record_literal_nested_unknown_field": {
			input: `
				point record = [x number]
				line record = [start point]
				l line = {start={y=1}}
				`,
			expected: shared.ErrRecordNoField,
		},
		"record_literal_duplicate_field": {
			input: `
				point record = [x number]
				p point = {x=1, x=2}
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"record_literal_wrong_field_kind": {
			input: `
				point record = [x number]
				p point = {x="a"}
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_literal_nested_wrong_field_kind": {
			input: `
				point record = [x number]
				line record = [start point]
				l line = {start={x="a"}}
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_literal_wrong_record_variable": {
			input: `
				point record = [x number]
				size record = [x number]
				line record = [start point]
				s size
				l line = {start=s}
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_literal_undefined_variable": {
			input: `
				point record = [x number]
				p point = {x=y}
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"record_literal_reassign_immutable": {
			input: `
				point record = [x number]
				p point
				p = {x=1}
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"record_literal_reassign_wrong_kind": {
			input: `
				n mutable = 1
				n = {x=1}
				`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"record_literal_missing_value": {
			input: `
				point record = [x number]
				p point = {x=}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_literal_mixed_with_list": {
			input: `
				point record = [x number]
				p point = {x=1, 2}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_literal_list_then_field": {
			input: `
				point record = [x number]
				p point = {1, x=2}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_literal_non_label_field": {
			input: `
				point record = [x number]
				p point = {1=2}
				`,
			expected: shared.ErrTypeMismatch,
		},
		"field_access_unknown_field": {
			input: `
				point record = [x number]
				p point
				p.y
				`,
			expected: shared.ErrRecordNoField,
		},
		"field_access_nested_unknown_field": {
			input: `
				point record = [x number]
				line record = [start point]
				l line
				l.start.y
				`,
			expected: shared.ErrRecordNoField,
		},
		"field_access_number": {
			input: `
				n = 1
				n.x
				`,
			expected: shared.ErrNotRecord,
		},
		"field_access_list": {
			input: `
				l = {1}
				l.x
				`,
			expected: shared.ErrNotRecord,
		},
		"field_access_tuple": {
			input: `
				t = (1, 2)
				t.x
				`,
			expected: shared.ErrNotRecord,
		},
		"field_access_field_of_number": {
			input: `
				point record = [x number]
				p point
				p.x.y
				`,
			expected: shared.ErrNotRecord,
		},
		"field_access_union": {
			input: `
				point record = [x number]
				p point
				u point or number = p
				u.x
				`,
			expected: shared.ErrNotRecord,
		},
		"field_access_undefined_variable": {
			input:    `p.x`,
			expected: shared.ErrVariableNotDefined,
		},
		"field_access_no_label": {
			input: `
				point record = [x number]
				p point
				p.
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"field_access_number_label": {
			input: `
				point record = [x number]
				p point
				p.1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"field_access_wrong_kind": {
			input: `
				point record = [x number]
				p point
				s string = p.x
				`,
			expected: shared.ErrTypeMismatch,
		},
		"field_set_immutable": {
			input: `
				person record = [ name string age number ]
				picard person
				picard.name = "Picard"
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"field_set_immutable_literal": {
			input: `
				point record = [x number]
				p point = {x=1}
				p.x = 2
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"field_set_nested_immutable": {
			input: `
				point record = [x number]
				line record = [start point]
				l line
				l.start.x = 2
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"field_set_list_element_immutable": {
			input: `
				point record = [x number]
				a point
				ps = {a}
				ps.(0).x = 2
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"field_set_each_binding": {
			input: `
				point record = [x number]
				a point
				each _, v in {a} [
					v.x = 2
				]
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"field_set_undefined_variable": {
			input:    `p.x = 1`,
			expected: shared.ErrVariableNotDefined,
		},
		"field_set_unknown_field": {
			input: `
				point record = [x number]
				p mutable point
				p.y = 1
				`,
			expected: shared.ErrRecordNoField,
		},
		"field_set_wrong_kind": {
			input: `
				point record = [x number]
				p mutable point
				p.x = "a"
				`,
			expected: shared.ErrTypeMismatch,
		},
		"field_set_wrong_record": {
			input: `
				point record = [x number]
				size record = [x number]
				line record = [start point]
				s size
				l mutable line
				l.start = s
				`,
			expected: shared.ErrTypeMismatch,
		},
		"field_set_literal_unknown_field": {
			input: `
				point record = [x number]
				line record = [start point]
				l mutable line
				l.start = {z=1}
				`,
			expected: shared.ErrRecordNoField,
		},
		"field_set_not_record": {
			input: `
				n mutable = 1
				n.x = 1
				`,
			expected: shared.ErrNotRecord,
		},
		"field_set_union_variable": {
			input: `
				point record = [x number]
				u mutable point or number
				u.x = 1
				`,
			expected: shared.ErrNotRecord,
		},
		"field_set_mutable_keyword": {
			input: `
				point record = [x number]
				p mutable point
				p.x mutable = 1
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"field_set_annotation": {
			input: `
				point record = [x number]
				p mutable point
				p.x number = 1
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"field_set_declaration": {
			input: `
				point record = [x number]
				p mutable point
				p.x number
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"field_set_block_target": {
			input: `
				point record = [x number]
				p mutable point
				(p).x = 1
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"list_set_record_literal_not_record": {
			input: `
				l mutable = {1}
				l.(0) = {x=1}
				`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"with_unknown_field": {
			input: `
				point record = [x number y number]
				p point
				p with {z=1}
				`,
			expected: shared.ErrRecordNoField,
		},
		"with_unknown_nested_field": {
			input: `
				point record = [x number y number]
				line record = [start point end point]
				l line
				l with {end.z = 1}
				`,
			expected: shared.ErrRecordNoField,
		},
		"with_record_literal_value_unknown_field": {
			input: `
				point record = [x number y number]
				line record = [start point end point]
				l line
				l with {start = {z=1}}
				`,
			expected: shared.ErrRecordNoField,
		},
		"with_wrong_type": {
			input: `
				point record = [x number y number]
				p point
				p with {x="a"}
				`,
			expected: shared.ErrTypeMismatch,
		},
		"with_nested_wrong_type": {
			input: `
				point record = [x number y number]
				line record = [start point end point]
				l line
				l with {end.y = "a"}
				`,
			expected: shared.ErrTypeMismatch,
		},
		"with_target_not_record": {
			input: `
				n = 1
				n with {x=1}
				`,
			expected: shared.ErrNotRecord,
		},
		"with_union_target": {
			input: `
				point record = [x number y number]
				size record = [w number]
				p point
				u point or size = p
				u with {x=1}
				`,
			expected: shared.ErrNotRecord,
		},
		"with_path_through_non_record": {
			input: `
				point record = [x number y number]
				line record = [start point end point]
				l line
				l with {end.y.z = 1}
				`,
			expected: shared.ErrNotRecord,
		},
		"with_path_through_union": {
			input: `
				item record = [value string or number]
				holder record = [i item]
				h holder
				h with {i.value.x = 1}
				`,
			expected: shared.ErrNotRecord,
		},
		"with_duplicate_field": {
			input: `
				point record = [x number y number]
				p point
				p with {x=1, x=2}
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"with_duplicate_nested_path": {
			input: `
				point record = [x number y number]
				line record = [start point end point]
				l line
				l with {end.y = 1, end.y = 2}
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"with_overlapping_path": {
			input: `
				point record = [x number y number]
				line record = [start point end point]
				l line
				l with {end = {x=0, y=0}, end.y = 1}
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"with_overlapping_path_reversed": {
			input: `
				point record = [x number y number]
				line record = [start point end point]
				l line
				l with {end.y = 1, end = {x=0, y=0}}
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"with_empty_fields": {
			input: `
				point record = [x number y number]
				p point
				p with {}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"with_missing_equal": {
			input: `
				point record = [x number y number]
				p point
				p with {x}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"with_missing_braces": {
			input: `
				point record = [x number y number]
				p point
				p with x = 1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"with_missing_close_brace": {
			input: `
				point record = [x number y number]
				p point
				p with {x=1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"with_trailing_period": {
			input: `
				point record = [x number y number]
				p point
				p with {x. = 1}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"with_trailing_comma": {
			input: `
				point record = [x number y number]
				p point
				p with {x=1,}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"with_no_target": {
			input: `
				with {x=1}
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"with_as_label": {
			input: `
				with = 1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"with_record_literal_target": {
			input: `
				point record = [x number y number]
				p point = {x=1} with {x=2}
				`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"with_undefined_target": {
			input: `
				q with {x=1}
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"with_undefined_value": {
			input: `
				point record = [x number y number]
				p point
				p with {x = zz}
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"with_result_immutable": {
			input: `
				point record = [x number y number]
				p point
				q = p with {x=1}
				q.x = 2
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"with_as_assignment_target": {
			input: `
				point record = [x number y number]
				p mutable point
				p with {x=1} = p
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"with_annotation_mismatch": {
			input: `
				point record = [x number y number]
				size record = [w number]
				p point
				s size = p with {x=1}
				`,
			expected: shared.ErrTypeMismatch,
		},
		"record_embed_duplicate_own_field": {
			input: `
				a record = [x number]
				b record = [embed a x number]
				1
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"record_embed_duplicate_own_field_before": {
			input: `
				a record = [x number]
				b record = [x number embed a]
				1
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"record_embed_duplicate_across_embeds": {
			input: `
				a record = [x number]
				b record = [x string]
				c record = [embed a embed b]
				1
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"record_embed_same_twice": {
			input: `
				a record = [x number]
				b record = [embed a embed a]
				1
				`,
			expected: shared.ErrRecordDuplicateField,
		},
		"record_embed_unknown_type": {
			input:    `b record = [embed a]; 1`,
			expected: shared.ErrUnknownType,
		},
		"record_embed_self": {
			input:    `a record = [x number embed a]; 1`,
			expected: shared.ErrRecordEmbedNotDefined,
		},
		"record_embed_builtin_type": {
			input:    `b record = [embed number]; 1`,
			expected: shared.ErrNotRecord,
		},
		"record_embed_type_params": {
			input:    `b record = [embed list<number>]; 1`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_embed_old_use_keyword": {
			input:    `a record = [x number]; b record = [use a]; 1`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_embed_keyword_as_label": {
			input:    `embed = 1; embed`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_embed_missing_label": {
			input:    `b record = [embed]; 1`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_embed_default": {
			input: `
				a record = [x number]
				b record = [embed a = 1]
				1
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_embed_no_label": {
			input:    `b record = [use]; 1`,
			expected: shared.ErrUnexpectedToken,
		},
		"use_as_variable": {
			input:    `use = 1; use`,
			expected: shared.ErrUnexpectedToken,
		},
		"use_embedded": {
			input:    `m = use "./m"; 1`,
			expected: shared.ErrUseEmbedded,
		},
		"use_in_block": {
			input:    `f function<-> number> = [m = use "./m"; 1]; f()`,
			expected: shared.ErrUseNotTopOfFile,
		},
		"use_mutable": {
			input:    `m mutable = use "./m"; 1`,
			expected: shared.ErrInvalidAssignment,
		},
		"use_public": {
			input:    `m public = use "./m"; 1`,
			expected: shared.ErrInvalidAssignment,
		},
		"use_typed": {
			input:    `m number = use "./m"; 1`,
			expected: shared.ErrInvalidAssignment,
		},
		"use_index_target": {
			input:    `l mutable = {1}; l.(0) = use "./m"; 1`,
			expected: shared.ErrInvalidAssignment,
		},
		"use_path_not_string": {
			input:    `m = use 1; 1`,
			expected: shared.ErrUnexpectedToken,
		},
		"public_mutable": {
			input:    `x public mutable = 1; x`,
			expected: shared.ErrPublicMutable,
		},
		"public_after_mutable": {
			input:    `x mutable public = 1; x`,
			expected: shared.ErrUnexpectedToken,
		},
		"public_in_entry": {
			input:    `x public = 1; x`,
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"public_declaration_in_entry": {
			input:    `x public number; x`,
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"public_record_field_in_entry": {
			input:    `p record = [x public number]; 1`,
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"public_record_field_in_block": {
			input:    `(p record = [x public number]; 1)`,
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"public_record_in_entry": {
			input:    `p public record = [x number]; 1`,
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"public_function_in_entry": {
			input:    `f public function<-> number> = [1]; f()`,
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"public_extern_in_entry": {
			input:    `f public function<-> number> = extern "f"; 1`,
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"public_in_function": {
			input:    `f function<-> number> = [x public = 1; x]; f()`,
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"public_mutable_record": {
			input:    `p public mutable record = [x number]; 1`,
			expected: shared.ErrPublicMutable,
		},
		"public_destructure": {
			input:    `a public, b = (1, 2); a`,
			expected: shared.ErrInvalidAssignment,
		},
		"public_index_set": {
			input:    `l mutable = {1}; l.(0) public = 2; 1`,
			expected: shared.ErrInvalidAssignment,
		},
		"public_field_set": {
			input:    `p record = [x number]; v mutable p; v.x public = 2; 1`,
			expected: shared.ErrInvalidAssignment,
		},
		"public_as_label": {
			input:    `public = 1; public`,
			expected: shared.ErrUnexpectedToken,
		},
		"qualified_type_not_imported": {
			input:    `x m.point = 1; x`,
			expected: shared.ErrUnknownType,
		},
		"qualified_embed_not_imported": {
			input:    `b record = [embed m.a]; 1`,
			expected: shared.ErrUnknownType,
		},
		"qualified_type_missing_name": {
			input:    `x m. = 1; x`,
			expected: shared.ErrUnexpectedToken,
		},
		"record_embed_no_nested_field": {
			input: `
				vector2 record = [x number y number]
				vector3 record = [embed vector2 z number]
				v vector3 = {x=1, y=2, z=3}
				v.vector2
				`,
			expected: shared.ErrRecordNoField,
		},
		"record_embed_not_subtype": {
			input: `
				vector2 record = [x number y number]
				vector3 record = [embed vector2 z number]
				v vector3 = {x=1, y=2, z=3}
				w vector2 = v
				`,
			expected: shared.ErrTypeMismatch,
		},
		"function_no_output": {
			input:    `f function<a number ->> = [1]`,
			expected: shared.ErrFunctionNoOutput,
		},
		"function_no_arrow": {
			input:    `f function<a number> = [1]`,
			expected: shared.ErrUnexpectedToken,
		},
		"function_duplicate_param": {
			input:    `f function<a number, a string -> number> = [1]`,
			expected: shared.ErrFunctionDuplicateParam,
		},
		"function_no_body": {
			input: `
				f function<-> number>
				0
				`,
			expected: shared.ErrFunctionNoBody,
		},
		"function_literal_no_type": {
			input:    `f = [1]`,
			expected: shared.ErrFunctionLiteralNoType,
		},
		"function_literal_non_function_type": {
			input:    `x number = [1]`,
			expected: shared.ErrFunctionLiteralNoType,
		},
		"function_literal_bare": {
			input:    `[1]`,
			expected: shared.ErrFunctionLiteralNoType,
		},
		"lambda_generic_value": {
			input:    `function<x *T -> *T>[x]`,
			expected: shared.ErrGenericFunctionValue,
		},
		"lambda_result_mismatch": {
			input:    `function<-> number>["a"]`,
			expected: shared.ErrTypeMismatch,
		},
		"lambda_empty_body": {
			input:    `function<-> number>[]`,
			expected: shared.ErrEmptyBlock,
		},
		"lambda_type_mismatch": {
			input: `
				apply function<f function<x number -> number> -> number> = [f(1)]
				apply(function<x number -> string>[tostring(x)])
				`,
			expected: shared.ErrTypeMismatch,
		},
		"function_empty_body": {
			input:    `f function<-> number> = []`,
			expected: shared.ErrEmptyBlock,
		},
		"function_result_mismatch": {
			input:    `f function<-> number> = ["a"]`,
			expected: shared.ErrTypeMismatch,
		},
		"function_unknown_param_type": {
			input:    `f function<a nope -> number> = [1]`,
			expected: shared.ErrUnknownType,
		},
		"function_type_name_reserved": {
			input:    `function record = [a number]`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"function_immutable_reassign": {
			input: `
				f function<-> number> = [1]
				f function<-> number> = [2]
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"function_reassign_wrong_type": {
			input: `
				f mutable function<-> number> = [1]
				f function<-> string> = ["a"]
				`,
			expected: shared.ErrTypeMismatch,
		},
		"function_param_immutable_beside_mutable": {
			input:    `f function<a mutable number, b number -> number> = [b = 2]`,
			expected: shared.ErrVariableNotMutable,
		},
		"function_param_mutable_after_type": {
			input:    `f function<n number mutable -> number> = [n]`,
			expected: shared.ErrUnexpectedToken,
		},
		"function_param_immutable": {
			input:    `f function<n number -> number> = [n = 2]`,
			expected: shared.ErrVariableNotMutable,
		},
		"function_closure_immutable": {
			input: `
				x = 1
				f function<-> number> = [x = 2]
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"function_closure_later_variable": {
			input: `
				f function<-> number> = [y]
				y = 1
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"function_redeclare_outer_variable": {
			input: `
				x = 1
				f function<-> number> = [
					x number
					0
				]
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"call_not_function": {
			input: `
				x = 1
				x()
				`,
			expected: shared.ErrNotFunction,
		},
		"call_args_to_no_params": {
			input: `
				f function<-> number> = [1]
				f(1)
				`,
			expected: shared.ErrCallArgCount,
		},
		"call_no_args": {
			input: `
				add function<a number, b number -> number> = [a + b]
				add()
				`,
			expected: shared.ErrCallArgCount,
		},
		"call_too_many_args": {
			input: `
				add function<a number, b number -> number> = [a + b]
				add(1, 2, 3)
				`,
			expected: shared.ErrCallArgCount,
		},
		"call_too_many_args_one_param": {
			input: `
				f function<a number -> number> = [a]
				f(1, 2)
				`,
			expected: shared.ErrCallArgCount,
		},
		"call_wrong_arg_kind": {
			input: `
				f function<a number -> number> = [a]
				f("x")
				`,
			expected: shared.ErrTypeMismatch,
		},
		"call_wrong_arg_kind_multiple": {
			input: `
				add function<a number, b number -> number> = [a + b]
				add(1, "x")
				`,
			expected: shared.ErrTypeMismatch,
		},
		"call_wrong_spread_kind": {
			input: `
				add function<a number, b number -> number> = [a + b]
				add((1, "x"))
				`,
			expected: shared.ErrTypeMismatch,
		},
		"call_missing_close": {
			input:    `f(1`,
			expected: shared.ErrUnexpectedToken,
		},
		"pipe_target_not_call": {
			input: `
				inc function<n number -> number> = [n + 1]
				1:inc
				`,
			expected: shared.ErrPipeTargetNotCall,
		},
		"pipe_target_field_not_call": {
			input:    `1:a.b`,
			expected: shared.ErrPipeTargetNotCall,
		},
		"pipe_field_on_non_record": {
			input: `
				inc function<n number -> number> = [n + 1]
				1:inc().x
				`,
			expected: shared.ErrNotRecord,
		},
		"pipe_not_function": {
			input: `
				x = 1
				2:x()
				`,
			expected: shared.ErrNotFunction,
		},
		"pipe_into_no_params": {
			input: `
				ten function<-> number> = [10]
				1:ten()
				`,
			expected: shared.ErrCallArgCount,
		},
		"pipe_too_many_args": {
			input: `
				sub function<a number, b number -> number> = [a - b]
				1:sub(2, 3)
				`,
			expected: shared.ErrCallArgCount,
		},
		"pipe_wrong_kind": {
			input: `
				inc function<n number -> number> = [n + 1]
				"a":inc()
				`,
			expected: shared.ErrTypeMismatch,
		},
		"pipe_missing_target": {
			input:    `1:`,
			expected: shared.ErrUnexpectedToken,
		},
		"pipe_trailing_colon_newline": {
			input: `
				inc function<n number -> number> = [n + 1]
				1:
				inc()
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"pipe_match_no_arms": {
			input:    `1:match []`,
			expected: shared.ErrMatchNoArms,
		},
		"pipe_match_named_subject": {
			input: `
				x = 1
				1:match x [
					_ 0
				]
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"pipe_match_invalid_pattern": {
			input: `
				1:match [
					{1} "a"
					_ "b"
				]
				`,
			expected: shared.ErrMatchInvalidPattern,
		},
		"pipe_match_pattern_kind": {
			input: `
				1:match [
					"a" 2
					_ 3
				]
				`,
			expected: shared.ErrMatchPatternKind,
		},
		"pipe_match_not_exhaustive": {
			input: `
				1:match [
					1 2
				]
				`,
			expected: shared.ErrMatchNotExhaustive,
		},
		"pipe_each_not_list": {
			input:    `1:each _, v [v]`,
			expected: shared.ErrEachNotIterable,
		},
		"pipe_each_single_binding": {
			input:    `{1}:each v [v]`,
			expected: shared.ErrUnexpectedToken,
		},
		"pipe_each_with_in": {
			input:    `{1}:each _, v in {2} [v]`,
			expected: shared.ErrUnexpectedToken,
		},
		"equal_different_kinds": {
			input:    `1 == "a"`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"equal_union_and_member": {
			input: `
				x number or string = 5
				x == 5
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"add_string_operand": {
			input:    `"a" + 1`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"subtract_bool_operand": {
			input:    `1 - true`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"multiply_none_operand": {
			input:    `2 * none`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"divide_list_operand": {
			input:    `{1} / 2`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"less_than_equal_string": {
			input:    `"a" <= "b"`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"greater_than_list": {
			input:    `{1} > {2}`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"less_than_number_string": {
			input:    `1 < "a"`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"not_equal_different_kinds": {
			input:    `1 != "a"`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"equal_bool_number": {
			input:    `true == 1`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"not_number": {
			input:    `not 1`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"not_string": {
			input:    `not "a"`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"and_right_not_bool": {
			input:    `true and 1`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"or_left_not_bool": {
			input:    `"a" or true`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"concat_string_number": {
			input:    `"a"..1`,
			expected: shared.ErrConcatKindMismatch,
		},
		"concat_number_string": {
			input: `
				n = 1
				n.."a"
				`,
			expected: shared.ErrConcatKindMismatch,
		},
		"concat_bool_bool": {
			input:    `true..false`,
			expected: shared.ErrConcatKindMismatch,
		},
		"less_than_not_number": {
			input:    `"a" < "b"`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"greater_than_equal_not_number": {
			input:    `true >= false`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"comparison_chain": {
			input:    `1 < 2 < 3`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"comparison_missing_right": {
			input:    `1 <`,
			expected: shared.ErrUnexpectedToken,
		},
		"and_left_not_bool": {
			input:    `1 and true`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"or_right_not_bool": {
			input:    `true or 1`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"not_not_bool": {
			input:    `not 1`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"not_missing_value": {
			input:    `not`,
			expected: shared.ErrUnexpectedToken,
		},
		"destructure_not_tuple": {
			input:    `a, b = 5`,
			expected: shared.ErrDestructureNotTuple,
		},
		"destructure_not_tuple_list": {
			input:    `a, b = {1, 2}`,
			expected: shared.ErrDestructureNotTuple,
		},
		"destructure_too_few_targets": {
			input:    `a, b = (1, 2, 3)`,
			expected: shared.ErrDestructureCount,
		},
		"destructure_too_many_targets": {
			input:    `a, b, c = (1, 2)`,
			expected: shared.ErrDestructureCount,
		},
		"destructure_single_value_tuple": {
			input:    `a, b = (1,)`,
			expected: shared.ErrDestructureCount,
		},
		"destructure_duplicate_label": {
			input:    `a, a = (1, 2)`,
			expected: shared.ErrDestructureDuplicate,
		},
		"destructure_duplicate_label_annotated": {
			input:    `a number, b, a = (1, 2, 3)`,
			expected: shared.ErrDestructureDuplicate,
		},
		"destructure_undefined_value": {
			input:    `a, b = c`,
			expected: shared.ErrVariableNotDefined,
		},
		"destructure_existing_immutable": {
			input: `
					a = 1
					a, b = (1, 2)
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"destructure_new_immutable": {
			input: `
					a, b = (1, 2)
					a = 3
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"destructure_annotation_mismatch": {
			input:    `a, b string = (1, 2)`,
			expected: shared.ErrTypeMismatch,
		},
		"destructure_existing_annotation_mismatch": {
			input: `
					a mutable = 1
					a string, b = ("x", 2)
				`,
			expected: shared.ErrTypeMismatch,
		},
		"destructure_existing_kind_mismatch": {
			input: `
					a mutable = 1
					a, b = ("x", 2)
				`,
			expected: shared.ErrTypeMismatch,
		},
		"destructure_unknown_type": {
			input:    `a, b foo = (1, 2)`,
			expected: shared.ErrUnknownType,
		},
		"destructure_record_literal_element": {
			input: `
					point record = [ x number ]
					p point, n = ({x = 1}, 2)
				`,
			expected: shared.ErrRecordLiteralNoType,
		},
		"destructure_record_annotation": {
			input:    `a, b record = (1, 2)`,
			expected: shared.ErrInvalidAssignment,
		},
		"destructure_non_label_target": {
			input: `
					t mutable = (1, 2)
					t.(0), b = (3, 4)
				`,
			expected: shared.ErrInvalidAssignment,
		},
		"destructure_non_label_second_target": {
			input:    `a, 1 = (1, 2)`,
			expected: shared.ErrUnexpectedToken,
		},
		"destructure_underscore_only": {
			input:    `_ = 1`,
			expected: shared.ErrUnexpectedToken,
		},
		"destructure_underscore_mutable": {
			input:    `_ mutable, b = (1, 2)`,
			expected: shared.ErrUnexpectedToken,
		},
		"destructure_missing_value": {
			input:    `a, b =`,
			expected: shared.ErrUnexpectedToken,
		},
		"destructure_missing_equal": {
			input:    `a, b`,
			expected: shared.ErrUnexpectedToken,
		},
		"destructure_block_scope": {
			input: `
					(0; a, b = (1, 2))
					a
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"match_mixed_arms_annotation_not_union": {
			input: `
				w number = match 1 [
					1 "a"
					_ 2
				]
				`,
			expected: shared.ErrTypeMismatch,
		},
		"union_widen_missing_member": {
			input: `
				x number or string = 1
				y number or bool = x
				`,
			expected: shared.ErrTypeMismatch,
		},
		"tail_match_arm_not_in_result": {
			input: `
				f function<n number -> number or string> = [
					match n [
						0 1
						_ true
					]
				]
				f(0)
				`,
			expected: shared.ErrTypeMismatch,
		},
		"tail_match_not_exhaustive": {
			input: `
				f function<n number -> number> = [
					match n [
						0 1
					]
				]
				f(0)
				`,
			expected: shared.ErrMatchNotExhaustive,
		},
		"tail_call_arg_count": {
			input: `
				g function<a number, b number -> number> = [a + b]
				f function<n number -> number> = [g(n, n, n)]
				f(1)
				`,
			expected: shared.ErrCallArgCount,
		},
		"tail_call_not_function": {
			input: `
				x = 1
				f function<n number -> number> = [x(n)]
				f(1)
				`,
			expected: shared.ErrNotFunction,
		},
		"length_number": {
			input:    `length(5)`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"length_bool": {
			input:    `length(true)`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"length_union": {
			input: `
				x string or number = "a"
				length(x)
				`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"length_function": {
			input: `
				f function<n number -> number> = [n]
				length(f)
				`,
			expected: shared.ErrLenUnsupportedKind,
		},
		"builtin_no_args": {
			input:    `tostring()`,
			expected: shared.ErrCallArgCount,
		},
		"builtin_two_args": {
			input:    `length("a", "b")`,
			expected: shared.ErrCallArgCount,
		},
		"panic_no_args": {
			input:    `panic()`,
			expected: shared.ErrCallArgCount,
		},
		"tonumber_not_string": {
			input: `
				tonumber(5)
				`,
			expected: shared.ErrToNumberNotString,
		},
		"tonumber_no_args": {
			input: `
				tonumber()
				`,
			expected: shared.ErrCallArgCount,
		},
		"tonumber_two_args": {
			input: `
				tonumber("1", "2")
				`,
			expected: shared.ErrCallArgCount,
		},
		"tonumber_as_value": {
			input: `
				f = tonumber
				`,
			expected: shared.ErrBuiltinNotValue,
		},
		"tonumber_reserved_variable": {
			input: `
				tonumber = 3
				`,
			expected: shared.ErrBuiltinReserved,
		},
		"tonumber_reserved_function": {
			input: `
				tonumber function<s string -> number> = [1]
				`,
			expected: shared.ErrBuiltinReserved,
		},
		"tonumber_result_as_number": {
			input: `
				tonumber("1") + 1
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"tonumber_result_declared_number": {
			input: `
				n number = tonumber("1")
				`,
			expected: shared.ErrTypeMismatch,
		},
		"remainder_string_operand": {
			input: `
				"a" % 2
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"modulo_string_operand": {
			input: `
				7 %% "a"
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"integer_division_string_operand": {
			input: `
				"a" // 2
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"integer_division_bool_operand": {
			input: `
				2 // true
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"power_string_operand": {
			input: `
				"a" ^ 2
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"power_bool_operand": {
			input: `
				2 ^ true
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"builtin_reserved_variable": {
			input:    `length = 3`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_declaration": {
			input:    `tostring number`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_function": {
			input:    `panic function<n number -> number> = [n]`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_param": {
			input: `
				f function<length number -> number> = [length]
				f(1)
				`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_params": {
			input: `
				f function<a number, panic number -> number> = [a]
				f(1, 2)
				`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_match_binding": {
			input: `
				x string or number = 5
				match x [
					length number 1
					_ 2
				]
				`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_each_index": {
			input:    `each tostring, v in {1} [v]`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_each_value": {
			input:    `each _, length in {1} [1]`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_each_range": {
			input:    `each length in 0 to 1 [1]`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_destructure": {
			input:    `length, b = (1, 2)`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_reserved_record": {
			input:    `length record = [x number]`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_error_reserved_variable": {
			input:    `errInvalidNumber error = "x"`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_error_reserved_declaration": {
			input:    `errInvalidNumber number`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_error_reserved_param": {
			input:    `f function<errInvalidNumber number -> number> = [1]`,
			expected: shared.ErrBuiltinReserved,
		},
		"builtin_error_reserved_record": {
			input:    `errInvalidNumber record = [x number]`,
			expected: shared.ErrBuiltinReserved,
		},
		"extern_error_not_found": {
			input:    `errMissing error = extern "db.missing"`,
			expected: shared.ErrExternErrorNotFound,
		},
		"extern_error_union_type": {
			input:    `x number or error = extern "num.not_number"`,
			expected: shared.ErrExternInvalidType,
		},
		"extern_error_list_type": {
			input:    `x list<error> = extern "num.not_number"`,
			expected: shared.ErrExternInvalidType,
		},
		"builtin_not_value": {
			input:    `f = length`,
			expected: shared.ErrBuiltinNotValue,
		},
		"builtin_not_value_alone": {
			input:    `tostring`,
			expected: shared.ErrBuiltinNotValue,
		},
		"error_concat_string_error": {
			input: `
				errA error = "a"
				"x"..errA
				`,
			expected: shared.ErrConcatKindMismatch,
		},
		"error_concat_number": {
			input: `
				errA error = "a"
				errA..1
				`,
			expected: shared.ErrConcatKindMismatch,
		},
		"error_concat_list": {
			input: `
				errA error = "a"
				errA..{1}
				`,
			expected: shared.ErrConcatKindMismatch,
		},
		"error_declaration_no_message": {
			input:    `e error`,
			expected: shared.ErrErrorNoMessage,
		},
		"error_declaration_number": {
			input:    `e error = 1`,
			expected: shared.ErrTypeMismatch,
		},
		"error_declaration_string_variable": {
			input: `
				s = "a"
				e error = s
				`,
			expected: shared.ErrTypeMismatch,
		},
		"error_assign_string": {
			input: `
				e mutable error = "a"
				e = "b"
				`,
			expected: shared.ErrTypeMismatch,
		},
		"error_field_access": {
			input: `
				errA error = "a"
				errA.id
				`,
			expected: shared.ErrNotRecord,
		},
		"error_index_store": {
			input: `
				errA error = "a"
				errB error = "b"
				err mutable = errA
				err.(0) = errB
				`,
			expected: shared.ErrNotIndexable,
		},
		"error_assign_immutable": {
			input: `
				errA error = "a"
				errB error = "b"
				errA = errB
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"error_equal_string": {
			input: `
				errA error = "a"
				errA == "a"
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"error_type_params": {
			input:    `e error<number> = "a"`,
			expected: shared.ErrInvalidTypeParams,
		},
		"error_record_name_reserved": {
			input:    `error record = [x number]`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"error_propagate_operand_number": {
			input:    `f function<-> number or error> = [1?]`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"error_propagate_operand_error": {
			input: `
				errBad error = "bad"
				f function<-> number or error> = [errBad?]
				`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"error_propagate_operand_union_without_error": {
			input: `
				g function<-> number or string> = [1]
				f function<-> number or error> = [g()?]
				`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"error_propagate_top_level_operand_number": {
			input:    `1?`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"error_propagate_dead_operand_number": {
			input: `
				f function<-> number> = [1!; 42?]
				f()
				`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"error_propagate_dead_operand_string": {
			input: `
				f function<-> number> = [1!; "x"?]
				f()
				`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"error_propagate_dead_operand_error": {
			input: `
				errBad error = "bad"
				f function<-> number> = [1!; errBad?]
				f()
				`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"error_propagate_dead_operand_list_type_var": {
			input: `
				f function<x list<*T> -> number> = [1!; x?]
				f({1})
				`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"error_propagate_dead_operand_union_nested_list_type_var": {
			input: `
				f function<x list<*T> or number -> number> = [1!; x?]
				f(1)
				`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"success_propagate_dead_assign_target_checks_names": {
			input: `
				f function<-> number> = [
					xs mutable list<list<number>> = {{1}}
					xs.(missing!).(0) = 1!
					0
				]
				f()
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"error_propagate_top_level_pending_routine": {
			input: `
				ok function<-> number or error> = [1]
				h = spawn ok()
				n = ok()?
				wait(h)
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"error_propagate_result_kind": {
			input: `
				ok function<-> number or error> = [1]
				f function<-> number> = [ok()?]
				`,
			expected: shared.ErrPropagateResultKind,
		},
		"success_propagate_top_level": {
			input:    `1!`,
			expected: shared.ErrSuccessPropagateOutsideFunction,
		},
		"success_propagate_result_kind": {
			input: `
				f function<-> string> = [1!]
				f()
				`,
			expected: shared.ErrSuccessPropagateResultKind,
		},
		"success_propagate_union_member_result_kind": {
			input: `
				source function<-> number or string or error> = [1]
				f function<-> number or error> = [
					e = source()!
					e
				]
				f()
				`,
			expected: shared.ErrSuccessPropagateResultKind,
		},
		"success_propagate_generic_type_var": {
			input: `
				identity function<v *T -> *T> = [v!]
				identity(1)
				`,
			expected: shared.ErrSuccessPropagateTypeVar,
		},
		"success_propagate_generic_union_without_error": {
			input: `
				f function<v *T or number -> number> = [v!]
				1
				`,
			expected: shared.ErrSuccessPropagateTypeVar,
		},
		"success_propagate_dead_generic_type_var": {
			input: `
				f function<x *T -> number> = [1!; x!]
				f(1)
				`,
			expected: shared.ErrSuccessPropagateTypeVar,
		},
		"success_propagate_dead_generic_union_without_error": {
			input: `
				f function<v *T or number -> number> = [1!; v!]
				f(1)
				`,
			expected: shared.ErrSuccessPropagateTypeVar,
		},
		"success_propagate_unreachable_checks_names": {
			input: `
				f function<-> number> = [
					1!
					missing
					2
				]
				f()
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"success_propagate_dead_match_arm_checks_names": {
			input: `
				f function<-> number> = [match [
					1! "x"
					_ missing
				]]
				f()
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"extern_not_found": {
			input: `
				f function<-> number> = extern "missing.fn"
				f()
				`,
			expected: shared.ErrExternNotFound,
		},
		"core_extern_not_provided": {
			input: `
				write function<fd number, data string -> number or error> = extern "io.write"
				write(1, "hi")
				0
				`,
			expected: shared.ErrExternNotFound,
		},
		"core_extern_error_not_provided": {
			input: `
				errWriteFailed error = extern "io.write_failed"
				0
				`,
			expected: shared.ErrExternErrorNotFound,
		},
		"extern_kind_mismatch": {
			input: `
				f function<n number -> number> = extern "str.length"
				f(1)
				`,
			expected: shared.ErrExternKindMismatch,
		},
		"extern_name_invalid": {
			input: `
				f function<-> number> = extern "time now"
				f()
				`,
			expected: shared.ErrExternNameInvalid,
		},
		"extern_not_function_type": {
			input:    `x number = extern "time.now"`,
			expected: shared.ErrExternInvalidType,
		},
		"extern_union_type": {
			input:    `x function<-> number> or number = extern "time.now"`,
			expected: shared.ErrExternInvalidType,
		},
		"extern_no_annotation": {
			input:    `f = extern "time.now"`,
			expected: shared.ErrExternInvalidType,
		},
		"extern_field_set": {
			input:    `r.f = extern "time.now"`,
			expected: shared.ErrExternInvalidType,
		},
		"extern_index_set": {
			input:    `l.(0) = extern "time.now"`,
			expected: shared.ErrExternInvalidType,
		},
		"extern_call_arg": {
			input:    `f(extern "time.now")`,
			expected: shared.ErrUnexpectedToken,
		},
		"extern_as_label": {
			input:    `extern = 1`,
			expected: shared.ErrUnexpectedToken,
		},
		"extern_name_not_string": {
			input:    `f function<-> number> = extern time`,
			expected: shared.ErrUnexpectedToken,
		},
		"negative_space": {
			input:    `- 20`,
			expected: shared.ErrUnexpectedToken,
		},
		"unary_minus_label": {
			input: `
				x = 1
				-x
				`,
			expected: shared.ErrUnexpectedToken,
		},
		"double_negative": {
			input:    `--1`,
			expected: shared.ErrUnexpectedToken,
		},
		"tuple_index_negative": {
			input:    `(1, 2).(-1)`,
			expected: shared.ErrTupleIndexOutOfBounds,
		},
		"map_mixed_value_kinds": {
			input:    `m = {"a" = 1, "b" = "x"}`,
			expected: shared.ErrMapMixedKinds,
		},
		"map_mixed_key_kinds": {
			input:    `m = {"a" = 1, 2 = 3}`,
			expected: shared.ErrMapMixedKinds,
		},
		"map_duplicate_literal_keys": {
			input:    `m = {"a" = 1, "a" = 2}`,
			expected: shared.ErrMapDuplicateKey,
		},
		"map_key_operation": {
			input:    `m = {1 + 1 = 2}`,
			expected: shared.ErrMapKeyNotLiteral,
		},
		"map_second_key_label": {
			input: `
				k = "b"
				m = {"a" = 1, k = 2}
				`,
			expected: shared.ErrMapKeyNotLiteral,
		},
		"map_function_key_type": {
			input:    `m map<function<-> number>, number>`,
			expected: shared.ErrMapKeyKind,
		},
		"map_error_key_type": {
			input:    `m map<error, number>`,
			expected: shared.ErrMapKeyKind,
		},
		"map_map_key_type": {
			input:    `m map<map<string, number>, number>`,
			expected: shared.ErrMapKeyKind,
		},
		"map_inferred_function_key": {
			input: `
				f function<-> number> = [1]
				m = {(f) = 1}
				`,
			expected: shared.ErrMapKeyKind,
		},
		"map_one_type_param": {
			input:    `m map<string>`,
			expected: shared.ErrInvalidTypeParams,
		},
		"map_set_not_mutable": {
			input: `
				m = {"a" = 1}
				m.("b") = 2
				`,
			expected: shared.ErrVariableNotMutable,
		},
		"map_set_wrong_value_kind": {
			input: `
				m mutable = {"a" = 1}
				m.("b") = "x"
				`,
			expected: shared.ErrRegisterNotMapValueKind,
		},
		"map_set_wrong_key_kind": {
			input: `
				m mutable = {"a" = 1}
				m.(1) = 2
				`,
			expected: shared.ErrTypeMismatch,
		},
		"map_lookup_wrong_key_kind": {
			input: `
				m = {"a" = 1}
				m.(1)
				`,
			expected: shared.ErrTypeMismatch,
		},
		"map_typed_literal_wrong_value": {
			input:    `m map<string, number> = {"a" = "x"}`,
			expected: shared.ErrTypeMismatch,
		},
		"map_nested_index_assignment": {
			input: `
				m mutable = {"a" = {1, 2}}
				m.("a").(0) = 5
				`,
			expected: shared.ErrMapNestedAssignment,
		},
		"map_nested_field_assignment": {
			input: `
				point record = [x number]
				m mutable map<string, point> = {"a" = {x = 1}}
				m.("a").x = 5
				`,
			expected: shared.ErrMapNestedAssignment,
		},
		"map_empty_literal": {
			input:    `m map<string, number> = {}`,
			expected: shared.ErrUnexpectedToken,
		},
		"map_record_named_map": {
			input: `
				map record = [x number]
				1
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"none_redeclare": {
			input: `
				none = 1
				`,
			expected: shared.ErrBuiltinReserved,
		},
		"none_record_redeclare": {
			input: `
				none record = [x number]
				`,
			expected: shared.ErrBuiltinReserved,
		},
		"none_not_string": {
			input: `
				s string = none
				`,
			expected: shared.ErrTypeMismatch,
		},
		"none_match_not_exhaustive": {
			input: `
				x string or none = "a"
				match x [
					s string s
				]
				`,
			expected: shared.ErrMatchNotExhaustive,
		},
		"none_arithmetic": {
			input: `
				none + 1
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"each_tail_needs_none": {
			input: `
				f function<n number -> number> = [each i in 1 to n [i]]
				f(1)
				`,
			expected: shared.ErrTypeMismatch,
		},
		"map_lookup_question_mark": {
			input: `
				get function<m map<string, number>, k string -> number or error> = [m.(k)? + 1]
				get({"a" = 1}, "a")
				`,
			expected: shared.ErrPropagateNotErrorUnion,
		},
		"map_lookup_not_union_value": {
			input: `
				m = {"a" = 1}
				m.("a") + 1
				`,
			expected: shared.ErrOperatorKindMismatch,
		},
		"recursive_record_no_base_tuple": {
			input: `
				pair record = [p tuple<pair, number>]
				1
				`,
			expected: shared.ErrRecordNoBaseCase,
		},
		"recursive_record_no_base_union": {
			input: `
				bad record = [next bad or tuple<bad, number>]
				1
				`,
			expected: shared.ErrRecordNoBaseCase,
		},
		"recursive_record_no_base_mutual": {
			input: `
				a record = [b b]
				b record = [a a]
				1
				`,
			expected: shared.ErrRecordNoBaseCase,
		},
		"recursive_record_embed_later": {
			input: `
				a record = [embed b]
				b record = [x number]
				1
				`,
			expected: shared.ErrRecordEmbedNotDefined,
		},
		"recursive_record_annotation_before_definition": {
			input: `
				n node = {value=1}
				node record = [value number]
				1
				`,
			expected: shared.ErrUnknownType,
		},
		"recursive_record_duplicate_in_block": {
			input: `
				a record = [x number]
				a record = [y number]
				1
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Run(tc.input, testExterns())
			require.ErrorIs(t, err, tc.expected)
		})
	}
}

func Test_Run_Panic(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected string
	}{
		"slice_list_to_past_end": {
			input: `
				{1, 2}.(0 to 2)
				`,
			expected: shared.SliceOutOfRange,
		},
		"slice_list_from_negative": {
			input: `
				{1, 2}.(-1 to 0)
				`,
			expected: shared.SliceOutOfRange,
		},
		"slice_list_from_after_to": {
			input: `
				{1, 2, 3}.(2 to 0)
				`,
			expected: shared.SliceOutOfRange,
		},
		"slice_string_to_past_end": {
			input: `
				"ab".(1 to 2)
				`,
			expected: shared.SliceOutOfRange,
		},
		"string_index_set_multiple_code_points": {
			input: `
				s mutable = "cat"
				s.(0) = "br"
				`,
			expected: shared.StrSetNotOneCodePoint,
		},
		"string_index_set_empty": {
			input: `
				s mutable = "cat"
				s.(0) = ""
				`,
			expected: shared.StrSetNotOneCodePoint,
		},
		"top_level": {
			input:    `panic("boom")`,
			expected: "boom",
		},
		"extern": {
			input: `
				fail function<-> number> = extern "host.fail"
				fail()
				`,
			expected: "host failed",
		},
		"number": {
			input:    `panic(42)`,
			expected: "42",
		},
		"list": {
			input:    `panic({1, 2})`,
			expected: "{1, 2}",
		},
		"record": {
			input: `
				point record = [x number y number]
				p point = {x=1, y=2}
				panic(p)
				`,
			expected: "point{x=1, y=2}",
		},
		"pipe": {
			input:    `"boom":panic()`,
			expected: "boom",
		},
		"statement": {
			input: `
				x = 1
				panic(x)
				2
				`,
			expected: "1",
		},
		"match_arm_hit": {
			input: `
				match 0 [
					0 panic("zero")
					_ "other"
				]
				`,
			expected: "zero",
		},
		"match_all_arms": {
			input: `
				match 1 [
					1 panic("one")
					_ panic("other")
				]
				`,
			expected: "one",
		},
		"tail_position": {
			input: `
				f function<n number -> number> = [panic(n)]
				f(7)
				`,
			expected: "7",
		},
		"tail_match_arm_hit": {
			input: `
				safe function<a number, b number -> number> = [
					match b [
						0 panic("div by zero")
						_ a / b
					]
				]
				safe(1, 0)
				`,
			expected: "div by zero",
		},
		"tail_match_all_arms": {
			input: `
				f function<n number -> number> = [
					match n [
						1 panic("one")
						_ panic("other")
					]
				]
				f(2)
				`,
			expected: "other",
		},
		"operation_right": {
			input:    `1 + panic("x")`,
			expected: "x",
		},
		"operation_left": {
			input:    `panic("x") + 1`,
			expected: "x",
		},
		"logical": {
			input:    `true and panic("x")`,
			expected: "x",
		},
		"not": {
			input:    `not panic("x")`,
			expected: "x",
		},
		"while_condition": {
			input:    `while panic("x") [1]`,
			expected: "x",
		},
		"while_condition_panic_skips_body": {
			input:    `while panic("x") [panic("body")]`,
			expected: "x",
		},
		"while_condition_never_body_break": {
			input:    `while panic("x") [break]`,
			expected: "x",
		},
		"while_condition_never_match": {
			input: `
				i mutable = 0
				while match i [
					_ panic("x")
				] [1]
				`,
			expected: "x",
		},
		"while_condition_function_panic": {
			input: `
				boom function<-> bool> = [panic("x")]
				while boom() [1]
				`,
			expected: "x",
		},
		"while_body_panic": {
			input:    `while true [panic("x")]`,
			expected: "x",
		},
		"while_error_propagate_top_level_body": {
			input: `
				errBad error = "bad"
				fail function<-> number or error> = [errBad.."cfg"]
				i mutable = 0
				while i < 3 [
					i = i + 1
					fail()?
				]
				`,
			expected: "bad: cfg",
		},
		"while_error_propagate_top_level_condition": {
			input: `
				errBad error = "bad"
				fail function<-> number or error> = [errBad.."cfg"]
				while (fail()?) > 0 [1]
				`,
			expected: "bad: cfg",
		},
		"annotated_assign": {
			input: `
				x number = panic("x")
				x
				`,
			expected: "x",
		},
		"call_arg": {
			input: `
				f function<n number -> number> = [n]
				f(panic("x"))
				`,
			expected: "x",
		},
		"list_element": {
			input:    `{1, panic("x")}`,
			expected: "x",
		},
		"list_first_element": {
			input:    `{panic("x"), 1}`,
			expected: "x",
		},
		"error": {
			input: `
				errA error = "a"
				errB error = "b"
				panic(errA.."x"..errB)
				`,
			expected: "a: x; b",
		},
		"error_propagate_top_level": {
			input: `
				errBad error = "bad"
				fail function<-> number or error> = [errBad]
				fail()?
				`,
			expected: "bad",
		},
		"error_propagate_top_level_context": {
			input: `
				errBad error = "bad"
				fail function<-> number or error> = [errBad.."cfg"]
				n = fail()?
				n
				`,
			expected: "bad: cfg",
		},
		"error_propagate_top_level_each_body": {
			input: `
				errBad error = "bad"
				fail function<-> number or error> = [errBad]
				each _, x in {1, 2} [
					fail()?
				]
				`,
			expected: "bad",
		},
		"error_propagate_top_level_match_arm": {
			input: `
				errBad error = "bad"
				fail function<-> number or error> = [errBad]
				match [
					true fail()?
					_ 0
				]
				`,
			expected: "bad",
		},
		"map_set_nan_key": {
			input: `
				m mutable map<number, string> = {1 = "a"}
				m.(0 / 0) = "nan"
				`,
			expected: shared.MapKeyNaN,
		},
		"map_literal_nan_key": {
			input:    `m = {(0 / 0) = 1}`,
			expected: shared.MapKeyNaN,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Run(tc.input, testExterns())
			var programPanic shared.ProgramPanic
			require.ErrorAs(t, err, &programPanic)
			assert.Equal(t, tc.expected, programPanic.Message)
		})
	}
}

var testErrNotNumber = NewError("num.not_number", "not a number")

func testExterns() map[string]Extern {
	return map[string]Extern{
		"str.length": {
			Type: "function<s string -> number>",
			Call: func(arg any) any { return float64(len(arg.(string))) },
		},
		"time.now": {
			Type: "function<-> number>",
			Call: func(arg any) any { return float64(42) },
		},
		"time.later": {
			Type: "function<-> number>",
			Call: func(arg any) any { return float64(43) },
		},
		"num.parse": {
			Type:   "function<s string -> number or error>",
			Errors: []Error{testErrNotNumber},
			Call: func(arg any) any {
				if arg.(string) == "7" {
					return UnionValue{Tag: 0, Value: float64(7)}
				}
				return UnionValue{Tag: 1, Value: testErrNotNumber.New(arg.(string))}
			},
		},
		"pair.swap": {
			Type: "function<a number, b string -> string, number>",
			Call: func(arg any) any {
				pair := arg.([]any)
				return []any{pair[1], pair[0]}
			},
		},
		"list.clear": {
			Type: "function<l list<number> -> list<number>>",
			Call: func(arg any) any {
				arg.([]any)[0] = float64(99)
				return []any{}
			},
		},
		"log.write": {
			Type: "function<s string -> none>",
			Call: func(arg any) any { return None{} },
		},
		"host.fail": {
			Type: "function<-> number>",
			Call: func(arg any) any { panic(ProgramPanic{Message: "host failed"}) },
		},
	}
}

func Test_Run_Extern(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected any
	}{
		"no_input": {
			input: `
				now function<-> number> = extern "time.now"
				now()
				`,
			expected: float64(42),
		},
		"none_result": {
			input: `
				log function<s string -> none> = extern "log.write"
				log("hi") == none
				`,
			expected: true,
		},
		"single_input": {
			input: `
				strlen function<s string -> number> = extern "str.length"
				strlen("hello")
				`,
			expected: float64(5),
		},
		"multiple_inputs_and_outputs": {
			input: `
				swap function<a number, b string -> string, number> = extern "pair.swap"
				s, n = swap(1, "x")
				s..tostring(n)
				`,
			expected: "x1",
		},
		"error_union_propagate": {
			input: `
				parse function<s string -> number or error> = extern "num.parse"
				next function<s string -> number or error> = [parse(s)? + 1]
				next("7"):match [
					n number n
					e error 0
				]
				`,
			expected: float64(8),
		},
		"error_union_match_error": {
			input: `
				parse function<s string -> number or error> = extern "num.parse"
				parse("x"):match [
					n number "number"
					e error tostring(e)
				]
				`,
			expected: "not a number: x",
		},
		"error_declared_matches_host_error": {
			input: `
				parse function<s string -> number or error> = extern "num.parse"
				errNotNumber error = extern "num.not_number"
				parse("x"):match [
					n number false
					e error e == errNotNumber
				]
				`,
			expected: true,
		},
		"error_host_not_equal_program_error": {
			input: `
				errFirst error = "first"
				parse function<s string -> number or error> = extern "num.parse"
				parse("x"):match [
					n number true
					e error e == errFirst
				]
				`,
			expected: false,
		},
		"error_declared_renders": {
			input: `
				errNotNumber error = extern "num.not_number"
				tostring(errNotNumber.."x")
				`,
			expected: "not a number: x",
		},
		"error_declared_twice_equal": {
			input: `
				errA error = extern "num.not_number"
				errB error = extern "num.not_number"
				errA == errB
				`,
			expected: true,
		},
		"error_declared_in_function": {
			input: `
				parse function<s string -> number or error> = extern "num.parse"
				isNotNumber function<s string -> bool> = [
					errNotNumber error = extern "num.not_number"
					parse(s):match [
						n number false
						e error e == errNotNumber
					]
				]
				isNotNumber("x")
				`,
			expected: true,
		},
		"error_propagated_matches": {
			input: `
				parse function<s string -> number or error> = extern "num.parse"
				errNotNumber error = extern "num.not_number"
				next function<s string -> number or error> = [parse(s)? + 1]
				next("x"):match [
					n number false
					e error e == errNotNumber
				]
				`,
			expected: true,
		},
		"piped": {
			input: `
				strlen function<s string -> number> = extern "str.length"
				"abc":strlen()
				`,
			expected: float64(3),
		},
		"passed_as_value": {
			input: `
				strlen function<s string -> number> = extern "str.length"
				apply function<f function<s string -> number>, s string -> number> = [f(s)]
				apply(strlen, "hi")
				`,
			expected: float64(2),
		},
		"tail_call": {
			input: `
				now function<-> number> = extern "time.now"
				f function<-> number> = [now()]
				f()
				`,
			expected: float64(42),
		},
		"declared_in_function": {
			input: `
				f function<s string -> number> = [
					strlen function<s string -> number> = extern "str.length"
					strlen(s) + 1
				]
				f("ab")
				`,
			expected: float64(3),
		},
		"mutable_reassign": {
			input: `
				now mutable function<-> number> = extern "time.now"
				now function<-> number> = extern "time.later"
				now()
				`,
			expected: float64(43),
		},
		"arg_is_copied": {
			input: `
				clear function<l list<number> -> list<number>> = extern "list.clear"
				l = {1, 2}
				cleared = clear(l)
				l.(0)
				`,
			expected: float64(1),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			actual, err := Run(tc.input, testExterns())
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_NewError(t *testing.T) {
	first := NewError("a.first", "first")
	second := NewError("a.second", "second")

	assert.LessOrEqual(t, first.id, shared.FirstExternErrorID)
	assert.Equal(t, first.id-1, second.id)
	assert.Equal(t, []any{[]any{first.id, "first", []any{"x", "y"}}}, first.New("x", "y"))
	assert.Equal(t, []any{[]any{second.id, "second", []any{}}}, second.New())
}

func Test_Run_ExternErrorDuplicate(t *testing.T) {
	externs := map[string]Extern{
		"a.one": {
			Type:   "function<-> number>",
			Errors: []Error{NewError("a.failed", "failed")},
			Call:   func(arg any) any { return float64(1) },
		},
		"a.two": {
			Type:   "function<-> number>",
			Errors: []Error{NewError("a.failed", "failed")},
			Call:   func(arg any) any { return float64(2) },
		},
	}

	_, err := Run(`1`, externs)
	require.ErrorIs(t, err, shared.ErrExternErrorDuplicate)
}

func Test_Run_ExternErrorSharedByExterns(t *testing.T) {
	errFailed := NewError("a.failed", "failed")
	externs := map[string]Extern{
		"a.one": {
			Type:   "function<-> number or error>",
			Errors: []Error{errFailed},
			Call:   func(arg any) any { return UnionValue{Tag: 1, Value: errFailed.New()} },
		},
		"a.two": {
			Type:   "function<-> number or error>",
			Errors: []Error{errFailed},
			Call:   func(arg any) any { return UnionValue{Tag: 1, Value: errFailed.New()} },
		},
	}

	actual, err := Run(`
		one function<-> number or error> = extern "a.one"
		two function<-> number or error> = extern "a.two"
		errFailed error = extern "a.failed"
		a = one():match [
			n number false
			e error e == errFailed
		]
		b = two():match [
			n number false
			e error e == errFailed
		]
		tostring(a)..tostring(b)
		`, externs)
	require.NoError(t, err)
	assert.Equal(t, "truetrue", actual)
}

func Test_Run_ExternTypeError(t *testing.T) {
	testCases := map[string]struct {
		externType string
		expected   error
	}{
		"empty": {
			externType: "",
			expected:   shared.ErrUnexpectedToken,
		},
		"unclosed": {
			externType: "function<s string -> number",
			expected:   shared.ErrUnexpectedToken,
		},
		"trailing_tokens": {
			externType: "function<s string -> number> number",
			expected:   shared.ErrUnexpectedToken,
		},
		"named_record": {
			externType: "function<p point -> number>",
			expected:   shared.ErrUnknownType,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			externs := map[string]Extern{
				"host.fn": {Type: tc.externType, Call: func(arg any) any { return float64(0) }},
			}
			_, err := Run(`1`, externs)
			require.ErrorIs(t, err, tc.expected)
		})
	}
}

func Test_Compile_TailCall(t *testing.T) {
	testCases := map[string]struct {
		input          string
		expectTailCall bool
	}{
		"direct_call": {
			input: `
				g function<n number -> number> = [n + 1]
				f function<n number -> number> = [g(n)]
				f(1)
				`,
			expectTailCall: true,
		},
		"nested_block": {
			input: `
				g function<n number -> number> = [n + 1]
				f function<n number -> number> = [(m = n; g(m))]
				f(1)
				`,
			expectTailCall: true,
		},
		"match_arm": {
			input: `
				f function<n number -> number> = [
					match n [
						0 0
						_ f(n - 1)
					]
				]
				f(1)
				`,
			expectTailCall: true,
		},
		"match_guard": {
			input: `
				f function<n number -> number> = [
					match [
						n == 0 0
						_ f(n - 1)
					]
				]
				f(1)
				`,
			expectTailCall: true,
		},
		"match_type_binding": {
			input: `
				g function<n number -> string> = ["num"]
				f function<v number or string -> string> = [
					match v [
						n number g(n)
						s string s
					]
				]
				f(1)
				`,
			expectTailCall: true,
		},
		"mutual_recursion": {
			input: `
				isOdd mutable function<n number -> bool> = [false]
				isEven function<n number -> bool> = [
					match n [
						0 true
						_ isOdd(n - 1)
					]
				]
				isEven(1)
				`,
			expectTailCall: true,
		},
		"closure": {
			input: `
				f function<n number -> number> = [
					c function<m number -> number> = [m]
					c(n)
				]
				f(1)
				`,
			expectTailCall: true,
		},
		"operation_wraps_call": {
			input: `
				f function<n number -> number> = [
					match n [
						0 1
						_ n * f(n - 1)
					]
				]
				f(1)
				`,
			expectTailCall: false,
		},
		"union_result_conversion": {
			input: `
				g function<n number -> number> = [n]
				f function<n number -> number or string> = [g(n)]
				f(1)
				`,
			expectTailCall: false,
		},
		"assignment_wraps_call": {
			input: `
				g function<n number -> number> = [n]
				f function<n number -> number> = [x = g(n)]
				f(1)
				`,
			expectTailCall: false,
		},
		"each_body_last": {
			input: `
				g function<n number -> number> = [n]
				f function<l list<number> -> number or none> = [
					each _, v in l [g(v)]
				]
				f({1, 2})
				`,
			expectTailCall: false,
		},
		"top_level_call": {
			input: `
				g function<n number -> number> = [n]
				g(1)
				`,
			expectTailCall: false,
		},
		"pipe": {
			input: `
				g function<n number -> number> = [n + 1]
				f function<n number -> number> = [n:g()]
				f(1)
				`,
			expectTailCall: true,
		},
		"pipe_chain": {
			input: `
				g function<n number -> number> = [n + 1]
				f function<n number -> number> = [n:g():g()]
				f(1)
				`,
			expectTailCall: true,
		},
		"pipe_match_arm": {
			input: `
				g function<n number -> number> = [n + 1]
				f function<n number -> number> = [
					n:match [
						0 g(n)
						_ 1
					]
				]
				f(1)
				`,
			expectTailCall: true,
		},
		"pipe_each": {
			input: `
				g function<n number -> number> = [n]
				f function<l list<number> -> number or none> = [
					l:each _, v [g(v)]
				]
				f({1, 2})
				`,
			expectTailCall: false,
		},
		"assignment_wraps_pipe": {
			input: `
				g function<n number -> number> = [n + 1]
				f function<n number -> number> = [x = n:g()]
				f(1)
				`,
			expectTailCall: false,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			block, err := frontend.Parse(frontend.NewLexer(tc.input))
			require.NoError(t, err)
			program, err := frontend.Compile(block, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expectTailCall, hasTailCall(program))
		})
	}
}

func hasTailCall(program ir.Program) bool {
	for _, block := range program.Blocks {
		for _, instr := range block.Instructions {
			if instr.Type == ir.Opcode_TailCall {
				return true
			}
		}
	}
	return false
}

func Test_Compile_MatchExits(t *testing.T) {
	testCases := map[string]struct {
		input         string
		expectedExits int
	}{
		"value_arms": {
			input: `
				f function<n number -> string> = [
					match n [
						0 "zero"
						_ "other"
					]
				]
				f(1)
				`,
			expectedExits: 2,
		},
		"guard_arms": {
			input: `
				f function<n number -> string> = [
					match [
						n > 10 "big"
						n > 5 "medium"
						_ "small"
					]
				]
				f(1)
				`,
			expectedExits: 3,
		},
		"tail_call_arm": {
			input: `
				f function<n number -> string> = [
					match n [
						0 "done"
						_ f(n - 1)
					]
				]
				f(1)
				`,
			expectedExits: 1,
		},
		"nested_match": {
			input: `
				f function<n number -> number> = [
					match n [
						0 0
						_ match n > 10 [
							true 10
							false 5
						]
					]
				]
				f(1)
				`,
			expectedExits: 3,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			block, err := frontend.Parse(frontend.NewLexer(tc.input))
			require.NoError(t, err)
			program, err := frontend.Compile(block, nil)
			require.NoError(t, err)
			functionBlock := program.Blocks[1]
			assert.Equal(t, tc.expectedExits, countExits(functionBlock))
			assert.False(t, hasCopy(functionBlock))
			assert.True(t, endsWithUnreachable(functionBlock))
		})
	}
}

func countExits(block ir.BlockInfo) int {
	count := 0
	for _, instr := range block.Instructions {
		if instr.Type == ir.Opcode_Exit {
			count++
		}
	}
	return count
}

func hasCopy(block ir.BlockInfo) bool {
	for _, instr := range block.Instructions {
		if instr.Type == ir.Opcode_Copy {
			return true
		}
	}
	return false
}

func endsWithUnreachable(block ir.BlockInfo) bool {
	last := block.Instructions[len(block.Instructions)-1]
	return last.Type == ir.Opcode_Unreachable
}

func Test_Compile_ErrorPropagateExits(t *testing.T) {
	input := `
		ok function<-> number or error> = [1]
		f function<-> number or error> = [
			n = ok()?
			n * 2
		]
		f()
		`
	block, err := frontend.Parse(frontend.NewLexer(input))
	require.NoError(t, err)
	program, err := frontend.Compile(block, nil)
	require.NoError(t, err)
	assert.Equal(t, 2, countExits(program.Blocks[2]))
}

func Test_Compile_SuccessPropagateExits(t *testing.T) {
	testCases := map[string]struct {
		input             string
		expectedExits     int
		expectUnreachable bool
	}{
		"plain_value_returns_once": {
			input: `
				f function<-> number or error> = [
					v = 1!
					"ignored"
				]
				f()
				`,
			expectedExits:     1,
			expectUnreachable: true,
		},
		"mixed_union_return_and_continue": {
			input: `
				parse function<s string -> number or error> = [tonumber(s)]
				f function<s string -> number or error> = [
					e = parse(s)!
					e
				]
				f("1")
				`,
			expectedExits: 2,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			block, err := frontend.Parse(frontend.NewLexer(tc.input))
			require.NoError(t, err)
			program, err := frontend.Compile(block, nil)
			require.NoError(t, err)
			functionBlock := program.Blocks[len(program.Blocks)-1]
			assert.Equal(t, tc.expectedExits, countExits(functionBlock))
			assert.Equal(t, tc.expectUnreachable, endsWithUnreachable(functionBlock))
		})
	}
}

func Test_Run_Routine(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected any
	}{
		"spawn_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				a = spawn double(1)
				b = spawn double(2)
				wait(a) + wait(b)
				`,
			expected: float64(6),
		},
		"no_arg": {
			input: `
				answer function<-> number> = [42]
				h = spawn answer()
				wait(h)
				`,
			expected: float64(42),
		},
		"pipe_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(4)
				h:wait()
				`,
			expected: float64(8),
		},
		"spawn_piped_call": {
			input: `
				add function<a number, b number -> number> = [a + b]
				h = spawn 1:add(2)
				wait(h)
				`,
			expected: float64(3),
		},
		"each_wait_all": {
			input: `
				double function<n number -> number> = [n * 2]
				handles mutable list<routine<number>>
				each _, id in {1, 2, 3} [
					handles = handles .. {spawn double(id)}
				]
				handles:wait()
				`,
			expected: []any{float64(2), float64(4), float64(6)},
		},
		"each_range_wait_all": {
			input: `
				double function<n number -> number> = [n * 2]
				handles mutable list<routine<number>>
				each i in 0 to 2 [
					handles = handles .. {spawn double(i)}
				]
				wait(handles)
				`,
			expected: []any{float64(0), float64(2), float64(4)},
		},
		"while_condition_spawn_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				i mutable = 0
				while wait(spawn double(i)) < 6 [
					i = i + 1
				]
				i
				`,
			expected: float64(3),
		},
		"while_body_spawn_wait_each_iteration": {
			input: `
				double function<n number -> number> = [n * 2]
				i mutable = 0
				r = while i < 3 [
					i = i + 1
					h = spawn double(i)
					wait(h)
				]
				r
				`,
			expected: shared.UnionValue{Tag: 1, Value: float64(6)},
		},
		"while_body_wait_spawn_accumulates": {
			input: `
				double function<n number -> number> = [n * 2]
				total mutable = 0
				i mutable = 0
				while i < 3 [
					i = i + 1
					total = total + wait(spawn double(i))
				]
				total
				`,
			expected: float64(12),
		},
		"while_wait_list_after_loop": {
			input: `
				double function<n number -> number> = [n * 2]
				handles mutable list<routine<number>>
				i mutable = 0
				while i < 3 [
					i = i + 1
					handles = handles..{spawn double(i)}
				]
				wait(handles)
				`,
			expected: []any{float64(2), float64(4), float64(6)},
		},
		"while_outer_routine_untouched": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(2)
					i mutable = 0
					while i < 2 [
						i = i + 1
					]
					wait(h) + i
				]
				f()
				`,
			expected: float64(6),
		},
		"while_condition_never_routine_untouched": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(2)
					v number = match [
						false while panic("x") [1]
						_ 4
					]
					wait(h) + v
				]
				f()
				`,
			expected: float64(8),
		},
		"while_condition_never_break_waits_outer": {
			input: `
				double function<n number -> number> = [n * 2]
				while true [
					h = spawn double(1)
					while (wait(h); break) [1]
				]
				0
				`,
			expected: float64(0),
		},
		"while_condition_never_body_does_not_move_outer_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(2)
				while true [
					while break [wait(h)]
				]
				wait(h)
				`,
			expected: float64(4),
		},
		"while_condition_break_routine_untouched": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(2)
					i mutable = 0
					while i < 2 [
						i = i + 1
						v none = match [
							i == 2 while break [1]
							_ none
						]
						v
					]
					wait(h) + i
				]
				f()
				`,
			expected: float64(6),
		},
		"while_zero_iterations_spawn_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				while false [
					h = spawn double(1)
					wait(h)
				]
				`,
			expected: shared.UnionValue{Tag: 0, Value: shared.NoneValue{}},
		},
		"while_wait_before_break": {
			input: `
				double function<n number -> number> = [n * 2]
				i mutable = 0
				r = while i < 3 [
					i = i + 1
					h = spawn double(i)
					v = wait(h)
					match i == 2 [
						true break
						false v
					]
				]
				tostring(r)
				`,
			expected: "2",
		},
		"empty_list": {
			input: `
				handles list<routine<number>>
				length(wait(handles))
				`,
			expected: float64(0),
		},
		"list_literal": {
			input: `
				double function<n number -> number> = [n * 2]
				wait({spawn double(1), spawn double(2)})
				`,
			expected: []any{float64(2), float64(4)},
		},
		"tuple": {
			input: `
				double function<n number -> number> = [n * 2]
				greet function<s string -> string> = ["hi " .. s]
				pair = (spawn double(1), spawn greet("bob"))
				n, s = wait(pair)
				s .. tostring(n)
				`,
			expected: "hi bob2",
		},
		"map": {
			input: `
				double function<n number -> number> = [n * 2]
				jobs = {"a" = spawn double(1), "b" = spawn double(2)}
				total mutable = 0
				each _, n in jobs:wait() [
					total = total + n
				]
				total
				`,
			expected: float64(6),
		},
		"union": {
			input: `
				double function<n number -> number> = [n * 2]
				h routine<number> or none = spawn double(5)
				match wait(h) [
					n number n
					x none 0
				]
				`,
			expected: float64(10),
		},
		"union_none": {
			input: `
				h routine<number> or none = none
				match wait(h) [
					n number n
					x none 0
				]
				`,
			expected: float64(0),
		},
		"union_result_union": {
			input: `
				parse function<s string -> number or error> = [tonumber(s)]
				h routine<number or error> or string = spawn parse("7")
				match wait(h) [
					n number n
					e error 0
					s string 1
				]
				`,
			expected: float64(7),
		},
		"move": {
			input: `
				double function<n number -> number> = [n * 2]
				a = spawn double(3)
				b = a
				wait(b)
				`,
			expected: float64(6),
		},
		"length_does_not_move": {
			input: `
				double function<n number -> number> = [n * 2]
				hs = {spawn double(1), spawn double(2)}
				count = length(hs)
				results = wait(hs)
				count + length(results)
				`,
			expected: float64(4),
		},
		"pass_to_function": {
			input: `
				double function<n number -> number> = [n * 2]
				collect function<hs list<routine<number>> -> list<number>> = [hs:wait()]
				hs = {spawn double(1), spawn double(2)}
				collect(hs)
				`,
			expected: []any{float64(2), float64(4)},
		},
		"pass_to_function_tail_call": {
			input: `
				double function<n number -> number> = [n * 2]
				sum function<hs list<routine<number>> -> number> = [
					total mutable = 0
					each _, n in wait(hs) [
						total = total + n
					]
					total
				]
				run function<-> number> = [
					hs = {spawn double(1), spawn double(2)}
					sum(hs)
				]
				run()
				`,
			expected: float64(6),
		},
		"spawn_with_routine_arg": {
			input: `
				double function<n number -> number> = [n * 2]
				plusOne function<h routine<number> -> number> = [wait(h) + 1]
				inner = spawn double(2)
				outer = spawn plusOne(inner)
				wait(outer)
				`,
			expected: float64(5),
		},
		"spawn_inside_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				quadruple function<n number -> number> = [
					h = spawn double(n)
					wait(h) * 2
				]
				h = spawn quadruple(3)
				wait(h)
				`,
			expected: float64(12),
		},
		"generic_spawn": {
			input: `
				identity function<v *T -> *T> = [v]
				h = spawn identity("x")
				wait(h)
				`,
			expected: "x",
		},
		"match_arms_agree": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(2)
				match true [
					true wait(h)
					false wait(h) + 1
				]
				`,
			expected: float64(4),
		},
		"match_result_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				h = match false [
					true spawn double(1)
					false spawn double(2)
				]
				wait(h)
				`,
			expected: float64(4),
		},
		"match_never_arm": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(2)
				match true [
					true wait(h)
					false panic("no")
				]
				`,
			expected: float64(4),
		},
		"tail_match_arms": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<b bool -> number> = [
					h = spawn double(2)
					match b [
						true wait(h)
						false wait(h) + 1
					]
				]
				f(false)
				`,
			expected: float64(5),
		},
		"block_scope": {
			input: `
				double function<n number -> number> = [n * 2]
				x = (
					h = spawn double(2)
					wait(h)
				)
				x
				`,
			expected: float64(4),
		},
		"waited_inside_each_body": {
			input: `
				double function<n number -> number> = [n * 2]
				total mutable = 0
				each _, id in {1, 2} [
					h = spawn double(id)
					total = total + wait(h)
				]
				total
				`,
			expected: float64(6),
		},
		"break_keeps_outer_routines": {
			input: `
				double function<n number -> number> = [n * 2]
				handles mutable list<routine<number>>
				each _, id in {1, 2, 3} [
					handles = handles .. {spawn double(id)}
					match id == 2 [
						true break
						false none
					]
				]
				wait(handles)
				`,
			expected: []any{float64(2), float64(4)},
		},
		"error_propagate_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				parse function<s string -> number or error> = [tonumber(s)]
				f function<-> number or error> = [
					h = spawn double(2)
					a = wait(h)
					b = parse("3")?
					a + b
				]
				f()
				`,
			expected: UnionValue{Tag: 0, Value: float64(7)},
		},
		"success_propagate_plain_error_after_spawn": {
			input: `
				double function<n number -> number> = [n * 2]
				errBad error = "bad"
				f function<-> number> = [
					h = spawn double(2)
					e = errBad!
					wait(h) + length(tostring(e))
				]
				f()
				`,
			expected: float64(7),
		},
		"closure_shares_state": {
			input: `
				count mutable = 0
				bump function<-> number> = [
					count = count + 1
					count
				]
				h = spawn bump()
				wait(h)
				count
				`,
			expected: float64(1),
		},
		"many_routines_share_state": {
			input: `
				count mutable = 0
				bump function<n number -> number> = [
					count = count + n
					n
				]
				handles mutable list<routine<number>>
				each i in 0 to 100 [
					handles = handles .. {spawn bump(1)}
				]
				length(wait(handles))
				`,
			expected: float64(101),
		},
		"extern_in_routine": {
			input: `
				now function<-> number> = extern "time.now"
				h = spawn now()
				wait(h)
				`,
			expected: float64(42),
		},
		"routine_reassign_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				h mutable = spawn double(1)
				a = wait(h)
				h = spawn double(2)
				a + wait(h)
				`,
			expected: float64(6),
		},
		"call_arg_routine_then_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h = spawn double(2)
					h2 = spawn double(3)
					consume(h, wait(h2))
				]
				f()
				`,
			expected: float64(10),
		},
		"call_arg_routine_then_literal_completion": {
			input: `
				double function<n number -> number> = [n * 2]
				total function<hs list<routine<number>> -> number> = [
					sum mutable = 0
					each _, n in wait(hs) [
						sum = sum + n
					]
					sum
				]
				f function<-> number> = [
					h = spawn double(2)
					total({h, spawn double(3)})
				]
				f()
				`,
			expected: float64(10),
		},
		"success_propagate_mixed_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				parse function<s string -> number or error> = [tonumber(s)]
				f function<s string -> number or error> = [
					h = spawn double(2)
					a = wait(h)
					v = parse(s)!
					a + length(tostring(v))
				]
				match f("3") [
					n number n
					e error 0
				]
				`,
			expected: float64(3),
		},
		"logical_right_exits_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number>, b bool -> number> = [
					b and (wait(h); 1!)
					wait(h)
				]
				h1 = spawn double(2)
				a = f(h1, false)
				h2 = spawn double(3)
				b = f(h2, true)
				tostring(a) .. "," .. tostring(b)
				`,
			expected: "4,1",
		},
		"logical_or_right_exits_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number>, b bool -> number> = [
					b or (wait(h); 1!)
					wait(h)
				]
				h1 = spawn double(2)
				a = f(h1, true)
				h2 = spawn double(3)
				b = f(h2, false)
				tostring(a) .. "," .. tostring(b)
				`,
			expected: "4,1",
		},
		"while_body_exits_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number>, b bool -> number> = [
					while b [wait(h)!]
					wait(h)
				]
				h1 = spawn double(2)
				a = f(h1, false)
				h2 = spawn double(3)
				b = f(h2, true)
				tostring(a) .. "," .. tostring(b)
				`,
			expected: "4,6",
		},
		"while_body_branch_exits_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number>, b bool -> number> = [
					while b [
						match b [
							true wait(h)!
							false none
						]
					]
					wait(h)
				]
				h1 = spawn double(2)
				a = f(h1, false)
				h2 = spawn double(3)
				b = f(h2, true)
				tostring(a) .. "," .. tostring(b)
				`,
			expected: "4,6",
		},
		"match_branch_exits_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number>, b bool -> number> = [
					match b [
						true wait(h)!
						false none
					]
					wait(h)
				]
				h1 = spawn double(2)
				a = f(h1, false)
				h2 = spawn double(3)
				b = f(h2, true)
				tostring(a) .. "," .. tostring(b)
				`,
			expected: "4,6",
		},
		"break_preserves_enclosing_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h = spawn double(2)
					consume(h, (each i in 1 to 3 [break]; 5))
				]
				f()
				`,
			expected: float64(9),
		},
		"routine_or_error_question_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number> or error -> number or error> = [wait(h?)]
				match f(spawn double(2)) [
					n number n
					e error 0
				]
				`,
			expected: float64(4),
		},
		"routine_or_error_question_variable": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number> or error -> number or error> = [
					r = h?
					wait(r)
				]
				match f(spawn double(2)) [
					n number n
					e error 0
				]
				`,
			expected: float64(4),
		},
		"routine_or_error_question_error_branch": {
			input: `
				errBad error = "bad"
				f function<h routine<number> or error -> number or error> = [wait(h?)]
				h routine<number> or error = errBad
				match f(h) [
					n number n
					e error length(tostring(e))
				]
				`,
			expected: float64(3),
		},
		"match_guard_never_routine_ownership": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number> -> number> = [match [
					(wait(h)
						1!) "x"
					_ "y"
				]]
				f(spawn double(2))
				`,
			expected: float64(1),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			actual, err := Run(tc.input, testExterns())
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_Run_RoutineError(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected error
	}{
		"spawn_not_call": {
			input:    `h = spawn 1`,
			expected: shared.ErrSpawnNotCall,
		},
		"not_waited": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"not_waited_in_function": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(1)
					0
				]
				f()
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"not_waited_in_block": {
			input: `
				double function<n number -> number> = [n * 2]
				x = (
					h = spawn double(1)
					0
				)
				x
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"param_not_waited": {
			input: `
				drop function<h routine<number> -> number> = [0]
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"dropped_statement": {
			input: `
				double function<n number -> number> = [n * 2]
				spawn double(1)
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"dropped_program_result": {
			input: `
				double function<n number -> number> = [n * 2]
				spawn double(1)
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"dropped_each_body": {
			input: `
				double function<n number -> number> = [n * 2]
				each _, id in {1, 2} [
					spawn double(id)
				]
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"not_waited_in_each_body": {
			input: `
				double function<n number -> number> = [n * 2]
				each _, id in {1, 2} [
					h = spawn double(id)
					0
				]
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"waited_twice": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				a = wait(h)
				wait(h)
				`,
			expected: shared.ErrRoutineMoved,
		},
		"used_after_move": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				g = h
				a = wait(g)
				wait(h)
				`,
			expected: shared.ErrRoutineMoved,
		},
		"length_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				hs = {spawn double(1)}
				a = wait(hs)
				length(hs)
				`,
			expected: shared.ErrRoutineMoved,
		},
		"overwritten": {
			input: `
				double function<n number -> number> = [n * 2]
				h mutable = spawn double(1)
				h = spawn double(2)
				wait(h)
				`,
			expected: shared.ErrRoutineOverwritten,
		},
		"result_kind": {
			input: `
				f function<-> routine<number>> = [panic("x")]
				0
				`,
			expected: shared.ErrRoutineResult,
		},
		"result_kind_nested": {
			input: `
				f function<-> list<routine<number>>> = [panic("x")]
				0
				`,
			expected: shared.ErrRoutineResult,
		},
		"record_field": {
			input: `
				job record = [h routine<number>]
				0
				`,
			expected: shared.ErrRoutineInRecord,
		},
		"type_var": {
			input: `
				double function<n number -> number> = [n * 2]
				identity function<v *T -> *T> = [v]
				h = spawn double(1)
				identity(h)
				`,
			expected: shared.ErrRoutineTypeVar,
		},
		"extern_param": {
			input: `
				f function<h routine<number> -> number> = extern "host.f"
				0
				`,
			expected: shared.ErrRoutineExtern,
		},
		"map_key": {
			input: `
				m map<routine<number>, number>
				0
				`,
			expected: shared.ErrMapKeyKind,
		},
		"captured_read": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				f function<-> number> = [wait(h)]
				f()
				`,
			expected: shared.ErrRoutineCaptured,
		},
		"captured_write": {
			input: `
				double function<n number -> number> = [n * 2]
				h mutable = spawn double(1)
				a = wait(h)
				f function<-> number> = [
					h = spawn double(2)
					0
				]
				f()
				`,
			expected: shared.ErrRoutineCaptured,
		},
		"match_one_arm_waits": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				match true [
					true wait(h)
					false 0
				]
				`,
			expected: shared.ErrRoutineMaybeWaited,
		},
		"logical_right_waits": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				false and wait(h) == 2
				`,
			expected: shared.ErrRoutineMaybeWaited,
		},
		"each_moves_outer": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				each _, id in {1, 2} [
					wait(h)
				]
				0
				`,
			expected: shared.ErrRoutineMovedInLoop,
		},
		"break_with_pending_inner": {
			input: `
				double function<n number -> number> = [n * 2]
				each _, id in {1, 2} [
					h = spawn double(id)
					match id == 1 [
						true break
						false wait(h)
					]
				]
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"while_condition_never_body_spawn_not_waited": {
			input: `
				double function<n number -> number> = [n * 2]
				while panic("x") [spawn double(1)]
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"while_condition_never_break_moves_outer": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				while true [
					while (wait(h); break) [1]
				]
				0
				`,
			expected: shared.ErrRoutineMovedInLoop,
		},
		"while_condition_never_body_break_moves_outer": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				while (panic("x")) [wait(h); break]
				0
				`,
			expected: shared.ErrRoutineMovedInLoop,
		},
		"while_condition_never_spawn_not_waited": {
			input: `
				double function<n number -> number> = [n * 2]
				while (h = spawn double(1); panic("x")) [1]
				0
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"while_condition_never_body_scope_gone_after_loop": {
			input: `
				double function<n number -> number> = [n * 2]
				while true [
					while break [
						inner = spawn double(3)
						wait(inner)
					]
				]
				inner
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"while_condition_never_body_waits_outer_twice": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				while (panic("x")) [wait(h); wait(h)]
				0
				`,
			expected: shared.ErrRoutineMoved,
		},
		"while_condition_never_body_propagate_pending": {
			input: `
				double function<n number -> number> = [n * 2]
				parse function<s string -> number or error> = [tonumber(s)]
				g function<-> number or error> = [
					while (panic("x")) [
						h = spawn double(1)
						parse("2")?
					]
					0
				]
				g()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"propagate_pending": {
			input: `
				double function<n number -> number> = [n * 2]
				parse function<s string -> number or error> = [tonumber(s)]
				f function<-> number or error> = [
					h = spawn double(2)
					b = parse("3")?
					wait(h) + b
				]
				f()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"success_propagate_plain_pending": {
			input: `
				double function<n number -> number> = [n * 2]
				ok function<-> number or error> = [1]
				f function<-> number or error> = [
					h = spawn double(2)
					ok()!
					wait(h)
				]
				f()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"success_propagate_mixed_pending": {
			input: `
				double function<n number -> number> = [n * 2]
				parse function<s string -> number or error> = [tonumber(s)]
				f function<s string -> number or error> = [
					h = spawn double(2)
					v = parse(s)!
					wait(h)
					v
				]
				f("3")
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"success_propagate_call_arg_pending_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h = spawn double(2)
					consume(h, 42!)
				]
				f()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"success_propagate_nested_literal_pending_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(2)
					length({h, 1!})
				]
				f()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"success_propagate_tuple_pending_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(2)
					wait((h, 1!))
				]
				f()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"success_propagate_map_literal_pending_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(2)
					length({"a" = h, "b" = 1!})
				]
				f()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"success_propagate_spawn_arg_pending_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h = spawn double(2)
					r = spawn consume(h, 42!)
					wait(r)
				]
				f()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"success_propagate_mixed_call_arg_pending_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				parse function<s string -> number or error> = [tonumber(s)]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<s string -> number or error> = [
					h = spawn double(2)
					consume(h, parse(s)!)
				]
				f("3")
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"error_propagate_call_arg_pending_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				parse function<s string -> number or error> = [tonumber(s)]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<s string -> number or error> = [
					h = spawn double(2)
					consume(h, parse(s)?)
				]
				f("3")
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"logical_right_moves_routine_before_exit": {
			input: `
				double function<n number -> number> = [n * 2]
				parse function<s string -> number or error> = [tonumber(s)]
				f function<h routine<number>, b bool, s string -> number or error> = [
					b and (wait(h); parse(s)!)
					wait(h)
				]
				h = spawn double(2)
				f(h, false, "3")
				`,
			expected: shared.ErrRoutineMaybeWaited,
		},
		"while_body_repeats_after_wait": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number>, b bool -> number> = [
					while b [wait(h); none]
					wait(h)
				]
				h = spawn double(2)
				f(h, false)
				`,
			expected: shared.ErrRoutineMovedInLoop,
		},
		"while_body_mixed_exit_error_path_repeats": {
			input: `
				double function<n number -> number> = [n * 2]
				parse function<s string -> number or error> = [tonumber(s)]
				f function<h routine<number>, b bool, s string -> number or error> = [
					while b [wait(h); parse(s)!]
					wait(h)
				]
				h = spawn double(2)
				f(h, false, "3")
				`,
			expected: shared.ErrRoutineMovedInLoop,
		},
		"break_with_in_flight_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					each i in 1 to 3 [
						h = spawn double(2)
						consume(h, match true [
							true break
							false 1
						])
					]
				]
				f()
				`,
			expected: shared.ErrRoutineNotWaited,
		},
		"tail_match_arm_pending": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<b bool -> number> = [
					h = spawn double(2)
					match b [
						true wait(h)
						false 0
					]
				]
				f(true)
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"index": {
			input: `
				double function<n number -> number> = [n * 2]
				hs = {spawn double(1)}
				wait(hs.(0))
				`,
			expected: shared.ErrRoutineOperation,
		},
		"slice": {
			input: `
				double function<n number -> number> = [n * 2]
				hs = {spawn double(1)}
				wait(hs.(0 to 0))
				`,
			expected: shared.ErrRoutineOperation,
		},
		"index_set": {
			input: `
				double function<n number -> number> = [n * 2]
				hs mutable = {spawn double(1)}
				hs.(0) = spawn double(2)
				wait(hs)
				`,
			expected: shared.ErrRoutineOperation,
		},
		"each_over_routines": {
			input: `
				double function<n number -> number> = [n * 2]
				hs = {spawn double(1)}
				each _, h in hs [
					wait(h)
				]
				0
				`,
			expected: shared.ErrRoutineOperation,
		},
		"match_subject": {
			input: `
				double function<n number -> number> = [n * 2]
				h routine<number> or none = spawn double(1)
				match h [
					r routine<number> wait(r)
					n none 0
				]
				`,
			expected: shared.ErrRoutineOperation,
		},
		"destructure": {
			input: `
				double function<n number -> number> = [n * 2]
				a, b = (spawn double(1), spawn double(2))
				wait(a) + wait(b)
				`,
			expected: shared.ErrRoutineOperation,
		},
		"equal": {
			input: `
				double function<n number -> number> = [n * 2]
				a = spawn double(1)
				b = spawn double(1)
				a == b
				`,
			expected: shared.ErrRoutineOperation,
		},
		"tostring": {
			input: `
				double function<n number -> number> = [n * 2]
				h = spawn double(1)
				tostring(h)
				`,
			expected: shared.ErrRoutineOperation,
		},
		"declaration_without_value": {
			input: `
				h mutable routine<number>
				0
				`,
			expected: shared.ErrRoutineOperation,
		},
		"wait_no_routine": {
			input:    `wait(1)`,
			expected: shared.ErrWaitNoRoutine,
		},
		"wait_reserved": {
			input: `
				wait = 1
				wait
				`,
			expected: shared.ErrBuiltinReserved,
		},
		"routine_type_reserved": {
			input: `
				routine record = [x number]
				0
				`,
			expected: shared.ErrTypeAlreadyDefined,
		},
		"error_propagate_routine_or_error_pending_routine": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number> or error -> number or error> = [
					g = spawn double(2)
					wait(h?) + wait(g)
				]
				f(spawn double(2))
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"error_propagate_routine_or_error_in_flight_arg": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<h routine<number> or error -> number or error> = [
					g = spawn double(2)
					consume(g, wait(h?))
				]
				f(spawn double(2))
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"routine_mutable_arg_reassigned_pending_exit": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h mutable = spawn double(2)
					consume(h, (h = spawn double(3); wait(h); 42!))
				]
				f()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"routine_mutable_arg_reassigned_pending_question": {
			input: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number or error -> number or error> = [wait(h) + n?]
				f function<-> number or error> = [
					h mutable = spawn double(2)
					consume(h, (h = spawn double(3); wait(h); tonumber("bad")?))
				]
				f()
				`,
			expected: shared.ErrRoutinePendingAtExit,
		},
		"while_condition_success_propagate_body_name_checked": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					while 1! [nope]
					0
				]
				f()
				`,
			expected: shared.ErrVariableNotDefined,
		},
		"break_success_propagate_body_routine_pending": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					each i in 1 to 3 [
						g = spawn double(1)
						break?
					]
					0
				]
				f()
				`,
			expected: shared.ErrRoutineNotWaited,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Run(tc.input, testExterns())
			require.ErrorIs(t, err, tc.expected)
		})
	}
}

func Test_Run_ErrorPosition(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected string
	}{
		"parse_error": {
			input:    "x = )",
			expected: "1:5: unexpected token: CloseParan",
		},
		"compile_error": {
			input:    "x = 1\ny",
			expected: "2:1: variable is not defined: y",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Run(tc.input, testExterns())
			assert.EqualError(t, err, tc.expected)
		})
	}
}

func Test_Run_RoutinePanic(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected string
	}{
		"condition_never_body_waits_outer": {
			input: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(2)
					while panic("boom") [wait(h)]
					wait(h)
					0
				]
				f()
				`,
			expected: "boom",
		},
		"panic_raised_at_wait": {
			input: `
				fail function<n number -> number> = [panic("boom " .. tostring(n))]
				h = spawn fail(1)
				wait(h)
				`,
			expected: "boom 1",
		},
		"first_panic_in_order": {
			input: `
				fail function<n number -> number> = [panic("boom " .. tostring(n))]
				ok function<n number -> number> = [n]
				wait({spawn ok(0), spawn fail(1), spawn fail(2)})
				`,
			expected: "boom 1",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Run(tc.input, testExterns())
			var programPanic shared.ProgramPanic
			require.ErrorAs(t, err, &programPanic)
			assert.Equal(t, tc.expected, programPanic.Message)
		})
	}
}
