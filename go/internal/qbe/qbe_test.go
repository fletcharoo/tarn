package qbe

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/fletcharoo/tarn/go/internal/externs"
	"github.com/fletcharoo/tarn/go/internal/frontend"
	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_runtimeCompiles(t *testing.T) {
	ccPath, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("cc not on PATH")
	}

	buildDir := t.TempDir()
	sourcePaths, err := writeRuntime(buildDir, externs.Errors())
	require.NoError(t, err)

	for _, sourcePath := range sourcePaths {
		objectPath := filepath.Join(buildDir, filepath.Base(sourcePath)+".o")
		output, err := exec.Command(ccPath, "-std=c11", "-Wall", "-Wextra", "-Werror", "-ffp-contract=off", "-I", buildDir, "-c", "-o", objectPath, sourcePath).CombinedOutput()
		require.NoError(t, err, string(output))
	}
}

func Test_generateHeader(t *testing.T) {
	header := generateHeader(externs.Errors())
	writeFailed := externs.Errors()[externs.WriteFailedErrorName]
	assert.Contains(t, header, fmt.Sprintf("#define ERROR_IO_WRITE_FAILED_ID ((int64_t)%dLL)\n", writeFailed.ID))
	assert.Contains(t, header, `#define ERROR_IO_WRITE_FAILED_MESSAGE "failed to write"`+"\n")
	fileNotFound := externs.Errors()[externs.FileNotFoundErrorName]
	assert.Contains(t, header, fmt.Sprintf("#define ERROR_FILE_NOT_FOUND_ID ((int64_t)%dLL)\n", fileNotFound.ID))
	assert.Contains(t, header, `#define ERROR_FILE_NOT_FOUND_MESSAGE "file not found"`+"\n")
	assert.Contains(t, header, `#define ERROR_FILE_PERMISSION_DENIED_MESSAGE "permission denied"`+"\n")
	assert.Contains(t, header, `#define ERROR_FILE_IS_DIRECTORY_MESSAGE "is a directory"`+"\n")
	assert.Contains(t, header, `#define ERROR_FILE_FAILED_MESSAGE "file operation failed"`+"\n")
	assert.Contains(t, header, fmt.Sprintf("#define KIND_ROUTINE %d\n", int(ir.Kind_Routine)))
	assert.Contains(t, header, `#define MESSAGE_MAP_KEY_NAN "map key can't be nan"`+"\n")
}

func Test_cString(t *testing.T) {
	assert.Equal(t, `"a\"b\\c\012\303\251"`, cString("a\"b\\c\né"))
}

func Test_generateIL(t *testing.T) {
	program := parseIR(t, `
		start @0
		  result num
		  local 1.5
		  local 2
		  local 0
		  local func<tuple<num, str>, union<num, err>>
		  local "hi"
		  local tuple<num, str>
		  local union<num, err>
		  add %2 %0 %1
		  func_new %3 @1
		  tuple_new %5
		  tuple_set %5 %0 %1
		  call %6 %3 %5
		  exit %2
		end

		start @1
		  result union<num, err>
		  param tuple<num, str>
		  extern "io.write"
		end
	`)

	il, err := generateIL(program)
	require.NoError(t, err)

	assert.Contains(t, il, "function l $tarn_block_0(l %parent, l %arg) {\n@start\n")
	assert.Contains(t, il, fmt.Sprintf("storel %d, ", int64(math.Float64bits(1.5))))
	assert.Contains(t, il, "=d add ")
	assert.Contains(t, il, "=l call $tarn_closure_new(l $tarn_block_1, l %f)")
	assert.Contains(t, il, "=l call $tarn.io.write(l ")
	assert.Contains(t, il, "export function l $tarn_entry() {")
	assert.Contains(t, il, "data $tarn_str_0 = align 8 { l 2, b 104 105 }")
	assert.Contains(t, il, "data $tarn_kind_3 = align 8 { l 6, ")
}

func Test_generateIL_deadCodeAfterTerminator(t *testing.T) {
	program := parseIR(t, `
		start @0
		  result num
		  local 1
		  exit %0
		  exit %0
		end
	`)

	il, err := generateIL(program)
	require.NoError(t, err)
	assert.Contains(t, il, "\tret %t3\n@dead1\n")
}

func Test_Link_missingExternFails(t *testing.T) {
	program := parseIR(t, `
		start @0
		  result num
		  local 1
		  exit %0
		end

		start @1
		  result num
		  extern "io.missing"
		end
	`)

	externFunctions, err := externs.Functions(io.Discard, io.Discard, nil)
	require.NoError(t, err)
	assert.ErrorIs(t, program.Link(externFunctions), shared.ErrExternNotFound)
}

func Test_Compile_toolsMissing(t *testing.T) {
	program := parseIR(t, `
		start @0
		  result num
		  local 1
		  exit %0
		end
	`)

	t.Setenv("PATH", "")
	err := Compile(program, externs.Errors(), filepath.Join(t.TempDir(), "program"))
	assert.ErrorIs(t, err, shared.ErrQBENotFound)
}

