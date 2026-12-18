package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/fletcharoo/tarn/go/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func fileSystem(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, source := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(source)}
	}
	return fsys
}

func Test_Execute(t *testing.T) {
	testCases := map[string]struct {
		files    map[string]string
		expected int
	}{
		"public_enum": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					c g.colors = g.colors.green
					match c [
						g.colors.red 1
						g.colors.green 2
					]
					`,
				"g.tarn": `colors public enum = [ red green ]`,
			},
			expected: 2,
		},
		"public_enum_used_inside_module": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					match g.next(g.colors.red) [
						g.colors.red 1
						g.colors.green 2
					]
					`,
				"g.tarn": `
					colors public enum = [ red green ]
					next public function<c colors -> colors> = [
						match c [
							colors.red colors.green
							colors.green colors.red
						]
					]
					`,
			},
			expected: 2,
		},
		"no_modules": {
			files:    map[string]string{"main.tarn": "7"},
			expected: 7,
		},
		"public_function": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.double(4)
					`,
				"g.tarn": `double public function<n number -> number> = [n * 2]`,
			},
			expected: 8,
		},
		"public_generic_function": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					length(g.wrap(g.wrap(1)))
					`,
				"g.tarn": `
					count number = 1
					listOf function<v *T -> list<*T>> = [{v}]
					wrap public function<v *T -> list<*T>> = [listOf(v)]
					`,
			},
			expected: 1,
		},
		"public_generic_function_uses_module_import": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.pairWithTen("a").(1)
					`,
				"g.tarn": `
					h = use "./h.tarn"
					pairWithTen public function<v *T -> tuple<*T, number>> = [(v, h.ten)]
					`,
				"h.tarn": `ten public number = 10`,
			},
			expected: 10,
		},
		"public_value": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.ten
					`,
				"g.tarn": `ten public number = 10`,
			},
			expected: 10,
		},
		"public_error": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					match g.check(5) [
						n number n
						e error match [
							e == g.errBad 3
							_ 4
						]
					]
					`,
				"g.tarn": `
					errBad public error = "bad"
					check public function<n number -> number or error> = [errBad]
					`,
			},
			expected: 3,
		},
		"private_function_used_inside_module": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.quadruple(2)
					`,
				"g.tarn": `
					double function<n number -> number> = [n * 2]
					quadruple public function<n number -> number> = [double(double(n))]
					`,
			},
			expected: 8,
		},
		"private_mutable_state": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.bump()
					g.bump()
					`,
				"g.tarn": `
					count mutable = 0
					bump public function<-> number> = [
						count = count + 1
						count
					]
					`,
			},
			expected: 2,
		},
		"record_declaration_default": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					p g.point
					p.x
					`,
				"g.tarn": `
					point public record = [
						x public number = 7
						y public number = 1
					]
					`,
			},
			expected: 7,
		},
		"record_literal_default": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					p g.point = {y = 2}
					p.x + p.y
					`,
				"g.tarn": `point public record = [x public number = 7 y public number = 1]`,
			},
			expected: 9,
		},
		"empty_literal_module_record": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					p g.point = {}
					l mutable list<g.point> = {}
					l ..= {{y = 2}}
					p.x + l.(0).y
					`,
				"g.tarn": `point public record = [x public number = 7 y public number = 1]`,
			},
			expected: 9,
		},
		"record_literal_arg_default": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.sum({y = 2})
					`,
				"g.tarn": `
					point public record = [x public number = 7 y public number = 1]
					sum public function<p point -> number> = [p.x + p.y]
					`,
			},
			expected: 9,
		},
		"record_default_from_module_not_imported": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					a.getX({y = 1})
					`,
				"a.tarn": `
					b = use "./b.tarn"
					getX public function<p b.point -> number> = [p.x]
					`,
				"b.tarn": `point public record = [x public number = 7 y public number = 1]`,
			},
			expected: 7,
		},
		"nested_record_default": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					box record = [p g.point]
					b box
					b.p.x
					`,
				"g.tarn": `point public record = [x public number = 7]`,
			},
			expected: 7,
		},
		"embed_qualified_record": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					point3 record = [
						embed g.point
						z number = 1
					]
					v point3
					v.x + v.z
					`,
				"g.tarn": `point public record = [x public number = 7]`,
			},
			expected: 8,
		},
		"match_qualified_type_arm": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					v g.point or number = 5
					match v [
						p g.point p.x
						n number n
					]
					`,
				"g.tarn": `point public record = [x public number = 7]`,
			},
			expected: 5,
		},
		"function_type_with_qualified_type": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					getX function<p g.point -> number> = [p.x]
					getX({x = 3})
					`,
				"g.tarn": `point public record = [x public number = 7]`,
			},
			expected: 3,
		},
		"with_on_module_record": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					p = g.origin with {x = 4}
					p.x + g.origin.x
					`,
				"g.tarn": `
					point public record = [x public number = 7]
					origin public point = {x = 1}
					`,
			},
			expected: 5,
		},
		"pipe_into_module_function": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					4:g.double()
					`,
				"g.tarn": `double public function<n number -> number> = [n * 2]`,
			},
			expected: 8,
		},
		"module_function_value": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					f function<n number -> number> = g.double
					f(5)
					`,
				"g.tarn": `double public function<n number -> number> = [n * 2]`,
			},
			expected: 10,
		},
		"module_member_in_nested_function": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					outer function<-> number> = [
						inner function<-> number> = [g.double(g.three)]
						inner()
					]
					outer()
					`,
				"g.tarn": `
					three public number = 3
					double public function<n number -> number> = [n * 2]
					`,
			},
			expected: 6,
		},
		"tail_call_module_function": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					f function<n number -> number> = [g.double(n)]
					f(6)
					`,
				"g.tarn": `double public function<n number -> number> = [n * 2]`,
			},
			expected: 12,
		},
		"dependencies_initialised_first": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					a.value
					`,
				"a.tarn": `
					b = use "./b.tarn"
					value public number = b.start * 2
					`,
				"b.tarn": `start public number = 3`,
			},
			expected: 6,
		},
		"module_path_without_dot": {
			files: map[string]string{
				"main.tarn": `
					a = use "lib/a.tarn"
					a.x
					`,
				"lib/a.tarn": `x public number = 4`,
			},
			expected: 4,
		},
		"module_uses_sibling_file": {
			files: map[string]string{
				"main.tarn": `
					a = use "./lib/a.tarn"
					a.x
					`,
				"lib/a.tarn": `
					b = use "./b.tarn"
					x public number = b.y + 1
					`,
				"lib/b.tarn": `y public number = 2`,
			},
			expected: 3,
		},
		"two_modules_same_private_names": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					b = use "./b.tarn"
					a.get() + b.get()
					`,
				"a.tarn": `
					base number = 1
					get public function<-> number> = [base]
					`,
				"b.tarn": `
					base number = 20
					get public function<-> number> = [base]
					`,
			},
			expected: 21,
		},
		"record_type_shared_across_modules": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					b = use "./b.tarn"
					b.getX(a.origin)
					`,
				"a.tarn": `
					point public record = [x public number = 7]
					origin public point = {x = 6}
					`,
				"b.tarn": `
					a = use "./a.tarn"
					getX public function<p a.point -> number> = [p.x]
					`,
			},
			expected: 6,
		},
		"two_modules_same_names": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					b = use "./b.tarn"
					a.x + b.x
					`,
				"a.tarn": `x public number = 1`,
				"b.tarn": `x public number = 2`,
			},
			expected: 3,
		},
		"module_imported_by_two_modules": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					b = use "./b.tarn"
					a.x + b.x
					`,
				"a.tarn": `
					c = use "./c.tarn"
					x public number = c.x
					`,
				"b.tarn": `
					c = use "./c.tarn"
					x public number = c.x * 2
					`,
				"c.tarn": `x public number = 3`,
			},
			expected: 9,
		},
		"unused_use": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					1
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: 1,
		},
		"module_destructure": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.sum
					`,
				"g.tarn": `
					a, b = (1, 2)
					sum public number = a + b
					`,
			},
			expected: 3,
		},
		"module_errors_do_not_collide": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					b = use "./b.tarn"
					match [
						a.err == b.err 1
						_ 0
					]
					`,
				"a.tarn": `err public error = "same"`,
				"b.tarn": `err public error = "same"`,
			},
			expected: 0,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			actual, err := execute(fileSystem(tc.files), "main.tarn", nil, io.Discard, io.Discard)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_Execute_Methods(t *testing.T) {
	testCases := map[string]struct {
		files    map[string]string
		expected int
	}{
		"receiver_and_args": {
			files: map[string]string{
				"main.tarn": `
					box record = [
						value number
					]
					add method<b box, n number -> number> = [b.value + n]
					b box = {value = 7}
					b::add(5)
					`,
			},
			expected: 12,
		},
		"destructure_update_with_error_propagate": {
			files: map[string]string{
				"main.tarn": `
					errBad error = "bad"
					box record = [
						value number
					]
					add method<b mutable box, n number -> tuple<box, number> or error> = [
						match n < 0 [
							true errBad
							false (b with {value = b.value + n}, b.value + n)
						]
					]
					b mutable box = {value = 1}
					b, v = b::add(4)?
					b, v2 = b::add(5)?
					match (b.value == 10) and (v == 5) and (v2 == 10) [
						true 1
						false 0
					]
					`,
			},
			expected: 1,
		},
		"receiver_evaluated_once": {
			files: map[string]string{
				"main.tarn": `
					box record = [
						value number
					]
					getValue method<b box -> number> = [b.value]
					count mutable = 0
					make function<-> box> = [
						count = count + 1
						{value = count}
					]
					value = make()::getValue()
					match (count == 1) and (value == 1) [
						true 0
						false 1
					]
					`,
			},
			expected: 0,
		},
		"public_method_from_module": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.make(2)::add(3)
					`,
				"g.tarn": `
					box public record = [value public number]
					add public method<b box, n number -> number> = [b.value + n]
					make public function<v number -> box> = [{value = v}]
					`,
			},
			expected: 5,
		},
		"generic_method_args": {
			files: map[string]string{
				"main.tarn": `
					box record = [value number]
					pair method<b box, x *T -> tuple<box, *T>> = [(b, x)]
					b box = {value = 41}
					r, v = b::pair(1)
					r.value + v
					`,
			},
			expected: 42,
		},
		"generic_method_repeated_type_var": {
			files: map[string]string{
				"main.tarn": `
					box record = [value number]
					equal method<b box, expected *T, actual *T -> bool> = [expected == actual]
					b box = {value = 1}
					match b::equal("a", "a") [
						true 7
						false 0
					]
					`,
			},
			expected: 7,
		},
		"public_generic_method_from_module": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					r, v = g.make(1)::pair("hi")
					r.value + length(v)
					`,
				"g.tarn": `
					box public record = [value public number]
					pair public method<b box, x *T -> tuple<box, *T>> = [(b, x)]
					make public function<v number -> box> = [{value = v}]
					`,
			},
			expected: 3,
		},
		"private_method_used_inside_module": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.run()
					`,
				"g.tarn": `
					box record = [value number]
					add method<b box -> number> = [b.value]
					run public function<-> number> = [
						b box = {value = 4}
						b::add()
					]
					`,
			},
			expected: 4,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			actual, err := execute(fileSystem(tc.files), "main.tarn", nil, io.Discard, io.Discard)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_Execute_Error(t *testing.T) {
	testCases := map[string]struct {
		files    map[string]string
		expected error
		contains string
	}{
		"method_on_non_record": {
			files: map[string]string{
				"main.tarn": `
					x = 1
					x::f()
					0
					`,
			},
			expected: shared.ErrNotRecord,
		},
		"method_missing": {
			files: map[string]string{
				"main.tarn": `
					r record = [x number]
					v r = {x = 1}
					v::missing()
					0
					`,
			},
			expected: shared.ErrRecordNoMethod,
		},
		"method_on_field_name": {
			files: map[string]string{
				"main.tarn": `
					r record = [x number]
					v r = {x = 1}
					v::x()
					0
					`,
			},
			expected: shared.ErrRecordNoMethod,
		},
		"method_receiver_not_record": {
			files: map[string]string{
				"main.tarn": `
					f method<x number -> number> = [x]
					0
					`,
			},
			expected: shared.ErrMethodReceiverNotRecord,
		},
		"generic_method_type_mismatch": {
			files: map[string]string{
				"main.tarn": `
					box record = [value number]
					equal method<b box, expected *T, actual *T -> bool> = [expected == actual]
					b box = {value = 1}
					b::equal("a", 1)
					0
					`,
			},
			expected: shared.ErrTypeMismatch,
		},
		"method_generic": {
			files: map[string]string{
				"main.tarn": `
					f method<x *T -> *T> = [x]
					0
					`,
			},
			expected: shared.ErrGenericMethod,
		},
		"method_duplicate": {
			files: map[string]string{
				"main.tarn": `
					r record = [x number]
					f method<v r -> number> = [1]
					f method<v r -> number> = [2]
					0
					`,
			},
			expected: shared.ErrMethodDuplicate,
		},
		"method_field_conflict": {
			files: map[string]string{
				"main.tarn": `
					r record = [x number]
					x method<v r -> number> = [1]
					0
					`,
			},
			expected: shared.ErrMethodFieldConflict,
		},
		"method_private": {
			files: map[string]string{
				"main.tarn": "g = use \"./g.tarn\"\nb g.box = {value = 1}\nb::hidden()\n0",
				"g.tarn": `
					box public record = [value public number]
					hidden method<b box -> number> = [b.value]
					`,
			},
			expected: shared.ErrMethodNotPublic,
		},
		"method_mutable": {
			files: map[string]string{
				"main.tarn": `
					r record = [x number]
					f mutable method<v r -> number> = [1]
					0
					`,
			},
			expected: shared.ErrMethodMutable,
		},
		"operator_kind_mismatch": {
			files: map[string]string{
				"main.tarn": `
					"a" < "b"
					0
					`,
			},
			expected: shared.ErrOperatorKindMismatch,
			contains: "main.tarn:2:10: operator kind mismatch: < got string and string, expects number and number",
		},
		"private_enum_case": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.colors.red
					0
					`,
				"g.tarn": `colors enum = [ red green ]`,
			},
			expected: shared.ErrModuleMemberNotPublic,
		},
		"private_enum_type": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					c g.colors
					0
					`,
				"g.tarn": `colors enum = [ red green ]`,
			},
			expected: shared.ErrModuleMemberNotPublic,
		},
		"private_member": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.secret
					`,
				"g.tarn": `secret number = 1`,
			},
			expected: shared.ErrModuleMemberNotPublic,
			contains: "main.tarn:3:7: ",
		},
		"private_function": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.double(1)
					`,
				"g.tarn": `double function<n number -> number> = [n * 2]`,
			},
			expected: shared.ErrModuleMemberNotPublic,
		},
		"private_type": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					p g.point
					1
					`,
				"g.tarn": `point record = [x number]`,
			},
			expected: shared.ErrModuleMemberNotPublic,
		},
		"missing_member": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.missing
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrModuleMemberNotFound,
		},
		"type_as_member_value": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					x = g.point
					1
					`,
				"g.tarn": `point public record = [x number]`,
			},
			expected: shared.ErrModuleMemberNotFound,
		},
		"missing_type": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					p g.missing
					1
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrUnknownType,
		},
		"value_as_type": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					p g.x
					1
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrUnknownType,
		},
		"qualified_type_params": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					p g.point<number>
					1
					`,
				"g.tarn": `point public record = [x number]`,
			},
			expected: shared.ErrInvalidTypeParams,
		},
		"module_as_value": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					x = g
					1
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrModuleNotValue,
		},
		"assign_module_member": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.x = 2
					1
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrInvalidAssignment,
		},
		"assign_module_member_index": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.l.(0) = 2
					1
					`,
				"g.tarn": `l public = {1}`,
			},
			expected: shared.ErrInvalidAssignment,
		},
		"redeclare_import_label": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g = 1
					g
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"import_label_as_param": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					f function<g number -> number> = [g]
					f(1)
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"import_label_as_record": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g record = [x number]
					1
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"duplicate_import_label": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g = use "./h.tarn"
					1
					`,
				"g.tarn": `x public number = 1`,
				"h.tarn": `x public number = 1`,
			},
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"import_label_builtin": {
			files: map[string]string{
				"main.tarn": `
					length = use "./g.tarn"
					1
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrBuiltinReserved,
		},
		"use_after_statement": {
			files: map[string]string{
				"main.tarn": `
					x = 1
					g = use "./g.tarn"
					x
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrUseNotTopOfFile,
		},
		"use_after_statement_in_module": {
			files: map[string]string{
				"main.tarn": `
					m = use "./m.tarn"
					1
					`,
				"m.tarn": `
					x number = 1
					g = use "./g.tarn"
					`,
				"g.tarn": `x public number = 1`,
			},
			expected: shared.ErrUseNotTopOfFile,
		},
		"module_cannot_see_entry": {
			files: map[string]string{
				"main.tarn": `
					m = use "./m.tarn"
					1
					`,
				"m.tarn": `y public number = x`,
			},
			expected: shared.ErrVariableNotDefined,
		},
		"module_cannot_see_other_module": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					b = use "./b.tarn"
					1
					`,
				"a.tarn": `x number = 1`,
				"b.tarn": `y public number = x`,
			},
			expected: shared.ErrVariableNotDefined,
		},
		"module_expression_statement": {
			files: map[string]string{
				"main.tarn": `
					m = use "./m.tarn"
					1
					`,
				"m.tarn": `1 + 2`,
			},
			expected: shared.ErrModuleBodyNotDeclaration,
			contains: "m.tarn:1:3: ",
		},
		"module_call_statement": {
			files: map[string]string{
				"main.tarn": `
					m = use "./m.tarn"
					1
					`,
				"m.tarn": `
					f function<-> number> = [1]
					f()
					`,
			},
			expected: shared.ErrModuleBodyNotDeclaration,
		},
		"module_reassignment": {
			files: map[string]string{
				"main.tarn": `
					m = use "./m.tarn"
					1
					`,
				"m.tarn": `
					x mutable = 1
					x = 2
					`,
			},
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"module_destructure_reassignment": {
			files: map[string]string{
				"main.tarn": `
					m = use "./m.tarn"
					1
					`,
				"m.tarn": `
					a mutable = 1
					a, b = (2, 3)
					`,
			},
			expected: shared.ErrLabelAlreadyDeclared,
		},
		"public_mutable_in_module": {
			files: map[string]string{
				"main.tarn": `
					m = use "./m.tarn"
					1
					`,
				"m.tarn": `x public mutable number = 1`,
			},
			expected: shared.ErrPublicMutable,
		},
		"public_in_module_function": {
			files: map[string]string{
				"main.tarn": `
					m = use "./m.tarn"
					1
					`,
				"m.tarn": `f function<-> number> = [x public = 1; x]`,
			},
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"public_in_entry": {
			files: map[string]string{
				"main.tarn": `
					x public = 1
					x
					`,
			},
			expected: shared.ErrPublicNotModuleTopLevel,
		},
		"extern_not_linked": {
			files: map[string]string{
				"main.tarn": `
					m = use "./m.tarn"
					1
					`,
				"m.tarn": `missing function<s string -> number> = extern "io.missing"`,
			},
			expected: shared.ErrExternNotFound,
		},
		"import_cycle": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					1
					`,
				"a.tarn": `b = use "./b.tarn"`,
				"b.tarn": `a = use "./a.tarn"`,
			},
			expected: shared.ErrImportCycle,
		},
		"entry_only_uses": {
			files: map[string]string{
				"main.tarn": `g = use "./g.tarn"`,
				"g.tarn":    `x public number = 1`,
			},
			expected: shared.ErrEmptyBlock,
		},
		"result_not_number": {
			files:    map[string]string{"main.tarn": `"hello"`},
			expected: shared.ErrEntryResultNotNumber,
		},
		"exit_code_negative": {
			files:    map[string]string{"main.tarn": `0 - 1`},
			expected: shared.ErrInvalidExitCode,
			contains: "-1",
		},
		"exit_code_too_big": {
			files:    map[string]string{"main.tarn": `256`},
			expected: shared.ErrInvalidExitCode,
		},
		"exit_code_not_whole": {
			files:    map[string]string{"main.tarn": `1.5`},
			expected: shared.ErrInvalidExitCode,
		},
		"exit_code_nan": {
			files:    map[string]string{"main.tarn": `0 / 0`},
			expected: shared.ErrInvalidExitCode,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := execute(fileSystem(tc.files), "main.tarn", nil, io.Discard, io.Discard)
			require.ErrorIs(t, err, tc.expected)
			assert.ErrorContains(t, err, tc.contains)
		})
	}
}

