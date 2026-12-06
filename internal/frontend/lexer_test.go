package frontend

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_New(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected []rune
	}{
		"empty_string":     {"", []rune{}},
		"single_character": {"a", []rune{'a'}},
		"simple_string":    {"hello", []rune{'h', 'e', 'l', 'l', 'o'}},
		"unicode_string":   {"héllo", []rune{'h', 'é', 'l', 'l', 'o'}},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			lexer := NewLexer(tc.input)
			assert.Equal(t, tc.expected, lexer.input, "input runes aren't correct", tc.input)
			assert.Equal(t, 0, lexer.index, "lexer.index should initialise index to 0")
			assert.Nil(t, lexer.buf, "lexer.buf should be nil")
		})
	}
}

func Test_isLabelStartRune(t *testing.T) {
	testCases := map[string]struct {
		r        rune
		expected bool
	}{
		"letter_lowercase": {'a', true},
		"letter_uppercase": {'A', true},
		"letter_unicode":   {'é', true},
		"underscore":       {'_', true},
		"number":           {'1', false},
		"symbol":           {'*', false},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			result := isLabelStartRune(tc.r)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func Test_isLabelRune(t *testing.T) {
	testCases := map[string]struct {
		r        rune
		expected bool
	}{
		"letter_lowercase": {'a', true},
		"letter_uppercase": {'A', true},
		"letter_unicode":   {'é', true},
		"underscore":       {'_', true},
		"number":           {'1', true},
		"symbol":           {'*', false},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			result := isLabelRune(tc.r)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func Test_GetToken(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected Token
	}{
		// EOF
		"empty": {
			input: "",
			expected: Token{
				Type: TokenType_EOF,
			},
		},
		"whitespace": {
			input: "   \t\r\n",
			expected: Token{
				Type: TokenType_EOF,
			},
		},

		// Label
		"label_simple": {
			input: "var",
			expected: Token{
				Type:  TokenType_Label,
				Value: "var",
			},
		},
		"label_start_underscore": {
			input: "_var",
			expected: Token{
				Type:  TokenType_Label,
				Value: "_var",
			},
		},
		"label_end_underscore": {
			input: "var_",
			expected: Token{
				Type:  TokenType_Label,
				Value: "var_",
			},
		},
		"label_with_number": {
			input: "var123",
			expected: Token{
				Type:  TokenType_Label,
				Value: "var123",
			},
		},
		"label_unicode": {
			input: "vér",
			expected: Token{
				Type:  TokenType_Label,
				Value: "vér",
			},
		},

		// Number
		"number_simple": {
			input: "123",
			expected: Token{
				Type:  TokenType_NumberLiteral,
				Value: "123",
			},
		},
		"number_decimal": {
			input: "123.456",
			expected: Token{
				Type:  TokenType_NumberLiteral,
				Value: "123.456",
			},
		},

		// String
		"string_simple": {
			input: `"hello"`,
			expected: Token{
				Type:  TokenType_StringLiteral,
				Value: "hello",
			},
		},
		"string_with_space": {
			input: `"hello world"`,
			expected: Token{
				Type:  TokenType_StringLiteral,
				Value: "hello world",
			},
		},
		"string_with_symbols": {
			input: `"hello123!@#$%^&*()-="`,
			expected: Token{
				Type:  TokenType_StringLiteral,
				Value: "hello123!@#$%^&*()-=",
			},
		},

		// Bool
		"bool_true": {
			input: "true",
			expected: Token{
				Type:  TokenType_BoolTrue,
				Value: "true",
			},
		},
		"bool_false": {
			input: "false",
			expected: Token{
				Type:  TokenType_BoolFalse,
				Value: "false",
			},
		},

		// Symbols
		"plus": {
			input: "+",
			expected: Token{
				Type: TokenType_Plus,
			},
		},
		"hyphen": {
			input: "-",
			expected: Token{
				Type: TokenType_Hyphen,
			},
		},
		"asterisk": {
			input: "*",
			expected: Token{
				Type: TokenType_Asterisk,
			},
		},
		"forward_slash": {
			input: "/",
			expected: Token{
				Type: TokenType_ForwardSlash,
			},
		},
		"open_paran": {
			input: "(",
			expected: Token{
				Type: TokenType_OpenParan,
			},
		},
		"close_paran": {
			input: ")",
			expected: Token{
				Type: TokenType_CloseParan,
			},
		},
		"open_bracket": {
			input: "[",
			expected: Token{
				Type: TokenType_OpenBracket,
			},
		},
		"close_bracket": {
			input: "]",
			expected: Token{
				Type: TokenType_CloseBracket,
			},
		},
		"open_brace": {
			input: "{",
			expected: Token{
				Type: TokenType_OpenBrace,
			},
		},
		"close_brace": {
			input: "}",
			expected: Token{
				Type: TokenType_CloseBrace,
			},
		},
		"comma": {
			input: ",",
			expected: Token{
				Type: TokenType_Comma,
			},
		},
		"period": {
			input: ".",
			expected: Token{
				Type: TokenType_Period,
			},
		},
		"colon": {
			input: ":",
			expected: Token{
				Type: TokenType_Colon,
			},
		},
		"equal": {
			input: "=",
			expected: Token{
				Type: TokenType_Equal,
			},
		},
		"double_equal": {
			input: "==",
			expected: Token{
				Type: TokenType_DoubleEqual,
			},
		},
		"not_equal": {
			input: "!=",
			expected: Token{
				Type: TokenType_NotEqual,
			},
		},
		"greater_than": {
			input: ">",
			expected: Token{
				Type: TokenType_GreaterThan,
			},
		},
		"greater_than_equal": {
			input: ">=",
			expected: Token{
				Type: TokenType_GreaterThanEqual,
			},
		},
		"less_than": {
			input: "<",
			expected: Token{
				Type: TokenType_LessThan,
			},
		},
		"less_than_equal": {
			input: "<=",
			expected: Token{
				Type: TokenType_LessThanEqual,
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			lexer := NewLexer(tc.input)
			token, err := lexer.GetToken()
			require.Nil(t, err)
			assert.Equal(t, tc.expected, token)

			token, err = lexer.GetToken()
			require.NoError(t, err)
			assert.Equal(t, Token{Type: TokenType_EOF}, token)
		})
	}
}

func Test_GetToken_Error(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected error
	}{
		"invalid_rune": {
			input:    "@",
			expected: errInvalidRune,
		},
		"incomplete_string": {
			input:    `"hello world`,
			expected: errUnexpectedEOF,
		},
		"double_decimal": {
			input:    "123.456.789",
			expected: errNumberHasDecimal,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			lexer := NewLexer(tc.input)
			_, err := lexer.GetToken()
			assert.ErrorIs(t, err, tc.expected)
		})
	}
}
