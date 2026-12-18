package externs

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingWriter struct{}

func (failingWriter) Write(p []byte) (int, error) {
	return 0, errors.New("disk full")
}

func writeFailedError(part string) shared.UnionValue {
	return shared.UnionValue{Tag: 1, Value: []any{[]any{shared.FirstExternErrorID, "failed to write", []any{part}}}}
}

func externErrorValue(name string, part string) shared.UnionValue {
	externError := Errors()[name]
	return shared.UnionValue{Tag: 1, Value: []any{[]any{externError.ID, externError.Message, []any{part}}}}
}

func Test_Errors(t *testing.T) {
	expected := map[string]shared.ExternError{
		"io.write_failed":        {ID: shared.FirstExternErrorID, Message: "failed to write"},
		"file.not_found":         {ID: shared.FirstExternErrorID - 1, Message: "file not found"},
		"file.permission_denied": {ID: shared.FirstExternErrorID - 2, Message: "permission denied"},
		"file.is_directory":      {ID: shared.FirstExternErrorID - 3, Message: "is a directory"},
		"file.failed":            {ID: shared.FirstExternErrorID - 4, Message: "file operation failed"},
		"process.not_found":      {ID: shared.FirstExternErrorID - 5, Message: "command not found"},
		"process.start_failed":   {ID: shared.FirstExternErrorID - 6, Message: "failed to start process"},
		"process.failed":         {ID: shared.FirstExternErrorID - 7, Message: "process failed"},
	}
	assert.Equal(t, expected, Errors())
}

func Test_Functions_WriteKind(t *testing.T) {
	externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, nil)
	require.NoError(t, err)

	expected := ir.MakeKindFunction([]ir.KindInfo{
		ir.MakeKindTuple([]ir.KindInfo{ir.MakeKindNumber(), ir.MakeKindString()}),
		ir.MakeKindUnion([]ir.KindInfo{ir.MakeKindNumber(), ir.MakeKindError()}),
	})
	assert.True(t, ir.IsSameKind(expected, externs["io.write"].Kind))
}

func Test_Functions_Write(t *testing.T) {
	testCases := map[string]struct {
		fileDescriptor float64
		data           string
		expected       any
		stdout         string
		stderr         string
	}{
		"stdout": {
			fileDescriptor: 1,
			data:           "hello",
			expected:       shared.UnionValue{Tag: 0, Value: float64(5)},
			stdout:         "hello",
		},
		"stderr": {
			fileDescriptor: 2,
			data:           "oops",
			expected:       shared.UnionValue{Tag: 0, Value: float64(4)},
			stderr:         "oops",
		},
		"counts_bytes": {
			fileDescriptor: 1,
			data:           "é",
			expected:       shared.UnionValue{Tag: 0, Value: float64(2)},
			stdout:         "é",
		},
		"invalid_file_descriptor": {
			fileDescriptor: 7,
			data:           "x",
			expected:       writeFailedError("invalid file descriptor: 7"),
		},
		"fractional_file_descriptor": {
			fileDescriptor: 1.5,
			data:           "x",
			expected:       writeFailedError("invalid file descriptor: 1.5"),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			externs, err := Functions(&stdout, &stderr, nil)
			require.NoError(t, err)

			actual := externs["io.write"].Call([]any{tc.fileDescriptor, tc.data})
			assert.Equal(t, tc.expected, actual)
			assert.Equal(t, tc.stdout, stdout.String())
			assert.Equal(t, tc.stderr, stderr.String())
		})
	}
}

func Test_Functions_WriteFails(t *testing.T) {
	externs, err := Functions(failingWriter{}, failingWriter{}, nil)
	require.NoError(t, err)

	actual := externs["io.write"].Call([]any{float64(1), "x"})
	assert.Equal(t, writeFailedError("disk full"), actual)
}