func Test_Execute_Panic(t *testing.T) {
	fsys := fileSystem(map[string]string{
		"main.tarn": `
			g = use "./g.tarn"
			g.fail()
			`,
		"g.tarn": `fail public function<-> number> = [panic("boom")]`,
	})

	_, err := execute(fsys, "main.tarn", nil, io.Discard, io.Discard)
	assert.Equal(t, shared.ProgramPanic{Message: "boom"}, err)
}

func Test_Execute_PropagatePanic(t *testing.T) {
	fsys := fileSystem(map[string]string{
		"main.tarn": `
			g = use "./g.tarn"
			stop function<-> number> = [panic("entry")]
			stop()
			`,
		"g.tarn": `
			errBad error = "bad"
			fail function<-> number or error> = [errBad.."cfg"]
			config public number = fail()?
			`,
	})

	_, err := execute(fsys, "main.tarn", nil, io.Discard, io.Discard)
	assert.Equal(t, shared.ProgramPanic{Message: "bad: cfg"}, err)
}

func Test_RunCommand(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "app"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "app", "main.tarn"), []byte("lib = use \"../lib.tarn\"\nlib.code\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "lib.tarn"), []byte("code public number = 42\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "panic.tarn"), []byte("panic(\"boom\")\n1\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "bad.tarn"), []byte("\"text\"\n"), 0o644))

	testCases := map[string]struct {
		args     []string
		expected int
		stderr   string
	}{
		"exit_code": {
			args:     []string{"run", filepath.Join(folder, "app", "main.tarn")},
			expected: 42,
		},
		"panic": {
			args:     []string{"run", filepath.Join(folder, "panic.tarn")},
			expected: 1,
			stderr:   "panic: boom\n",
		},
		"error": {
			args:     []string{"run", filepath.Join(folder, "bad.tarn")},
			expected: 1,
			stderr:   "error: " + shared.ErrEntryResultNotNumber.Error() + "\n",
		},
		"no_args": {
			args:     []string{},
			expected: 2,
			stderr:   usage + "\n",
		},
		"unknown_command": {
			args:     []string{"compile", "main.tarn"},
			expected: 2,
			stderr:   usage + "\n",
		},
		"missing_file": {
			args:     []string{"run"},
			expected: 2,
			stderr:   usage + "\n",
		},
		"build_missing_output": {
			args:     []string{"build", "main.tarn"},
			expected: 2,
			stderr:   usage + "\n",
		},
		"build_wrong_flag": {
			args:     []string{"build", "main.tarn", "-x", "out"},
			expected: 2,
			stderr:   usage + "\n",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			var stderr bytes.Buffer
			actual := runCommand(tc.args, io.Discard, &stderr)
			assert.Equal(t, tc.expected, actual)
			assert.Equal(t, tc.stderr, stderr.String())
		})
	}
}

