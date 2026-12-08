package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_DeepCopy(t *testing.T) {
	testCases := map[string]struct {
		input any
	}{
		"nil":           {input: nil},
		"number":        {input: float64(1)},
		"string":        {input: "hello"},
		"nil_slice":     {input: []any(nil)},
		"empty_slice":   {input: []any{}},
		"flat_slice":    {input: []any{float64(1), float64(2), float64(3)}},
		"string_slice":  {input: []any{"a", "b"}},
		"nested_slice":  {input: []any{[]any{float64(1)}, []any{float64(2), float64(3)}}},
		"deeply_nested": {input: []any{[]any{[]any{"deep"}}}},
		"tuple_in_list": {input: []any{[]any{float64(1), "a"}, []any{float64(2), "b"}}},
		"empty_in_list": {input: []any{[]any{}, []any{float64(1)}}},
		"nil_in_list":   {input: []any{nil, []any(nil)}},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			result := DeepCopy(tc.input)
			assert.Equal(t, tc.input, result)
		})
	}
}

func Test_DeepCopy_Independent(t *testing.T) {
	original := []any{float64(1), []any{float64(2), []any{"x"}}}

	result, ok := DeepCopy(original).([]any)
	require.True(t, ok)

	result[0] = float64(100)
	result[1].([]any)[0] = float64(200)
	result[1].([]any)[1].([]any)[0] = "y"

	assert.Equal(t, []any{float64(1), []any{float64(2), []any{"x"}}}, original)
	assert.Equal(t, []any{float64(100), []any{float64(200), []any{"y"}}}, result)
}
