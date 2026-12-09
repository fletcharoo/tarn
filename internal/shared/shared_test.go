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
		"union":         {input: UnionValue{Tag: 1, Value: float64(1)}},
		"union_of_list": {input: UnionValue{Tag: 0, Value: []any{float64(1)}}},
		"union_in_list": {input: []any{UnionValue{Tag: 0, Value: "a"}}},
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

func Test_DeepCopy_UnionIndependent(t *testing.T) {
	original := UnionValue{Tag: 0, Value: []any{float64(1)}}

	result, ok := DeepCopy(original).(UnionValue)
	require.True(t, ok)

	result.Value.([]any)[0] = float64(100)

	assert.Equal(t, UnionValue{Tag: 0, Value: []any{float64(1)}}, original)
	assert.Equal(t, UnionValue{Tag: 0, Value: []any{float64(100)}}, result)
}

func Test_DeepEqual(t *testing.T) {
	testCases := map[string]struct {
		a        any
		b        any
		expected bool
	}{
		"same_number": {
			a:        float64(1),
			b:        float64(1),
			expected: true,
		},
		"different_number": {
			a:        float64(1),
			b:        float64(2),
			expected: false,
		},
		"same_string": {
			a:        "a",
			b:        "a",
			expected: true,
		},
		"same_bool": {
			a:        true,
			b:        true,
			expected: true,
		},
		"different_kinds": {
			a:        float64(1),
			b:        "1",
			expected: false,
		},
		"nil_and_empty_slice": {
			a:        []any(nil),
			b:        []any{},
			expected: true,
		},
		"same_slice": {
			a:        []any{float64(1), "a"},
			b:        []any{float64(1), "a"},
			expected: true,
		},
		"different_length": {
			a:        []any{float64(1)},
			b:        []any{float64(1), float64(2)},
			expected: false,
		},
		"different_element": {
			a:        []any{float64(1), float64(2)},
			b:        []any{float64(1), float64(3)},
			expected: false,
		},
		"slice_and_scalar": {
			a:        []any{float64(1)},
			b:        float64(1),
			expected: false,
		},
		"same_nested": {
			a:        []any{[]any{"x"}, []any{float64(1)}},
			b:        []any{[]any{"x"}, []any{float64(1)}},
			expected: true,
		},
		"different_nested": {
			a:        []any{[]any{"x"}},
			b:        []any{[]any{"y"}},
			expected: false,
		},
		"same_union": {
			a:        UnionValue{Tag: 0, Value: "a"},
			b:        UnionValue{Tag: 0, Value: "a"},
			expected: true,
		},
		"different_union_tag": {
			a:        UnionValue{Tag: 0, Value: float64(1)},
			b:        UnionValue{Tag: 1, Value: float64(1)},
			expected: false,
		},
		"different_union_value": {
			a:        UnionValue{Tag: 0, Value: "a"},
			b:        UnionValue{Tag: 0, Value: "b"},
			expected: false,
		},
		"same_union_of_list": {
			a:        UnionValue{Tag: 0, Value: []any{float64(1)}},
			b:        UnionValue{Tag: 0, Value: []any{float64(1)}},
			expected: true,
		},
		"different_union_of_list": {
			a:        UnionValue{Tag: 0, Value: []any{float64(1)}},
			b:        UnionValue{Tag: 0, Value: []any{float64(2)}},
			expected: false,
		},
		"union_and_scalar": {
			a:        UnionValue{Tag: 0, Value: "a"},
			b:        "a",
			expected: false,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, DeepEqual(tc.a, tc.b))
		})
	}
}