func Test_RunCommand_RelativePath(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "main.tarn"), []byte("5\n"), 0o644))
	t.Chdir(folder)

	var stderr bytes.Buffer
	assert.Equal(t, 5, runCommand([]string{"run", "main.tarn"}, io.Discard, &stderr))
	assert.Empty(t, stderr.String())
}

func Test_RunCommand_BuildToolsMissing(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "main.tarn"), []byte("5\n"), 0o644))
	t.Setenv("PATH", "")

	var stderr bytes.Buffer
	assert.Equal(t, 1, runCommand([]string{"build", filepath.Join(folder, "main.tarn"), "-o", filepath.Join(folder, "main")}, io.Discard, &stderr))
	assert.Equal(t, "error: "+shared.ErrQBENotFound.Error()+"\n", stderr.String())
}

func Test_RunCommand_BuildCompileError(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "main.tarn"), []byte("\"hello\"\n"), 0o644))

	var stderr bytes.Buffer
	assert.Equal(t, 1, runCommand([]string{"build", filepath.Join(folder, "main.tarn"), "-o", filepath.Join(folder, "main")}, io.Discard, &stderr))
	assert.Equal(t, "error: "+shared.ErrEntryResultNotNumber.Error()+"\n", stderr.String())
}

func Test_RunCommand_Build(t *testing.T) {
	if _, err := exec.LookPath("qbe"); err != nil {
		t.Skip("qbe not on PATH")
	}
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("cc not on PATH")
	}

	folder := t.TempDir()
	sysSource, err := os.ReadFile(filepath.Join("..", "..", "..", "core", "sys.tarn"))
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "core"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "app"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "core", "sys.tarn"), sysSource, 0o644))
	source := "sys = use \"../core/sys.tarn\"\nsys.println(\"hello\")\n7\n"
	require.NoError(t, os.WriteFile(filepath.Join(folder, "app", "main.tarn"), []byte(source), 0o644))
	binaryPath := filepath.Join(folder, "main")

	var stderr bytes.Buffer
	require.Equal(t, 0, runCommand([]string{"build", filepath.Join(folder, "app", "main.tarn"), "-o", binaryPath}, io.Discard, &stderr), stderr.String())

	var stdout bytes.Buffer
	command := exec.Command(binaryPath)
	command.Stdout = &stdout
	err = command.Run()
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 7, exitErr.ExitCode())
	assert.Equal(t, "hello\n", stdout.String())
}

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) {
	return 0, errors.New("disk full")
}