func Test_Compile_matchesInterpreter(t *testing.T) {
	testCases := map[string]string{
		"exit_code": `42`,
		"arithmetic": `
			tostring(1 + 2):sys.println()
			tostring(7 - 10):sys.println()
			tostring(0.1 + 0.2):sys.println()
			tostring(1 / 3):sys.println()
			tostring(2 * 0.5):sys.println()
			0
		`,
		"number_text": `
			tostring(10 ^ 21):sys.println()
			tostring(10 ^ 22):sys.println()
			tostring(10 ^ -7):sys.println()
			tostring(2 ^ -1074):sys.println()
			tostring(123456789012345680000):sys.println()
			tostring(0 * -1):sys.println()
			tostring(0 / 0):sys.println()
			tostring(1 / 0):sys.println()
			tostring(-1 / 0):sys.println()
			0
		`,
		"remainder_modulo_integer_divide": `
			tostring(7 % 3):sys.println()
			tostring(-7 % 3):sys.println()
			tostring(7 % -3):sys.println()
			tostring(-7 %% 3):sys.println()
			tostring(7 %% -3):sys.println()
			tostring(5.5 %% 2):sys.println()
			tostring(0 %% -3):sys.println()
			tostring(-7 // 2):sys.println()
			tostring(7 // -2):sys.println()
			tostring(1 % 0):sys.println()
			0
		`,
		"power": `
			tostring(2 ^ 10):sys.println()
			tostring(2 ^ 0.5):sys.println()
			tostring(2 ^ -0.5):sys.println()
			tostring(1.0001 ^ 10000):sys.println()
			tostring(1.5 ^ 2.5):sys.println()
			tostring(0.5 ^ 1023.5):sys.println()
			tostring(-8 ^ 0.5):sys.println()
			tostring(-2 ^ 3):sys.println()
			tostring(0 ^ -1):sys.println()
			tostring((0 * -1) ^ -1):sys.println()
			tostring((0 / 0) ^ 0):sys.println()
			tostring(10 ^ 309):sys.println()
			tostring(7 ^ 0.3):sys.println()
			0
		`,
		"comparisons": `
			tostring(1 < 2):sys.println()
			tostring(2 <= 1):sys.println()
			tostring(3 > 2):sys.println()
			tostring(3 >= 4):sys.println()
			tostring((0 / 0) == (0 / 0)):sys.println()
			tostring((0 / 0) != (0 / 0)):sys.println()
			tostring(0 == (0 * -1)):sys.println()
			tostring("a" == "a"):sys.println()
			tostring(not true):sys.println()
			0
		`,
		"function_equality": `
			f function<-> number> = [1]
			g function<-> number> = [2]
			make function<-> function<-> number>> = [
				h function<-> number> = [1]
				h
			]
			tostring(f == f):sys.println()
			tostring(f != f):sys.println()
			tostring(f == g):sys.println()
			tostring({f, f} == {f, f}):sys.println()
			tostring({"a" = f} == {"a" = f}):sys.println()
			tostring(make() == make()):sys.println()
			0
		`,
		"generic_equality": `
			same function<a *T, b *T -> bool> = [a == b]
			f function<-> number> = [1]
			g function<-> number> = [2]
			tostring(same(1, 1)):sys.println()
			tostring(same(1, 2)):sys.println()
			tostring(same("a", "a")):sys.println()
			tostring(same({1, 2}, {1, 2})):sys.println()
			tostring(same(f, f)):sys.println()
			tostring(same(f, g)):sys.println()
			tostring(same({f}, {f})):sys.println()
			0
		`,
		"strings": `
			s mutable = "héllo"
			tostring(length(s)):sys.println()
			s.(1):sys.println()
			s.(1 to 3):sys.println()
			s.(0) = "j"
			s:sys.println()
			("a".."b".."c"):sys.println()
			tostring({"a\"b", "c\nd\t\\"}):sys.println()
			each i, c in "a👍b" [
				(tostring(i)..c):sys.println()
			]
			0
		`,
		"to_number": `
			show function<s string -> string> = [
				match tonumber(s) [
					n number tostring(n)
					e error tostring(e)
				]
			]
			show("1.5"):sys.println()
			show("-0"):sys.println()
			show("007"):sys.println()
			show("abc"):sys.println()
			show("1."):sys.println()
			show("nan"):sys.println()
			show("inf"):sys.println()
			show("-inf"):sys.println()
			show("1` + strings.Repeat("0", 400) + `"):sys.println()
			show("0.` + strings.Repeat("0", 400) + `1"):sys.println()
			0
		`,
		"lists": `
			xs mutable list<number> = {1, 2, 3}
			xs = xs..{4}
			tostring(xs):sys.println()
			tostring(xs.(1 to 2)):sys.println()
			tostring(length(xs)):sys.println()
			xs.(0) = 9
			tostring(xs):sys.println()
			tostring({1, 2} == {1, 2}):sys.println()
			tostring({1, 2} == {2, 1}):sys.println()
			sum mutable = 0
			each _, x in xs [sum = sum + x]
			tostring(sum):sys.println()
			nested list<list<number>> = {{1}, {2, 3}}
			tostring(nested):sys.println()
			0
		`,
		"tuples_records_enums": `
			colors enum = [ red green ]
			point record = [
				x number
				y number
			]
			paint record = [color colors]
			p point = {x=1, y=2}
			q point = {x=1, y=2}
			tostring(p):sys.println()
			tostring(p == q):sys.println()
			tostring(p.y):sys.println()
			t tuple<number, string> = (1, "a")
			tostring(t):sys.println()
			tostring(t.(1)):sys.println()
			c paint = {color=colors.green}
			tostring(c):sys.println()
			tostring(c.color == colors.red):sys.println()
			0
		`,
		"unions": `
			x mutable number or string = 1
			tostring(x):sys.println()
			x = "a"
			tostring(x):sys.println()
			r = match x [
				n number "number"
				s string "string: "..s
			]
			r:sys.println()
			tostring({x, x}):sys.println()
			0
		`,
		"recursive_records": `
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
			tostring(sum(l)):sys.println()
			tostring(l):sys.println()
			0
		`,
		"maps": `
			m mutable map<string, number> = {"b" = 2, "a" = 1}
			m.("c") = 3
			m.("b") = 20
			tostring(m):sys.println()
			tostring(length(m)):sys.println()
			found = match m.("a") [
				v number tostring(v)
				n none "none"
			]
			found:sys.println()
			missing = match m.("z") [
				v number tostring(v)
				n none "none"
			]
			missing:sys.println()
			each k, v in m [
				(k.."="..tostring(v)):sys.println()
			]
			tostring({"a" = 1, "b" = 2} == {"b" = 2, "a" = 1}):sys.println()
			n mutable map<number, string>
			n.(0) = "zero"
			n.(0 * -1) = "negative zero"
			tostring(n):sys.println()
			0
		`,
		"map_nan_key_panics": `
			n mutable map<number, string>
			n.(0 / 0) = "x"
			0
		`,
		"errors": `
			errA error = "failed to open file"
			errB error = "failed to read file"
			tostring(errA):sys.println()
			tostring(errA.."filename"):sys.println()
			tostring(errA.."a".."b"):sys.println()
			e mutable = errA.."filename"
			e = e..errB
			tostring(e):sys.println()
			tostring(e == errA):sys.println()
			check function<n number -> number or error> = [
				match [
					n > 1 errA..tostring(n)
					_ n
				]
			]
			twice function<n number -> number or error> = [check(n)? * 2]
			r = match twice(5) [
				v number tostring(v)
				err error tostring(err)
			]
			r:sys.println()
			0
		`,
		"closures_by_reference": `
			count mutable = 0
			inc function<-> number> = [count = count + 1]
			inc()
			inc()
			tostring(count):sys.println()
			makeAdder function<n number -> function<x number -> number>> = [
				add function<x number -> number> = [x + n]
				add
			]
			add5 = makeAdder(5)
			tostring(add5(2)):sys.println()
			0
		`,
		"lambdas": `
			apply function<f function<x number -> number>, x number -> number> = [f(x)]
			tostring(apply(function<x number -> number>[x * 2], 5)):sys.println()
			makeAdder function<n number -> function<x number -> number>> = [
				function<x number -> number>[x + n]
			]
			tostring(makeAdder(5)(2)):sys.println()
			function<x number, y number -> number>[x + y](3, 4):sys.println()
			0
		`,
		"deep_tail_recursion": `
			loop function<n number, acc number -> number> = [
				match [
					n == 0 acc
					_ loop(n - 1, acc + 1)
				]
			]
			tostring(loop(1000000, 0)):sys.println()
			0
		`,
		"recursion": `
			fib function<n number -> number> = [
				match [
					n < 2 n
					_ fib(n - 1) + fib(n - 2)
				]
			]
			tostring(fib(20)):sys.println()
			0
		`,
		"each_break_and_none": `
			r = each i in 1 to 10 [
				match [
					i == 4 break
					_ i * 10
				]
			]
			tostring(r):sys.println()
			empty = each i in 1 to 0 [i]
			tostring(empty):sys.println()
			0
		`,
		"routines": `
			double function<n number -> number> = [n * 2]
			a = spawn double(1)
			b = spawn double(2)
			tostring(wait(a) + wait(b)):sys.println()
			handles mutable list<routine<number>>
			each i in 0 to 2 [
				handles = handles .. {spawn double(i)}
			]
			tostring(wait(handles)):sys.println()
			0
		`,
		"routine_panic": `
			f function<-> number> = [panic("boom")]
			h = spawn f()
			wait(h)
		`,
		"panic": `
			f function<n number -> number> = [
				match [
					n > 0 panic("too big")
					_ n
				]
			]
			f(1)
		`,
		"invalid_exit_code_fraction": `2.5`,
		"invalid_exit_code_large":    `300`,
		"slice_out_of_range": `
			s = "abc".(1 to 5)
			0
		`,
		"string_interpolation": `
			name = "Picard"
			"name: %(name) %({1, 2}) %(1 / 3) %("nested %(true)")":sys.println()
			"\%(literal) 100% %%(1)":sys.println()
			tostring({"a\%(b", "c%d", "%"}):sys.println()
			0
		`,
		"top_level_propagate": `
			read function<-> number or string or error> = ["x"]
			value = read()?
			tostring(value):sys.println()
			0
		`,
		"top_level_propagate_panic": `
			errBad error = "bad"
			fail function<-> number or error> = [errBad.."cfg"]
			"before":sys.println()
			fail()?
			0
		`,
		"core_libraries": `
			lists = use "../core/lists.tarn"
			maps = use "../core/maps.tarn"
			math = use "../core/math.tarn"
			strings = use "../core/strings.tarn"
			inserted = match lists.insert({1, 3}, 1, 2) [
				xs list<number> tostring(xs)
				e error tostring(e)
			]
			inserted:sys.println()
			tostring(maps.delete({"a" = 1, "b" = 2}, "a")):sys.println()
			tostring(math.floor(-2.3)):sys.println()
			tostring(math.sqrt(2)):sys.println()
			tostring(math.round(2.5)):sys.println()
			tostring(strings.split("a,b,c", ",")):sys.println()
			tostring(strings.find("hello", "ll")):sys.println()
			0
		`,
	}

	for name, body := range testCases {
		t.Run(name, func(t *testing.T) {
			source := "sys = use \"../core/sys.tarn\"\n" + body + "\n"
			program := compileSource(t, source, nil, io.Discard, io.Discard)
			_, err := generateIL(program)
			require.NoError(t, err)
			expected := interpret(t, source, nil)

			if !toolsAvailable() {
				t.Skip("qbe or cc not on PATH")
			}

			assert.Equal(t, expected, runCompiled(t, source, nil))
		})
	}
}