func Test_Functions_FileKinds(t *testing.T) {
	externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, nil)
	require.NoError(t, err)

	pathAndData := ir.MakeKindTuple([]ir.KindInfo{ir.MakeKindString(), ir.MakeKindString()})
	testCases := map[string]ir.KindInfo{
		"file.read":   ir.MakeKindFunction([]ir.KindInfo{ir.MakeKindString(), ir.MakeKindUnion([]ir.KindInfo{ir.MakeKindString(), ir.MakeKindError()})}),
		"file.write":  ir.MakeKindFunction([]ir.KindInfo{pathAndData, ir.MakeKindUnion([]ir.KindInfo{ir.MakeKindNumber(), ir.MakeKindError()})}),
		"file.append": ir.MakeKindFunction([]ir.KindInfo{pathAndData, ir.MakeKindUnion([]ir.KindInfo{ir.MakeKindNumber(), ir.MakeKindError()})}),
		"file.exists": ir.MakeKindFunction([]ir.KindInfo{ir.MakeKindString(), ir.MakeKindUnion([]ir.KindInfo{ir.MakeKindBool(), ir.MakeKindError()})}),
		"file.delete": ir.MakeKindFunction([]ir.KindInfo{ir.MakeKindString(), ir.MakeKindUnion([]ir.KindInfo{ir.MakeKindNone(), ir.MakeKindError()})}),
	}

	for name, expected := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.True(t, ir.IsSameKind(expected, externs[name].Kind))
		})
	}
}