func coreFileSystem(t *testing.T, entrySource string) fstest.MapFS {
	sysSource, err := os.ReadFile(filepath.Join("..", "..", "..", "core", "sys.tarn"))
	require.NoError(t, err)

	mathSource, err := os.ReadFile(filepath.Join("..", "..", "..", "core", "math.tarn"))
	require.NoError(t, err)

	listsSource, err := os.ReadFile(filepath.Join("..", "..", "..", "core", "lists.tarn"))
	require.NoError(t, err)

	stringsSource, err := os.ReadFile(filepath.Join("..", "..", "..", "core", "strings.tarn"))
	require.NoError(t, err)

	mapsSource, err := os.ReadFile(filepath.Join("..", "..", "..", "core", "maps.tarn"))
	require.NoError(t, err)

	fileSource, err := os.ReadFile(filepath.Join("..", "..", "..", "core", "file.tarn"))
	require.NoError(t, err)

	envSource, err := os.ReadFile(filepath.Join("..", "..", "..", "core", "env.tarn"))
	require.NoError(t, err)

	return fileSystem(map[string]string{
		"app/main.tarn":     entrySource,
		"core/sys.tarn":     string(sysSource),
		"core/math.tarn":    string(mathSource),
		"core/lists.tarn":   string(listsSource),
		"core/strings.tarn": string(stringsSource),
		"core/maps.tarn":    string(mapsSource),
		"core/file.tarn":    string(fileSource),
		"core/env.tarn":     string(envSource),
	})
}

