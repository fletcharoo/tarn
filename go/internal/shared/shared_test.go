package shared

import (
	"math"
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
		"same_none": {
			a:        NoneValue{},
			b:        NoneValue{},
			expected: true,
		},
		"none_and_empty_list": {
			a:        NoneValue{},
			b:        []any{},
			expected: false,
		},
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

func testMap(pairs ...any) MapValue {
	m := NewMapValue()
	for i := 0; i < len(pairs); i += 2 {
		m = MapSet(m, pairs[i], pairs[i+1])
	}
	return m
}

func Test_MapKey_Distinct(t *testing.T) {
	testCases := map[string]struct {
		a any
		b any
	}{
		"number_and_string":     {a: float64(1), b: "1"},
		"union_tags":            {a: UnionValue{Tag: 0, Value: float64(1)}, b: UnionValue{Tag: 1, Value: "1"}},
		"string_with_separator": {a: []any{"a:", "b"}, b: []any{"a", ":b"}},
		"nested_lists":          {a: []any{[]any{"a"}, "b"}, b: []any{[]any{"a", "b"}}},
		"true_and_false":        {a: true, b: false},
		"empty_and_nested":      {a: []any{}, b: []any{[]any{}}},
		"enum_and_number":       {a: 1, b: float64(1)},
		"enum_cases":            {a: 0, b: 1},
		"none_and_false":        {a: NoneValue{}, b: false},
		"none_and_empty_list":   {a: NoneValue{}, b: []any{}},
		"none_and_empty_string": {a: NoneValue{}, b: ""},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			a, ok := MapKey(tc.a)
			require.True(t, ok)
			b, ok := MapKey(tc.b)
			require.True(t, ok)
			assert.NotEqual(t, a, b)
		})
	}
}

func Test_MapKey_None(t *testing.T) {
	a, ok := MapKey(NoneValue{})
	require.True(t, ok)
	b, ok := MapKey(NoneValue{})
	require.True(t, ok)
	assert.Equal(t, a, b)
}

func Test_MapKey_NegativeZero(t *testing.T) {
	zero, ok := MapKey(float64(0))
	require.True(t, ok)
	negativeZero, ok := MapKey(math.Copysign(0, -1))
	require.True(t, ok)
	assert.Equal(t, zero, negativeZero)
}

func Test_MapKey_NaN(t *testing.T) {
	_, ok := MapKey(math.NaN())
	assert.False(t, ok)
	_, ok = MapKey([]any{float64(1), math.NaN()})
	assert.False(t, ok)
}

func Test_MapSet(t *testing.T) {
	m := testMap("a", float64(1), "b", float64(2))
	m = MapSet(m, "a", float64(3))
	m = MapSet(m, "c", float64(4))

	assert.Equal(t, []any{"a", "b", "c"}, m.Keys)
	assert.Equal(t, []any{float64(3), float64(2), float64(4)}, m.Values)

	index, found := MapFind(m, "c")
	assert.True(t, found)
	assert.Equal(t, 2, index)

	_, found = MapFind(m, "z")
	assert.False(t, found)
}

func Test_MapSet_NaN(t *testing.T) {
	assert.PanicsWithValue(t, ProgramPanic{Message: MapKeyNaN}, func() {
		MapSet(NewMapValue(), math.NaN(), float64(1))
	})
}

func Test_DeepCopy_MapIndependent(t *testing.T) {
	original := testMap("a", []any{float64(1)})

	result, ok := DeepCopy(original).(MapValue)
	require.True(t, ok)

	result = MapSet(result, "b", []any{float64(2)})
	result.Values[0].([]any)[0] = float64(100)

	assert.Equal(t, testMap("a", []any{float64(1)}), original)
	assert.Equal(t, testMap("a", []any{float64(100)}, "b", []any{float64(2)}), result)
}

func Test_DeepEqual_Map(t *testing.T) {
	testCases := map[string]struct {
		a        any
		b        any
		expected bool
	}{
		"same_order":      {a: testMap("a", float64(1), "b", float64(2)), b: testMap("a", float64(1), "b", float64(2)), expected: true},
		"different_order": {a: testMap("a", float64(1), "b", float64(2)), b: testMap("b", float64(2), "a", float64(1)), expected: true},
		"different_value": {a: testMap("a", float64(1)), b: testMap("a", float64(2)), expected: false},
		"different_key":   {a: testMap("a", float64(1)), b: testMap("b", float64(1)), expected: false},
		"different_size":  {a: testMap("a", float64(1)), b: testMap("a", float64(1), "b", float64(2)), expected: false},
		"empty":           {a: NewMapValue(), b: NewMapValue(), expected: true},
		"map_and_list":    {a: NewMapValue(), b: []any{}, expected: false},
		"nested_values":   {a: testMap("a", []any{"x"}), b: testMap("a", []any{"x"}), expected: true},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, DeepEqual(tc.a, tc.b))
		})
	}
}

func Test_BuiltinErrorIDs(t *testing.T) {
	assert.Less(t, FirstExternErrorID, InvalidNumberErrorID)
}

func Test_DecodeEscape(t *testing.T) {
	testCases := map[string]struct {
		input    rune
		expected rune
	}{
		"newline":         {input: 'n', expected: '\n'},
		"carriage_return": {input: 'r', expected: '\r'},
		"tab":             {input: 't', expected: '\t'},
		"quote":           {input: '"', expected: '"'},
		"backslash":       {input: '\\', expected: '\\'},
		"percent":         {input: '%', expected: '%'},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			decoded, ok := DecodeEscape(tc.input)
			require.True(t, ok)
			assert.Equal(t, tc.expected, decoded)
		})
	}
}

func Test_DecodeEscape_Invalid(t *testing.T) {
	for _, r := range []rune{'q', '0', 'u', '\'', ' ', '\n'} {
		_, ok := DecodeEscape(r)
		assert.False(t, ok, string(r))
	}
}

func Test_EscapeString(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected string
	}{
		"plain":           {input: "hello", expected: `hello`},
		"newline":         {input: "a\nb", expected: `a\nb`},
		"carriage_return": {input: "a\rb", expected: `a\rb`},
		"tab":             {input: "a\tb", expected: `a\tb`},
		"quote":           {input: `a"b`, expected: `a\"b`},
		"backslash":       {input: `a\b`, expected: `a\\b`},
		"backslash_n":     {input: `\n`, expected: `\\n`},
		"multibyte":       {input: "é\n", expected: `é\n`},
		"interpolation":   {input: "a%(b", expected: `a\%(b`},
		"percent_alone":   {input: "100% (%", expected: `100% (%`},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, EscapeString(tc.input))
		})
	}
}