func Test_Functions_File(t *testing.T) {
	testCases := map[string]struct {
		createFile   bool
		existingFile string
		extern       string
		arg          func(dir string) any
		expected     func(dir string) any
		contents     string
		exists       bool
	}{
		"read": {
			createFile:   true,
			existingFile: "hello",
			extern:       "file.read",
			arg:          func(dir string) any { return filepath.Join(dir, "a.txt") },
			expected:     func(dir string) any { return shared.UnionValue{Tag: 0, Value: "hello"} },
			contents:     "hello",
			exists:       true,
		},
		"read_empty": {
			createFile: true,
			extern:     "file.read",
			arg:        func(dir string) any { return filepath.Join(dir, "a.txt") },
			expected:   func(dir string) any { return shared.UnionValue{Tag: 0, Value: ""} },
			exists:     true,
		},
		"read_missing": {
			extern: "file.read",
			arg:    func(dir string) any { return filepath.Join(dir, "missing.txt") },
			expected: func(dir string) any {
				return externErrorValue(FileNotFoundErrorName, filepath.Join(dir, "missing.txt"))
			},
		},
		"read_directory": {
			extern:   "file.read",
			arg:      func(dir string) any { return dir },
			expected: func(dir string) any { return externErrorValue(FileIsDirectoryErrorName, dir) },
		},
		"read_through_file": {
			createFile:   true,
			existingFile: "x",
			extern:       "file.read",
			arg:          func(dir string) any { return filepath.Join(dir, "a.txt", "b.txt") },
			expected: func(dir string) any {
				return externErrorValue(FileFailedErrorName, filepath.Join(dir, "a.txt", "b.txt"))
			},
			contents: "x",
			exists:   true,
		},
		"read_nul_in_path": {
			extern:   "file.read",
			arg:      func(dir string) any { return dir + "/a\x00.txt" },
			expected: func(dir string) any { return externErrorValue(FileFailedErrorName, dir+"/a\x00.txt") },
		},
		"write_creates": {
			extern:   "file.write",
			arg:      func(dir string) any { return []any{filepath.Join(dir, "a.txt"), "hello"} },
			expected: func(dir string) any { return shared.UnionValue{Tag: 0, Value: float64(5)} },
			contents: "hello",
			exists:   true,
		},
		"write_truncates": {
			createFile:   true,
			existingFile: "old contents",
			extern:       "file.write",
			arg:          func(dir string) any { return []any{filepath.Join(dir, "a.txt"), "new"} },
			expected:     func(dir string) any { return shared.UnionValue{Tag: 0, Value: float64(3)} },
			contents:     "new",
			exists:       true,
		},
		"write_counts_bytes": {
			extern:   "file.write",
			arg:      func(dir string) any { return []any{filepath.Join(dir, "a.txt"), "é"} },
			expected: func(dir string) any { return shared.UnionValue{Tag: 0, Value: float64(2)} },
			contents: "é",
			exists:   true,
		},
		"write_directory": {
			extern:   "file.write",
			arg:      func(dir string) any { return []any{dir, "x"} },
			expected: func(dir string) any { return externErrorValue(FileIsDirectoryErrorName, dir) },
		},
		"write_missing_parent": {
			extern: "file.write",
			arg:    func(dir string) any { return []any{filepath.Join(dir, "missing", "a.txt"), "x"} },
			expected: func(dir string) any {
				return externErrorValue(FileNotFoundErrorName, filepath.Join(dir, "missing", "a.txt"))
			},
		},
		"append_creates": {
			extern:   "file.append",
			arg:      func(dir string) any { return []any{filepath.Join(dir, "a.txt"), "hello"} },
			expected: func(dir string) any { return shared.UnionValue{Tag: 0, Value: float64(5)} },
			contents: "hello",
			exists:   true,
		},
		"append_appends": {
			createFile:   true,
			existingFile: "hello",
			extern:       "file.append",
			arg:          func(dir string) any { return []any{filepath.Join(dir, "a.txt"), " world"} },
			expected:     func(dir string) any { return shared.UnionValue{Tag: 0, Value: float64(6)} },
			contents:     "hello world",
			exists:       true,
		},
		"append_directory": {
			extern:   "file.append",
			arg:      func(dir string) any { return []any{dir, "x"} },
			expected: func(dir string) any { return externErrorValue(FileIsDirectoryErrorName, dir) },
		},
		"exists_true": {
			createFile:   true,
			existingFile: "x",
			extern:       "file.exists",
			arg:          func(dir string) any { return filepath.Join(dir, "a.txt") },
			expected:     func(dir string) any { return shared.UnionValue{Tag: 0, Value: true} },
			contents:     "x",
			exists:       true,
		},
		"exists_false": {
			extern:   "file.exists",
			arg:      func(dir string) any { return filepath.Join(dir, "a.txt") },
			expected: func(dir string) any { return shared.UnionValue{Tag: 0, Value: false} },
		},
		"exists_directory": {
			extern:   "file.exists",
			arg:      func(dir string) any { return dir },
			expected: func(dir string) any { return shared.UnionValue{Tag: 0, Value: true} },
		},
		"exists_through_file": {
			createFile:   true,
			existingFile: "x",
			extern:       "file.exists",
			arg:          func(dir string) any { return filepath.Join(dir, "a.txt", "b.txt") },
			expected: func(dir string) any {
				return externErrorValue(FileFailedErrorName, filepath.Join(dir, "a.txt", "b.txt"))
			},
			contents: "x",
			exists:   true,
		},
		"delete": {
			createFile:   true,
			existingFile: "x",
			extern:       "file.delete",
			arg:          func(dir string) any { return filepath.Join(dir, "a.txt") },
			expected:     func(dir string) any { return shared.UnionValue{Tag: 0, Value: shared.NoneValue{}} },
		},
		"delete_missing": {
			extern:   "file.delete",
			arg:      func(dir string) any { return filepath.Join(dir, "a.txt") },
			expected: func(dir string) any { return externErrorValue(FileNotFoundErrorName, filepath.Join(dir, "a.txt")) },
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			filePath := filepath.Join(dir, "a.txt")
			if tc.createFile {
				require.NoError(t, os.WriteFile(filePath, []byte(tc.existingFile), 0o644))
			}

			externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, nil)
			require.NoError(t, err)

			actual := externs[tc.extern].Call(tc.arg(dir))
			assert.Equal(t, tc.expected(dir), actual)

			contents, err := os.ReadFile(filePath)
			if tc.exists {
				require.NoError(t, err)
				assert.Equal(t, tc.contents, string(contents))
			} else {
				assert.True(t, errors.Is(err, os.ErrNotExist))
			}
		})
	}
}

func Test_Functions_FilePermissionDenied(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permissions are not enforced for root")
	}

	dir := t.TempDir()
	filePath := filepath.Join(dir, "a.txt")
	require.NoError(t, os.WriteFile(filePath, []byte("x"), 0o000))

	externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, nil)
	require.NoError(t, err)

	expected := externErrorValue(FilePermissionDeniedErrorName, filePath)
	assert.Equal(t, expected, externs["file.read"].Call(filePath))
	assert.Equal(t, expected, externs["file.write"].Call([]any{filePath, "y"}))
	assert.Equal(t, expected, externs["file.append"].Call([]any{filePath, "y"}))
}

