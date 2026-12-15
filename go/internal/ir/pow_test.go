package ir

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_power_SpecialCases(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	testCases := map[string]struct {
		x        float64
		y        float64
		expected float64
	}{
		"zero_exponent":                     {x: 5, y: 0, expected: 1},
		"nan_to_zero":                       {x: math.NaN(), y: 0, expected: 1},
		"one_to_nan":                        {x: 1, y: math.NaN(), expected: 1},
		"exponent_one":                      {x: 7.5, y: 1, expected: 7.5},
		"nan_base":                          {x: math.NaN(), y: 2, expected: math.NaN()},
		"nan_exponent":                      {x: 2, y: math.NaN(), expected: math.NaN()},
		"zero_to_negative_odd":              {x: 0, y: -1, expected: math.Inf(1)},
		"negative_zero_to_negative_odd":     {x: negativeZero, y: -1, expected: math.Inf(-1)},
		"zero_to_negative_even":             {x: negativeZero, y: -2, expected: math.Inf(1)},
		"negative_zero_to_positive_odd":     {x: negativeZero, y: 3, expected: negativeZero},
		"negative_zero_to_positive_even":    {x: negativeZero, y: 2, expected: 0},
		"negative_zero_to_half":             {x: negativeZero, y: 0.5, expected: 0},
		"negative_one_to_infinity":          {x: -1, y: math.Inf(1), expected: 1},
		"large_to_infinity":                 {x: 2, y: math.Inf(1), expected: math.Inf(1)},
		"large_to_negative_infinity":        {x: 2, y: math.Inf(-1), expected: 0},
		"small_to_infinity":                 {x: 0.5, y: math.Inf(1), expected: 0},
		"small_to_negative_infinity":        {x: 0.5, y: math.Inf(-1), expected: math.Inf(1)},
		"infinity_to_positive":              {x: math.Inf(1), y: 2, expected: math.Inf(1)},
		"infinity_to_negative":              {x: math.Inf(1), y: -2, expected: 0},
		"negative_infinity_to_odd":          {x: math.Inf(-1), y: 3, expected: math.Inf(-1)},
		"negative_infinity_to_negative_odd": {x: math.Inf(-1), y: -3, expected: negativeZero},
		"negative_infinity_to_half":         {x: math.Inf(-1), y: 0.5, expected: math.Inf(1)},
		"negative_base_fractional":          {x: -8, y: 1.5, expected: math.NaN()},
		"negative_base_odd":                 {x: -2, y: 3, expected: -8},
		"negative_base_even":                {x: -2, y: 4, expected: 16},
		"integer":                           {x: 2, y: 10, expected: 1024},
		"negative_integer":                  {x: 2, y: -2, expected: 0.25},
		"half_is_sqrt":                      {x: 2, y: 0.5, expected: math.Sqrt(2)},
		"negative_half":                     {x: 4, y: -0.5, expected: 0.5},
		"overflow":                          {x: 10, y: 400, expected: math.Inf(1)},
		"underflow":                         {x: 10, y: -400, expected: 0},
		"huge_even_exponent":                {x: -1, y: 1 << 63, expected: 1},
		"smallest_subnormal":                {x: 2, y: -1074, expected: math.Float64frombits(1)},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			actual := power(tc.x, tc.y)
			if math.IsNaN(tc.expected) {
				assert.True(t, math.IsNaN(actual))
				return
			}
			assert.Equal(t, math.Float64bits(tc.expected), math.Float64bits(actual))
		})
	}
}

func Test_power_ExactBits(t *testing.T) {
	testCases := map[string]struct {
		x        float64
		y        float64
		expected uint64
	}{
		"two_to_one_and_a_half":    {x: 2, y: 1.5, expected: 0x4006a09e667f3bcc},
		"ten_to_fraction":          {x: 10, y: 0.3, expected: 0x3fffec982d5bb8b0},
		"differs_from_amd64_pow":   {x: 3.7, y: 2.2, expected: 0x4031c8dab7831d81},
		"half_to_negative":         {x: 0.5, y: -3.3, expected: 0x4023b2c47bff8328},
		"large_result":             {x: 123.456, y: 7.89, expected: 0x435c37e53d5e93d1},
		"near_one_to_large":        {x: 1.0000001, y: 1e7, expected: 0x4005bf0a7907b07f},
		"cube_root":                {x: 7, y: 1.0 / 3, expected: 0x3ffe9b5dba58189d},
		"tiny_base":                {x: 1e-300, y: 0.5000001, expected: 0x20ca2f70de4709f0},
		"fraction_and_big_integer": {x: 2.5, y: 100.25, expected: 0x4836fee5778b4129},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, math.Float64bits(power(tc.x, tc.y)))
		})
	}
}