func Test_Execute_Math(t *testing.T) {
	testCases := map[string]struct {
		expression string
		stdout     string
	}{
		"floor_positive":      {expression: "math.floor(2.7)", stdout: "2\n"},
		"floor_negative":      {expression: "math.floor(-2.3)", stdout: "-3\n"},
		"floor_integer":       {expression: "math.floor(4)", stdout: "4\n"},
		"ceil_positive":       {expression: "math.ceil(2.1)", stdout: "3\n"},
		"ceil_negative":       {expression: "math.ceil(-2.7)", stdout: "-2\n"},
		"ceil_integer":        {expression: "math.ceil(4)", stdout: "4\n"},
		"round_down":          {expression: "math.round(2.4)", stdout: "2\n"},
		"round_half_up":       {expression: "math.round(2.5)", stdout: "3\n"},
		"round_negative_half": {expression: "math.round(-2.5)", stdout: "-3\n"},
		"round_negative_down": {expression: "math.round(-2.4)", stdout: "-2\n"},
		"round_below_half":    {expression: "math.round(0.49999999999999994)", stdout: "0\n"},
		"sqrt_perfect_square": {expression: "math.sqrt(16)", stdout: "4\n"},
		"sqrt_irrational":     {expression: "math.sqrt(2)", stdout: "1.4142135623730951\n"},
		"sqrt_zero":           {expression: "math.sqrt(0)", stdout: "0\n"},
		"sqrt_negative_zero":  {expression: "math.sqrt(0 * -1)", stdout: "-0\n"},
		"sqrt_negative":       {expression: "math.sqrt(-4)", stdout: "nan\n"},
		"sqrt_negative_inf":   {expression: "math.sqrt(-1 / 0)", stdout: "nan\n"},
		"sqrt_inf":            {expression: "math.sqrt(1 / 0)", stdout: "inf\n"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			source := "sys = use \"../core/sys.tarn\"\nmath = use \"../core/math.tarn\"\ntostring(" + tc.expression + "):sys.println()\n0\n"
			var stdout bytes.Buffer
			actual, err := execute(coreFileSystem(t, source), "app/main.tarn", nil, &stdout, io.Discard)
			require.NoError(t, err)
			assert.Equal(t, 0, actual)
			assert.Equal(t, tc.stdout, stdout.String())
		})
	}
}

func Test_Execute_Lists(t *testing.T) {
	testCases := map[string]struct {
		expression string
		stdout     string
	}{
		"delete_first":    {expression: "lists.delete({10, 20, 30}, 0)", stdout: "{20, 30}\n"},
		"delete_middle":   {expression: "lists.delete({10, 20, 30}, 1)", stdout: "{10, 30}\n"},
		"delete_last":     {expression: "lists.delete({10, 20, 30}, 2)", stdout: "{10, 20}\n"},
		"delete_only":     {expression: "lists.delete({10}, 0)", stdout: "{}\n"},
		"delete_negative": {expression: "lists.delete({10, 20}, -1)", stdout: "index out of range\n"},
		"delete_past_end": {expression: "lists.delete({10, 20}, 2)", stdout: "index out of range\n"},
		"delete_strings":  {expression: "lists.delete({\"a\", \"b\"}, 0)", stdout: "{\"b\"}\n"},
		"insert_first":    {expression: "lists.insert({10, 20}, 0, 5)", stdout: "{5, 10, 20}\n"},
		"insert_middle":   {expression: "lists.insert({10, 20}, 1, 15)", stdout: "{10, 15, 20}\n"},
		"insert_end":      {expression: "lists.insert({10, 20}, 2, 25)", stdout: "{10, 20, 25}\n"},
		"insert_negative": {expression: "lists.insert({10, 20}, -1, 5)", stdout: "index out of range\n"},
		"insert_past_end": {expression: "lists.insert({10, 20}, 3, 5)", stdout: "index out of range\n"},
		"insert_strings":  {expression: "lists.insert({\"a\"}, 1, \"b\")", stdout: "{\"a\", \"b\"}\n"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			source := "sys = use \"../core/sys.tarn\"\nlists = use \"../core/lists.tarn\"\ntostring(" + tc.expression + "):sys.println()\n0\n"
			var stdout bytes.Buffer
			actual, err := execute(coreFileSystem(t, source), "app/main.tarn", nil, &stdout, io.Discard)
			require.NoError(t, err)
			assert.Equal(t, 0, actual)
			assert.Equal(t, tc.stdout, stdout.String())
		})
	}
}