func Test_Compile_whileMatchesInterpreter(t *testing.T) {
	testCases := map[string]struct {
		body     string
		expected runResult
	}{
		"condition_side_effects_final_false_check": {
			body: `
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
				(tostring(calls)..","..tostring(i)..","..tostring(r)):sys.println()
			`,
			expected: runResult{stdout: "3,2,20\n"},
		},
		"zero_iterations": {
			body: `
				calls mutable = 0
				cond function<-> bool> = [
					calls = calls + 1
					calls < 0
				]
				r = while cond() [100]
				(tostring(calls)..","..tostring(r)):sys.println()
			`,
			expected: runResult{stdout: "1,none\n"},
		},
		"result_unions": {
			body: `
				i mutable = 0
				r = while i < 2 [
					i = i + 1
					v number or string = match i [
						1 1
						_ "two"
					]
					v
				]
				shown = match r [
					n number "n:"..tostring(n)
					s string "s:"..s
					z none "none"
				]
				shown:sys.println()
				i = 0
				bodyNone = while i < 3 [
					i = i + 1
					none
				]
				("bodyNone:"..tostring(bodyNone)):sys.println()
				i = 0
				innerNone = while i < 2 [
					i = i + 1
					u number or none = match i [
						1 none
						_ i
					]
					u
				]
				("innerNone:"..tostring(innerNone)):sys.println()
			`,
			expected: runResult{stdout: "s:two\nbodyNone:none\ninnerNone:2\n"},
		},
		"break_before_and_after_completed_iteration": {
			body: `
				i mutable = 0
				completed = while i < 10 [
					match [
						i == 2 break
						_ none
					]
					i = i + 1
					i
				]
				("after:"..tostring(completed)):sys.println()
				j mutable = 0
				first = while j < 5 [
					j = j + 1
					break
				]
				("before:"..tostring(first)..","..tostring(j)):sys.println()
			`,
			expected: runResult{stdout: "after:2\nbefore:none,1\n"},
		},
		"nested_reset_and_mixed_loops": {
			body: `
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
				tostring(out):sys.println()
				count mutable = 0
				each i in 1 to 3 [
					j mutable = 0
					while j < i [
						j = j + 1
						count = count + j
					]
					match i == 2 [
						true break
						false none
					]
				]
				("count:"..tostring(count)):sys.println()
			`,
			expected: runResult{stdout: "{\"1:none\", \"2:1\", \"3:2\"}\ncount:4\n"},
		},
		"condition_break_exits_enclosing_loop": {
			body: `
				i mutable = 0
				r = while i < 3 [
					i = i + 1
					while break [1]
					i
				]
				("while:"..tostring(i)..","..tostring(r)):sys.println()
				out mutable string
				k mutable = 0
				while k < 2 [
					k = k + 1
					each j in 1 to 3 [
						while break [1]
						out = out..tostring(j)
					]
				]
				("each:"..out..","..tostring(k)):sys.println()
			`,
			expected: runResult{stdout: "while:1,none\neach:,2\n"},
		},
		"spawn_wait_in_condition_and_body": {
			body: `
				double function<n number -> number> = [n * 2]
				handles mutable list<routine<number>>
				i mutable = 0
				while wait(spawn double(i)) < 6 [
					i = i + 1
					handles = handles..{spawn double(i)}
				]
				("handles:"..tostring(wait(handles))):sys.println()
			`,
			expected: runResult{stdout: "handles:{2, 4, 6}\n"},
		},
		"error_propagate": {
			body: `
				parse function<s string -> number or error> = [tonumber(s)]
				total function<-> number or error> = [
					sum mutable = 0
					i mutable = 0
					while i < 3 [
						i = i + 1
						sum = sum + parse("2")?
					]
					sum
				]
				("ok:"..tostring(total())):sys.println()
				bad function<-> number or error> = [
					i mutable = 0
					while (parse("x")?) > 0 [
						i = i + 1
					]
					i
				]
				shown = bad():match [
					n number "ok:"..tostring(n)
					e error "err:"..tostring(e)
				]
				shown:sys.println()
			`,
			expected: runResult{stdout: "ok:6\nerr:invalid number: x\n"},
		},
		"top_level_propagate_in_body": {
			body: `
				errBad error = "bad"
				fail function<-> number or error> = [errBad.."cfg"]
				"before":sys.println()
				i mutable = 0
				while i < 3 [
					i = i + 1
					fail()?
				]
			`,
			expected: runResult{exitCode: 1, stdout: "before\n", stderr: "panic: bad: cfg\n"},
		},
		"condition_never_panic": {
			body: `
				while panic("x") [sys.println("body")]
			`,
			expected: runResult{exitCode: 1, stderr: "panic: x\n"},
		},
		"condition_never_match_panic": {
			body: `
				i mutable = 0
				while match i [
					_ panic("boom")
				] [1]
			`,
			expected: runResult{exitCode: 1, stderr: "panic: boom\n"},
		},
		"condition_never_branch": {
			body: `
				f function<-> number> = [
					match [
						false while panic("x") [1]
						_ 2
					]
				]
				tostring(f()):sys.println()
			`,
			expected: runResult{stdout: "2\n"},
		},
		"condition_break_nested_branch": {
			body: `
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
				tostring(f()):sys.println()
			`,
			expected: runResult{stdout: "2\n"},
		},
		"condition_never_break_waits_outer": {
			body: `
				double function<n number -> number> = [n * 2]
				while true [
					h = spawn double(1)
					while (wait(h); break) [1]
				]
				"done":sys.println()
			`,
			expected: runResult{stdout: "done\n"},
		},
		"condition_never_unreachable_body_waits_outer": {
			body: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(2)
					while panic("boom") [wait(h)]
					wait(h)
					0
				]
				f()
			`,
			expected: runResult{exitCode: 1, stderr: "panic: boom\n"},
		},
		"condition_never_unreachable_body_keeps_outer_routine": {
			body: `
				double function<n number -> number> = [n * 2]
				h = spawn double(2)
				while true [
					while break [wait(h)]
				]
				tostring(wait(h)):sys.println()
			`,
			expected: runResult{stdout: "4\n"},
		},
		"condition_never_routine_untouched": {
			body: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					h = spawn double(2)
					v number = match [
						false while panic("x") [1]
						_ 4
					]
					wait(h) + v
				]
				tostring(f()):sys.println()
			`,
			expected: runResult{stdout: "8\n"},
		},
		"logical_right_exits_after_wait": {
			body: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number>, b bool -> number> = [
					b and (wait(h); 1!)
					wait(h)
				]
				h1 = spawn double(2)
				a = f(h1, false)
				h2 = spawn double(3)
				b = f(h2, true)
				(tostring(a)..","..tostring(b)):sys.println()
			`,
			expected: runResult{stdout: "4,1\n"},
		},
		"while_body_exits_after_wait": {
			body: `
				double function<n number -> number> = [n * 2]
				f function<h routine<number>, b bool -> number> = [
					while b [wait(h)!]
					wait(h)
				]
				h1 = spawn double(2)
				a = f(h1, false)
				h2 = spawn double(3)
				b = f(h2, true)
				(tostring(a)..","..tostring(b)):sys.println()
			`,
			expected: runResult{stdout: "4,6\n"},
		},
		"while_body_branch_exits_after_wait": {
			body: `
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
				(tostring(a)..","..tostring(b)):sys.println()
			`,
			expected: runResult{stdout: "4,6\n"},
		},
		"routine_mutable_reassigned_in_call_arg": {
			body: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h mutable = spawn double(2)
					consume(h, (h = spawn double(3); wait(h); 42))
				]
				tostring(f()):sys.println()
			`,
			expected: runResult{stdout: "46\n"},
		},
		"routine_mutable_reuse_in_loop_arg": {
			body: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h mutable = spawn double(2)
					consume(h, (each i in 1 to 3 [h = spawn double(3); wait(h); break]; 5))
				]
				tostring(f()):sys.println()
			`,
			expected: runResult{stdout: "9\n"},
		},
		"while_condition_exit_body_routine": {
			body: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					while 1! [h = spawn double(2)]
					0
				]
				tostring(f()):sys.println()
			`,
			expected: runResult{stdout: "1\n"},
		},
		"each_range_start_exit_body_routine": {
			body: `
				double function<n number -> number> = [n * 2]
				f function<-> number> = [
					each i in 1! to 3 [h = spawn double(2)]
					0
				]
				tostring(f()):sys.println()
			`,
			expected: runResult{stdout: "1\n"},
		},
		"break_exit_with_in_flight_routine": {
			body: `
				double function<n number -> number> = [n * 2]
				consume function<h routine<number>, n number -> number> = [wait(h) + n]
				f function<-> number> = [
					h mutable = spawn double(2)
					consume(h, (each i in 1 to 3 [break?]; 5))
				]
				tostring(f()):sys.println()
			`,
			expected: runResult{stdout: "9\n"},
		},
		"generic_never_args": {
			body: `
				same function<a *T, b *T -> *T> = [a]
				ignore function<x *T -> number> = [1]
				f function<-> number> = [
					same(1!, 2!)
				]
				g function<-> number> = [
					ignore(1!)
				]
				(tostring(f())..","..tostring(g())):sys.println()
			`,
			expected: runResult{stdout: "1,1\n"},
		},
		"context_parenthesized_record_exit": {
			body: `
				point record = [x number = 1]
				f function<-> point or error> = [({x = 1})!]
				tostring(match f() [
					p point p.x
					e error 0
				]):sys.println()
			`,
			expected: runResult{stdout: "1\n"},
		},
		"success_propagate_success_and_error_branches": {
			body: `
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
				show function<ok bool -> string> = [
					match f(ok) [
						n number "ok:"..tostring(n)
						e error "err:"..tostring(e)
					]
				]
				(show(true).."|"..show(false)):sys.println()
			`,
			expected: runResult{stdout: "ok:7|err:bad\n"},
		},
		"success_propagate_plain_literal": {
			body: `
				f function<-> number or error> = [
					1!
					"ignored"
				]
				match f() [
					n number tostring(n)
					e error "err"
				]:sys.println()
			`,
			expected: runResult{stdout: "1\n"},
		},
		"success_propagate_non_error_union": {
			body: `
				pick function<which number -> number or string> = [
					v number or string = match which [
						0 1
						_ "hi"
					]
					v!
				]
				show function<which number -> string> = [
					match pick(which) [
						n number tostring(n)
						s string s
					]
				]
				(show(0).."|"..show(1)):sys.println()
			`,
			expected: runResult{stdout: "1|hi\n"},
		},
		"success_propagate_none": {
			body: `
				errBad error = "bad"
				source function<ok bool -> none or error> = [
					match ok [
						true none
						false errBad
					]
				]
				f function<ok bool -> none or error> = [
					e = source(ok)!
					e
				]
				show function<ok bool -> string> = [
					match f(ok) [
						z none "nothing"
						e error "err:"..tostring(e)
					]
				]
				(show(true).."|"..show(false)):sys.println()
			`,
			expected: runResult{stdout: "nothing|err:bad\n"},
		},
		"success_propagate_error_continuation": {
			body: `
				errBad error = "bad"
				f function<-> string> = [
					e = errBad!
					"caught:"..tostring(e)
				]
				g function<-> error> = [errBad!]
				(f().."|"..tostring(g())):sys.println()
			`,
			expected: runResult{stdout: "caught:bad|bad\n"},
		},
		"success_propagate_nearest_function": {
			body: `
				errBad error = "bad"
				inner function<ok bool -> number or error> = [
					match ok [
						true 5!
						false errBad
					]
				]
				outer function<ok bool -> string> = [
					match inner(ok) [
						n number "got:"..tostring(n)
						e error "err:"..tostring(e)
					]
				]
				(outer(true).."|"..outer(false)):sys.println()
			`,
			expected: runResult{stdout: "got:5|err:bad\n"},
		},
		"success_propagate_evaluates_once": {
			body: `
				calls mutable = 0
				errBad error = "bad"
				source function<ok bool -> number or error> = [
					calls = calls + 1
					match ok [
						true 7
						false errBad
					]
				]
				f function<ok bool -> number or error> = [
					v = source(ok)!
					v
				]
				show function<ok bool -> string> = [
					match f(ok) [
						n number tostring(n)
						e error "err:"..tostring(e)
					]
				]
				(show(true).."|"..show(false).."|"..tostring(calls)):sys.println()
			`,
			expected: runResult{stdout: "7|err:bad|2\n"},
		},
		"success_propagate_first_success_fallback": {
			body: `
				parse function<s string -> number or error> = [tonumber(s)]
				firstNumber function<a string, b string -> number or error> = [
					first = parse(a)!
					second = parse(b)!
					second
				]
				show function<a string, b string -> string> = [
					match firstNumber(a, b) [
						n number "got:"..tostring(n)
						e error "err:"..tostring(e)
					]
				]
				(show("abc", "42").."|"..show("abc", "xyz")):sys.println()
			`,
			expected: runResult{stdout: "got:42|err:invalid number: xyz\n"},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			source := "sys = use \"../core/sys.tarn\"\n" + tc.body + "\n0\n"
			assert.Equal(t, tc.expected, interpret(t, source, nil))

			if !toolsAvailable() {
				t.Skip("qbe or cc not on PATH")
			}

			assert.Equal(t, tc.expected, runCompiled(t, source, nil))
		})
	}
}