func Test_Functions_EnvKinds(t *testing.T) {
	externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, nil)
	require.NoError(t, err)

	testCases := map[string]ir.KindInfo{
		"env.args": ir.MakeKindFunction([]ir.KindInfo{ir.MakeKindList(ir.MakeKindString())}),
		"env.get":  ir.MakeKindFunction([]ir.KindInfo{ir.MakeKindString(), ir.MakeKindUnion([]ir.KindInfo{ir.MakeKindString(), ir.MakeKindNone()})}),
	}

	for name, expected := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.True(t, ir.IsSameKind(expected, externs[name].Kind))
		})
	}
}

func Test_Functions_EnvArgs(t *testing.T) {
	testCases := map[string]struct {
		args     []string
		expected any
	}{
		"none":     {args: nil, expected: []any{}},
		"multiple": {args: []string{"a", "b"}, expected: []any{"a", "b"}},
		"space":    {args: []string{"b c"}, expected: []any{"b c"}},
		"unicode":  {args: []string{"é"}, expected: []any{"é"}},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, tc.args)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, externs["env.args"].Call(nil))
		})
	}
}

func Test_Functions_EnvGet(t *testing.T) {
	t.Setenv("TARN_TEST_SET", "value")
	t.Setenv("TARN_TEST_EMPTY", "")
	require.NoError(t, os.Unsetenv("TARN_TEST_UNSET"))

	none := shared.UnionValue{Tag: 1, Value: shared.NoneValue{}}
	testCases := map[string]struct {
		name     string
		expected any
	}{
		"set":          {name: "TARN_TEST_SET", expected: shared.UnionValue{Tag: 0, Value: "value"}},
		"empty_value":  {name: "TARN_TEST_EMPTY", expected: shared.UnionValue{Tag: 0, Value: ""}},
		"unset":        {name: "TARN_TEST_UNSET", expected: none},
		"empty_name":   {name: "", expected: none},
		"contains_eq":  {name: "TARN_TEST_SET=value", expected: none},
		"contains_nul": {name: "TARN_TEST_SET\x00", expected: none},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, externs["env.get"].Call(tc.name))
		})
	}
}

func Test_Functions_ProcessAndTimeKinds(t *testing.T) {
	externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, nil)
	require.NoError(t, err)

	testCases := map[string]ir.KindInfo{
		"process.run": ir.MakeKindFunction([]ir.KindInfo{
			ir.MakeKindTuple([]ir.KindInfo{ir.MakeKindString(), ir.MakeKindList(ir.MakeKindString())}),
			ir.MakeKindUnion([]ir.KindInfo{ir.MakeKindString(), ir.MakeKindError()}),
		}),
		"time.unix_micro": ir.MakeKindFunction([]ir.KindInfo{ir.MakeKindNumber()}),
	}

	for name, expected := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.True(t, ir.IsSameKind(expected, externs[name].Kind))
		})
	}
}

func Test_Functions_ProcessRun(t *testing.T) {
	testCases := map[string]struct {
		command  string
		args     []any
		expected any
	}{
		"stdout": {
			command:  "sh",
			args:     []any{"-c", "printf 'hello world'"},
			expected: shared.UnionValue{Tag: 0, Value: "hello world"},
		},
		"no_args": {
			command:  "true",
			args:     []any{},
			expected: shared.UnionValue{Tag: 0, Value: ""},
		},
		"ignores_stderr_on_success": {
			command:  "sh",
			args:     []any{"-c", "printf out; printf err >&2"},
			expected: shared.UnionValue{Tag: 0, Value: "out"},
		},
		"non_zero_exit": {
			command:  "sh",
			args:     []any{"-c", "printf out; printf oops >&2; exit 3"},
			expected: externErrorValue(ProcessFailedErrorName, "oops"),
		},
		"not_found": {
			command:  "tarn-command-that-does-not-exist",
			args:     []any{},
			expected: externErrorValue(ProcessNotFoundErrorName, "tarn-command-that-does-not-exist"),
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, externs["process.run"].Call([]any{tc.command, tc.args}))
		})
	}
}

func Test_Functions_TimeUnixMicro(t *testing.T) {
	externs, err := Functions(&bytes.Buffer{}, &bytes.Buffer{}, nil)
	require.NoError(t, err)

	before := float64(time.Now().UnixMicro())
	actual := externs["time.unix_micro"].Call(nil).(float64)
	after := float64(time.Now().UnixMicro())

	assert.LessOrEqual(t, before, actual)
	assert.LessOrEqual(t, actual, after)
	assert.Equal(t, actual, math.Trunc(actual))
}