func Test_Execute_Maps(t *testing.T) {
	testCases := map[string]struct {
		expression string
		stdout     string
	}{
		"delete_present":     {expression: "maps.delete({\"a\" = 1, \"b\" = 2, \"c\" = 3}, \"b\")", stdout: "{\"a\" = 1, \"c\" = 3}\n"},
		"delete_missing":     {expression: "maps.delete({\"a\" = 1}, \"z\")", stdout: "{\"a\" = 1}\n"},
		"delete_only":        {expression: "maps.delete({\"a\" = 1}, \"a\")", stdout: "{}\n"},
		"delete_number_keys": {expression: "maps.delete({1 = \"x\", 2 = \"y\"}, 1)", stdout: "{2 = \"y\"}\n"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			source := "sys = use \"../core/sys.tarn\"\nmaps = use \"../core/maps.tarn\"\ntostring(" + tc.expression + "):sys.println()\n0\n"
			var stdout bytes.Buffer
			actual, err := execute(coreFileSystem(t, source), "app/main.tarn", nil, &stdout, io.Discard)
			require.NoError(t, err)
			assert.Equal(t, 0, actual)
			assert.Equal(t, tc.stdout, stdout.String())
		})
	}
}

func Test_Execute_Strings(t *testing.T) {
	testCases := map[string]struct {
		expression string
		stdout     string
	}{
		"find_present":       {expression: "strings.find(\"hello\", \"ll\")", stdout: "2\n"},
		"find_missing":       {expression: "strings.find(\"hello\", \"z\")", stdout: "none\n"},
		"split_basic":        {expression: "strings.split(\"a,b,c\", \",\")", stdout: "{\"a\", \"b\", \"c\"}\n"},
		"split_empty_pieces": {expression: "strings.split(\",a,,b,\", \",\")", stdout: "{\"\", \"a\", \"\", \"b\", \"\"}\n"},
		"split_multi_char":   {expression: "strings.split(\"a::b\", \"::\")", stdout: "{\"a\", \"b\"}\n"},
		"split_no_separator": {expression: "strings.split(\"abc\", \",\")", stdout: "{\"abc\"}\n"},
		"split_code_points":  {expression: "strings.split(\"é👍\", \"\")", stdout: "{\"é\", \"👍\"}\n"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			source := "sys = use \"../core/sys.tarn\"\nstrings = use \"../core/strings.tarn\"\ntostring(" + tc.expression + "):sys.println()\n0\n"
			var stdout bytes.Buffer
			actual, err := execute(coreFileSystem(t, source), "app/main.tarn", nil, &stdout, io.Discard)
			require.NoError(t, err)
			assert.Equal(t, 0, actual)
			assert.Equal(t, tc.stdout, stdout.String())
		})
	}
}

func Test_Execute_File(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	source := strings.ReplaceAll(`
		sys = use "../core/sys.tarn"
		file = use "../core/file.tarn"
		writeAndRead function<path string -> string or error> = [
			file.write(path, "hello")?
			file.append(path, " world")?
			file.read(path)?
		]
		match writeAndRead("PATH") [
			s string sys.println(s)
			e error panic(e)
		]
		0
	`, "PATH", path)

	var stdout bytes.Buffer
	actual, err := execute(coreFileSystem(t, source), "app/main.tarn", nil, &stdout, io.Discard)
	require.NoError(t, err)
	assert.Equal(t, 0, actual)
	assert.Equal(t, "hello world\n", stdout.String())

	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "hello world", string(contents))
}

func Test_Execute_Stdout(t *testing.T) {
	testCases := map[string]struct {
		source   string
		expected int
		stdout   string
	}{
		"println": {
			source:   "sys = use \"../core/sys.tarn\"\nsys.println(\"hello world\")\n0\n",
			expected: 0,
			stdout:   "hello world\n",
		},
		"print_has_no_newline": {
			source:   "sys = use \"../core/sys.tarn\"\nsys.print(\"a\")\nsys.print(\"b\")\n0\n",
			expected: 0,
			stdout:   "ab",
		},
		"prints_in_order": {
			source:   "sys = use \"../core/sys.tarn\"\nsys.println(\"one\")\nsys.print(\"two\")\nsys.println(\"three\")\n0\n",
			expected: 0,
			stdout:   "one\ntwothree\n",
		},
		"println_returns_printed": {
			source:   "sys = use \"../core/sys.tarn\"\n\"x\":sys.println():length()\n",
			expected: 2,
			stdout:   "x\n",
		},
		"print_returns_input": {
			source:   "sys = use \"../core/sys.tarn\"\n\"abc\":sys.print():length()\n",
			expected: 3,
			stdout:   "abc",
		},
		"tostring_number": {
			source:   "sys = use \"../core/sys.tarn\"\ntostring(5):sys.println()\n0\n",
			expected: 0,
			stdout:   "5\n",
		},
		"println_in_routine": {
			source:   "sys = use \"../core/sys.tarn\"\nsys.println(\"before\")\nh = spawn sys.println(\"inside\")\nwait(h)\nsys.println(\"after\")\n0\n",
			expected: 0,
			stdout:   "before\ninside\nafter\n",
		},
		"entry_declares_io_write": {
			source:   "write function<fd number, data string -> number or error> = extern \"io.write\"\nmatch write(1, \"hi\") [\n\tn number n\n\te error 9\n]\n",
			expected: 2,
			stdout:   "hi",
		},
		"entry_matches_write_failed": {
			source:   "errWriteFailed error = extern \"io.write_failed\"\nwrite function<fd number, data string -> number or error> = extern \"io.write\"\nmatch write(7, \"hi\") [\n\tn number 1\n\te error match [\n\t\te == errWriteFailed 3\n\t\t_ 4\n\t]\n]\n",
			expected: 3,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			var stdout bytes.Buffer
			actual, err := execute(coreFileSystem(t, tc.source), "app/main.tarn", nil, &stdout, io.Discard)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
			assert.Equal(t, tc.stdout, stdout.String())
		})
	}
}

func Test_Execute_StdoutFails(t *testing.T) {
	fsys := coreFileSystem(t, "sys = use \"../core/sys.tarn\"\nsys.println(\"hello\")\n0\n")

	_, err := execute(fsys, "app/main.tarn", nil, failingWriter{}, io.Discard)
	assert.Equal(t, shared.ProgramPanic{Message: "failed to write: disk full"}, err)
}

func Test_Execute_Env(t *testing.T) {
	t.Setenv("TARN_TEST_SET", "value")
	require.NoError(t, os.Unsetenv("TARN_TEST_UNSET"))

	testCases := map[string]struct {
		expression string
		args       []string
		stdout     string
	}{
		"args_none":     {expression: "env.args()", stdout: "{}\n"},
		"args_multiple": {expression: "env.args()", args: []string{"a", "b c"}, stdout: "{\"a\", \"b c\"}\n"},
		"get_set":       {expression: "env.get(\"TARN_TEST_SET\")", stdout: "value\n"},
		"get_unset":     {expression: "env.get(\"TARN_TEST_UNSET\")", stdout: "none\n"},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			source := "sys = use \"../core/sys.tarn\"\nenv = use \"../core/env.tarn\"\ntostring(" + tc.expression + "):sys.println()\n0\n"

			var stdout bytes.Buffer
			actual, err := execute(coreFileSystem(t, source), "app/main.tarn", tc.args, &stdout, io.Discard)
			require.NoError(t, err)
			assert.Equal(t, 0, actual)
			assert.Equal(t, tc.stdout, stdout.String())
		})
	}
}