func Test_Compile_fileMatchesInterpreter(t *testing.T) {
	source := `
		sys = use "../core/sys.tarn"
		file = use "../core/file.tarn"
		tostring(file.write("DIR/a.txt", "hello")):sys.println()
		tostring(file.append("DIR/a.txt", " world")):sys.println()
		tostring(file.append("DIR/b.txt", "new")):sys.println()
		tostring(file.read("DIR/a.txt")):sys.println()
		tostring(file.read("DIR/b.txt")):sys.println()
		tostring(file.write("DIR/a.txt", "é")):sys.println()
		tostring(file.read("DIR/a.txt")):sys.println()
		tostring(file.exists("DIR/a.txt")):sys.println()
		tostring(file.exists("DIR")):sys.println()
		tostring(file.delete("DIR/a.txt")):sys.println()
		tostring(file.exists("DIR/a.txt")):sys.println()
		tostring(file.read("DIR/a.txt")):sys.println()
		tostring(file.read("DIR")):sys.println()
		tostring(file.write("DIR/b.txt/c.txt", "x")):sys.println()
		tostring(file.exists("DIR/b.txt/c.txt")):sys.println()
		tostring(file.delete("DIR/missing")):sys.println()
		match file.read("DIR/missing") [
			s string s
			e error match [
				e == file.errNotFound "not found"
				_ "other"
			]
		]:sys.println()
		0
	`
	expected := `5
6
3
hello world
new
2
é
true
true
none
false
file not found: DIR/a.txt
is a directory: DIR
file operation failed: DIR/b.txt/c.txt
file operation failed: DIR/b.txt/c.txt
file not found: DIR/missing
not found
`

	dir := t.TempDir()
	dirSource := strings.ReplaceAll(source, "DIR", dir)
	program := compileSource(t, dirSource, nil, io.Discard, io.Discard)
	_, err := generateIL(program)
	require.NoError(t, err)

	interpreted := interpret(t, dirSource, nil)
	assert.Equal(t, runResult{stdout: strings.ReplaceAll(expected, "DIR", dir)}, interpreted)

	if !toolsAvailable() {
		t.Skip("qbe or cc not on PATH")
	}

	require.NoError(t, os.RemoveAll(dir))
	require.NoError(t, os.Mkdir(dir, 0o755))
	assert.Equal(t, interpreted, runCompiled(t, dirSource, nil))
}

