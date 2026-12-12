package core

import (
	"bytes"
	"errors"
	"testing"

	"github.com/fletcharoo/tarn/internal/ir"
	"github.com/fletcharoo/tarn/internal/shared"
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

func Test_Errors(t *testing.T) {
	expected := map[string]shared.ExternError{
		"io.write_failed": {ID: shared.FirstExternErrorID, Message: "failed to write"},
	}
	assert.Equal(t, expected, Errors())
}

func Test_Externs_WriteKind(t *testing.T) {
	externs, err := Externs(&bytes.Buffer{}, &bytes.Buffer{})
	require.NoError(t, err)

	expected := ir.MakeKindFunction([]ir.KindInfo{
		ir.MakeKindTuple([]ir.KindInfo{ir.MakeKindNumber(), ir.MakeKindString()}),
		ir.MakeKindUnion([]ir.KindInfo{ir.MakeKindNumber(), ir.MakeKindError()}),
	})
	assert.True(t, ir.IsSameKind(expected, externs["io.write"].Kind))
}

func Test_Externs_Write(t *testing.T) {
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
			externs, err := Externs(&stdout, &stderr)
			require.NoError(t, err)

			actual := externs["io.write"].Call([]any{tc.fileDescriptor, tc.data})
			assert.Equal(t, tc.expected, actual)
			assert.Equal(t, tc.stdout, stdout.String())
			assert.Equal(t, tc.stderr, stderr.String())
		})
	}
}

func Test_Externs_WriteFails(t *testing.T) {
	externs, err := Externs(failingWriter{}, failingWriter{})
	require.NoError(t, err)

	actual := externs["io.write"].Call([]any{float64(1), "x"})
	assert.Equal(t, writeFailedError("disk full"), actual)
}