func Test_RunCommand_Args(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "app"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "core"), 0o755))
	for _, module := range []string{"sys", "env"} {
		source, err := os.ReadFile(filepath.Join("..", "..", "..", "core", module+".tarn"))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(folder, "core", module+".tarn"), source, 0o644))
	}
	require.NoError(t, os.WriteFile(filepath.Join(folder, "app", "main.tarn"), []byte("sys = use \"../core/sys.tarn\"\nenv = use \"../core/env.tarn\"\ntostring(env.args()):sys.println()\n0\n"), 0o644))

	var stdout, stderr bytes.Buffer
	assert.Equal(t, 0, runCommand([]string{"run", filepath.Join(folder, "app", "main.tarn"), "a", "b c"}, &stdout, &stderr))
	assert.Equal(t, "{\"a\", \"b c\"}\n", stdout.String())
	assert.Empty(t, stderr.String())
}

func Test_RunCommand_Stdout(t *testing.T) {
	folder := t.TempDir()
	sysSource, err := os.ReadFile(filepath.Join("..", "..", "..", "core", "sys.tarn"))
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "app"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "core"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "core", "sys.tarn"), sysSource, 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "app", "main.tarn"), []byte("sys = use \"../core/sys.tarn\"\nsys.println(\"hello\")\n0\n"), 0o644))

	var stdout, stderr bytes.Buffer
	assert.Equal(t, 0, runCommand([]string{"run", filepath.Join(folder, "app", "main.tarn")}, &stdout, &stderr))
	assert.Equal(t, "hello\n", stdout.String())
	assert.Empty(t, stderr.String())
}

// userModule declares a record with one public and one private field.
const userModule = `
	user public record = [
		name public string
		hash string
	]

	make public function<name string, hash string -> user> = [
		{name = name, hash = hash}
	]

	reveal public function<u user -> string> = [u.hash]
	`