func Test_Compile_envMatchesInterpreter(t *testing.T) {
	source := `
		sys = use "../core/sys.tarn"
		env = use "../core/env.tarn"
		tostring(env.args()):sys.println()
		tostring(env.get("TARN_TEST_SET")):sys.println()
		tostring(env.get("TARN_TEST_EMPTY")):sys.println()
		tostring(env.get("TARN_TEST_UNSET")):sys.println()
		tostring(env.get("")):sys.println()
		tostring(env.get("TARN_TEST_SET=value")):sys.println()
		tostring(env.get("TARN_TEST_SET` + "\x00" + `")):sys.println()
		match env.get("TARN_TEST_SET") [
			value string value
			missing none "unset"
		]:sys.println()
		0
	`
	expected := runResult{stdout: `{"a", "b c", "é"}
value

none
none
none
none
value
`}
	args := []string{"a", "b c", "é"}
	t.Setenv("TARN_TEST_SET", "value")
	t.Setenv("TARN_TEST_EMPTY", "")
	require.NoError(t, os.Unsetenv("TARN_TEST_UNSET"))

	program := compileSource(t, source, args, io.Discard, io.Discard)
	_, err := generateIL(program)
	require.NoError(t, err)

	interpreted := interpret(t, source, args)
	assert.Equal(t, expected, interpreted)

	if !toolsAvailable() {
		t.Skip("qbe or cc not on PATH")
	}

	assert.Equal(t, interpreted, runCompiled(t, source, args))
}

type runResult struct {
	exitCode int
	stdout   string
	stderr   string
}

func toolsAvailable() bool {
	_, qbeErr := exec.LookPath("qbe")
	_, ccErr := exec.LookPath("cc")
	return qbeErr == nil && ccErr == nil
}

func parseIR(t *testing.T, input string) ir.Program {
	program, err := ir.Parse(ir.NewLexer(input))
	require.NoError(t, err)
	program.Preprocess()
	require.NoError(t, program.Validate())
	return program
}

func coreFileSystem(t *testing.T, entrySource string) fstest.MapFS {
	fsys := fstest.MapFS{"app/main.tarn": &fstest.MapFile{Data: []byte(entrySource)}}
	for _, module := range []string{"sys", "math", "lists", "strings", "maps", "file", "env"} {
		source, err := os.ReadFile(filepath.Join("..", "..", "..", "core", module+".tarn"))
		require.NoError(t, err)
		fsys["core/"+module+".tarn"] = &fstest.MapFile{Data: source}
	}
	return fsys
}

func compileSource(t *testing.T, source string, args []string, stdout, stderr io.Writer) ir.Program {
	return compileFileSystem(t, coreFileSystem(t, source), args, stdout, stderr)
}

func compileFileSystem(t *testing.T, fsys fstest.MapFS, args []string, stdout, stderr io.Writer) ir.Program {
	loaded, err := frontend.Load(fsys, "app/main.tarn")
	require.NoError(t, err)

	program, err := frontend.CompileProgram(loaded, externs.Errors())
	require.NoError(t, err)
	require.Equal(t, ir.Kind_Number, program.Blocks[0].ResultKind.KindType)

	program.Preprocess()
	require.NoError(t, program.Validate())

	externFunctions, err := externs.Functions(stdout, stderr, args)
	require.NoError(t, err)
	require.NoError(t, program.Link(externFunctions))
	return program
}