func Test_Execute_RecordFields(t *testing.T) {
	testCases := map[string]struct {
		files    map[string]string
		expected int
	}{
		"public_field_read": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					length(g.make("ann", "abc").name)
					`,
				"g.tarn": userModule,
			},
			expected: 3,
		},
		"public_field_assign_and_with": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					u mutable = g.make("ann", "abc")
					u.name = "bo"
					v = u with {name = "carol"}
					match [
						(u.name == "bo") and ((v.name == "carol") and (g.reveal(v) == "abc")) 1
						_ 0
					]
					`,
				"g.tarn": userModule,
			},
			expected: 1,
		},
		"literal_outside_module_uses_private_default": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					u g.user = {name = "cat"}
					match [
						(u.name == "cat") and (g.reveal(u) == "secret") 1
						_ 0
					]
					`,
				"g.tarn": `
					user public record = [
						name public string
						hash string = "secret"
					]
					reveal public function<u user -> string> = [u.hash]
					`,
			},
			expected: 1,
		},
		"declaration_outside_module_uses_private_zero_value": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					u g.user
					length(g.reveal(u))
					`,
				"g.tarn": userModule,
			},
			expected: 0,
		},
		"equality_and_tostring_include_private_fields": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					a = g.make("ann", "x")
					b = g.make("ann", "y")
					match [
						(a != b) and (tostring(a) == "user{name=\"ann\", hash=\"x\"}") 1
						_ 0
					]
					`,
				"g.tarn": userModule,
			},
			expected: 1,
		},
		"private_field_in_nested_function_of_owner": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.outer()
					`,
				"g.tarn": `
					point record = [x number = 4]
					outer public function<-> number> = [
						inner function<-> number> = [
							p mutable point
							p.x = p.x + 1
							p.x
						]
						inner()
					]
					`,
			},
			expected: 5,
		},
		"generic_checks_access_as_its_own_module": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.count({1, 2, 3})
					`,
				"g.tarn": `
					box record = [size number]
					count public function<xs list<*T> -> number> = [
						b box = {size = length(xs)}
						b.size
					]
					`,
			},
			expected: 3,
		},
		"private_recursive_record": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.build().value
					`,
				"g.tarn": `
					node public record = [
						value public number
						children list<node>
					]
					build public function<-> node> = [
						leaf node = {value = 1}
						root node = {value = 2, children = {leaf}}
						root
					]
					`,
			},
			expected: 2,
		},
		"same_named_records_form_a_union": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					b = use "./b.tarn"
					v a.point or b.point = b.origin
					match v [
						p a.point 1
						q b.point q.x
					]
					`,
				"a.tarn": `
					point public record = [x public number]
					`,
				"b.tarn": `
					point public record = [x public number]
					origin public point = {x = 2}
					`,
			},
			expected: 2,
		},
		"embedded_public_fields_are_accessible": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					admin record = [
						embed g.user
						level number
					]
					a admin = {name = "bo", level = 3}
					length(a.name) + a.level
					`,
				"g.tarn": userModule,
			},
			expected: 5,
		},
		"embedded_private_fields_are_copied": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					admin record = [embed g.user]
					a admin
					match [
						tostring(a) == "admin{name=\"\", hash=\"secret\"}" 1
						_ 0
					]
					`,
				"g.tarn": `
					user public record = [
						name public string
						hash string = "secret"
					]
					`,
			},
			expected: 1,
		},
		"embed_of_embed_keeps_public_fields": {
			files: map[string]string{
				"main.tarn": `
					b = use "./b.tarn"
					c record = [embed b.middle]
					v c
					v.x + v.y
					`,
				"a.tarn": `
					base public record = [x public number = 1]
					`,
				"b.tarn": `
					a = use "./a.tarn"
					middle public record = [
						embed a.base
						y public number = 2
					]
					`,
			},
			expected: 3,
		},
		"embed_within_owner_keeps_access": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					g.read()
					`,
				"g.tarn": `
					base record = [x number = 6]
					wide record = [embed base]
					read public function<-> number> = [
						w wide
						w.x
					]
					`,
			},
			expected: 6,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			actual, err := execute(fileSystem(tc.files), "main.tarn", nil, io.Discard, io.Discard)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_Execute_RecordFieldErrors(t *testing.T) {
	// withUser builds a program that runs body against userModule.
	withUser := func(body string) map[string]string {
		return map[string]string{
			"main.tarn": "g = use \"./g.tarn\"\nu mutable = g.make(\"ann\", \"abc\")\n" + body + "\n0",
			"g.tarn":    userModule,
		}
	}
	nested := func(body string) map[string]string {
		return map[string]string{
			"main.tarn": "g = use \"./g.tarn\"\nv mutable g.outer\n" + body + "\n0",
			"g.tarn": `
				inner public record = [
					x public number
					secret number
				]
				outer public record = [
					open public inner
					closed inner
					tags list<string>
				]
				`,
		}
	}

	testCases := map[string]struct {
		files    map[string]string
		expected error
		contains string
	}{
		"read": {
			files:    withUser(`u.hash`),
			expected: shared.ErrRecordFieldNotPublic,
			contains: "record field is not public: hash",
		},
		"assign": {
			files:    withUser(`u.hash = "x"`),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"with": {
			files:    withUser(`u with {hash = "x"}`),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"literal": {
			files:    withUser(`w g.user = {hash = "x"}`),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"argument_literal": {
			files:    withUser(`g.reveal({hash = "x"})`),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"nested_read": {
			files:    nested(`v.open.secret`),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"nested_read_through_private": {
			files:    nested(`v.closed.x`),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"nested_assign_through_private": {
			files:    nested(`v.closed.x = 1`),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"nested_with_path": {
			files:    nested(`v with {open.secret = 1}`),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"index_assign_into_private": {
			files:    nested(`v.tags.(0) = "a"`),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"generic_reads_other_modules_private_field": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					0
					`,
				"a.tarn": `
					g = use "./g.tarn"
					peek public function<x *T -> string> = [
						u g.user
						u.hash
					]
					`,
				"g.tarn": userModule,
			},
			expected: shared.ErrRecordFieldNotPublic,
		},
		"embedder_reads_embedded_private_field": {
			files:    withUser("admin record = [embed g.user]\na admin\na.hash"),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"embedder_sets_embedded_private_field": {
			files:    withUser("admin record = [embed g.user]\na admin = {hash = \"x\"}"),
			expected: shared.ErrRecordFieldNotPublic,
		},
		"same_shape_is_a_different_type": {
			files:    withUser("user record = [\nname string\nhash string\n]\nm user = g.make(\"a\", \"b\")"),
			expected: shared.ErrTypeMismatch,
			contains: "expected record user, got record user (g.tarn)",
		},
		"same_shape_across_modules_is_a_different_type": {
			files: map[string]string{
				"main.tarn": `
					a = use "./a.tarn"
					b = use "./b.tarn"
					p a.point = b.origin
					0
					`,
				"a.tarn": `point public record = [x number]`,
				"b.tarn": `
					point public record = [x number]
					origin public point = {x = 2}
					`,
			},
			expected: shared.ErrTypeMismatch,
			contains: "expected record point (a.tarn), got record point (b.tarn)",
		},
		"public_field_in_function_body": {
			files: map[string]string{
				"main.tarn": `
					g = use "./g.tarn"
					0
					`,
				"g.tarn": `
					f public function<-> number> = [
						p record = [x public number]
						1
					]
					`,
			},
			expected: shared.ErrPublicNotModuleTopLevel,
			contains: "p.x",
		},
		"public_mutable_field": {
			files: map[string]string{
				"main.tarn": "p record = [x public mutable number]\n0",
			},
			expected: shared.ErrRecordFieldMutable,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := execute(fileSystem(tc.files), "main.tarn", nil, io.Discard, io.Discard)
			require.ErrorIs(t, err, tc.expected)
			assert.Contains(t, err.Error(), tc.contains)
		})
	}
}

func Test_RunCommand_Test(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "calc.tarn"), []byte(`
		secret number = 4
		double function<n number -> number> = [n * 2]
	`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "calc.test.tarn"), []byte(`
		match double(secret) [
			8 0
			_ 1
		]
	`), 0o644))

	var stderr bytes.Buffer
	assert.Equal(t, 0, runCommand([]string{"test", filepath.Join(folder, "calc.test.tarn")}, io.Discard, &stderr))
	assert.Empty(t, stderr.String())
}

func Test_RunCommand_TestWithoutModule(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "solo.test.tarn"), []byte("2\n"), 0o644))

	var stderr bytes.Buffer
	assert.Equal(t, 2, runCommand([]string{"test", filepath.Join(folder, "solo.test.tarn")}, io.Discard, &stderr))
	assert.Empty(t, stderr.String())
}

func Test_RunCommand_TestFolder(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "app", "nested"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(folder, ".hidden"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "root.test.tarn"), []byte("0\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "main.tarn"), []byte("3\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "app", "app.test.tarn"), []byte("0\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "app", "nested", "nested.test.tarn"), []byte("4\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(folder, ".hidden", "hidden.test.tarn"), []byte("5\n"), 0o644))
	t.Chdir(filepath.Join(folder, "app"))

	testCases := map[string]struct {
		target   string
		expected int
		stdout   string
	}{
		"current_folder": {
			target:   ".",
			expected: 0,
			stdout:   "",
		},
		"current_folder_recursive": {
			target:   "./...",
			expected: 1,
			stdout:   "FAIL nested/nested.test.tarn\n",
		},
		"target_folder": {
			target:   "./nested",
			expected: 1,
			stdout:   "FAIL nested/nested.test.tarn\n",
		},
		"parent_folder": {
			target:   "..",
			expected: 0,
			stdout:   "",
		},
		"parent_folder_recursive": {
			target:   "../...",
			expected: 1,
			stdout:   "FAIL ../app/nested/nested.test.tarn\n",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			var stdout bytes.Buffer
			actual := runCommand([]string{"test", tc.target}, &stdout, io.Discard)
			assert.Equal(t, tc.expected, actual)
			assert.Equal(t, tc.stdout, stdout.String())
		})
	}
}

func Test_RunCommand_TestFolderEmpty(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "main.tarn"), []byte("0\n"), 0o644))

	var stdout bytes.Buffer
	assert.Equal(t, 0, runCommand([]string{"test", folder + "/..."}, &stdout, io.Discard))
	assert.Equal(t, "no test files\n", stdout.String())
}

func Test_RunCommand_TestFolderMissing(t *testing.T) {
	folder := t.TempDir()

	var stderr bytes.Buffer
	assert.Equal(t, 1, runCommand([]string{"test", filepath.Join(folder, "missing") + "/..."}, io.Discard, &stderr))
	assert.Contains(t, stderr.String(), "error:")
}