func interpret(t *testing.T, source string, args []string) runResult {
	var stdout, stderr bytes.Buffer
	program := compileSource(t, source, args, &stdout, &stderr)
	exitCode := runInterpreter(program, &stderr)
	return runResult{exitCode: exitCode, stdout: stdout.String(), stderr: stderr.String()}
}

func runInterpreter(program ir.Program, stderr io.Writer) (exitCode int) {
	defer func() {
		if r := recover(); r != nil {
			programPanic, ok := r.(shared.ProgramPanic)
			if !ok {
				panic(r)
			}
			fmt.Fprintln(stderr, programPanic)
			exitCode = 1
		}
	}()

	result := program.Run().(float64)
	if result != math.Trunc(result) || result < 0 || result > 255 {
		fmt.Fprintln(stderr, "error:", fmt.Errorf("%w: %s", shared.ErrInvalidExitCode, strconv.FormatFloat(result, 'f', -1, 64)))
		return 1
	}
	return int(result)
}

func runCompiled(t *testing.T, source string, args []string) runResult {
	program := compileSource(t, source, args, io.Discard, io.Discard)
	binaryPath := filepath.Join(t.TempDir(), "program")
	require.NoError(t, Compile(program, externs.Errors(), binaryPath))

	var stdout, stderr bytes.Buffer
	command := exec.Command(binaryPath, args...)
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()

	exitCode := 0
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		exitCode = exitErr.ExitCode()
	} else {
		require.NoError(t, err)
	}
	return runResult{exitCode: exitCode, stdout: stdout.String(), stderr: stderr.String()}
}

func Test_Compile_recordModules(t *testing.T) {
	if !toolsAvailable() {
		t.Skip("qbe or cc not on PATH")
	}

	fsys := coreFileSystem(t, `
		sys = use "../core/sys.tarn"
		g = use "./g.tarn"
		point record = [x number]
		u g.point or point = g.origin
		match u [
			p g.point sys.println(p)
			q point sys.println(q)
		]
		0
		`)
	fsys["app/g.tarn"] = &fstest.MapFile{Data: []byte(`
		point public record = [x number]
		origin public point = {x = 3}
		`)}

	var interpreted, interpretedErr bytes.Buffer
	program := compileFileSystem(t, fsys, nil, &interpreted, &interpretedErr)
	require.Equal(t, 0, runInterpreter(program, &interpretedErr), interpretedErr.String())

	binaryPath := filepath.Join(t.TempDir(), "program")
	require.NoError(t, Compile(compileFileSystem(t, fsys, nil, io.Discard, io.Discard), externs.Errors(), binaryPath))
	compiled, err := exec.Command(binaryPath).Output()
	require.NoError(t, err)

	assert.Equal(t, "point{x=3}\n", interpreted.String())
	assert.Equal(t, interpreted.String(), string(compiled))
}
