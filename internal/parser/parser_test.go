package parser

import (
	"testing"

	"github.com/fletcharoo/tarn/internal/lexer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_peek(t *testing.T) {
	input := "123 label true"
	expected := lexer.Token{
		Type:  lexer.TokenType_NumberLiteral,
		Value: "123",
	}

	l := lexer.New(input)
	p := New(l)
	actual, err := p.peek()
	require.NoError(t, err, "failed first peek")
	assert.Equal(t, expected, actual)

	actual, err = p.peek()
	require.NoError(t, err, "failed second peek")
	assert.Equal(t, expected, actual)

	actual, err = p.peek()
	require.NoError(t, err, "failed third peek")
	assert.Equal(t, expected, actual)
}

func Test_next(t *testing.T) {
	input := "123 label true"
	expected := []lexer.Token{
		{
			Type:  lexer.TokenType_NumberLiteral,
			Value: "123",
		},
		{
			Type:  lexer.TokenType_Label,
			Value: "label",
		},
		{
			Type:  lexer.TokenType_BoolTrue,
			Value: "true",
		},
		{
			Type: lexer.TokenType_EOF,
		},
	}

	l := lexer.New(input)
	p := New(l)

	for i, exp := range expected {
		actual, err := p.next()
		require.NoError(t, err, "failed next %d", i)
		assert.Equal(t, exp, actual)
	}
}

func Test_Parse(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected BlockEval
	}{
		"number_literal": {
			input: "123",
			expected: BlockEval{
				Expressions: []Expr{
					NumberLiteral{
						Value: float64(123),
					},
				},
			},
		},
		"string_literal": {
			input: `"hello world"`,
			expected: BlockEval{
				Expressions: []Expr{
					StringLiteral{
						Value: "hello world",
					},
				},
			},
		},
		"multiple_number_literal": {
			input: "123 456 789",
			expected: BlockEval{
				Expressions: []Expr{
					NumberLiteral{
						Value: float64(123),
					},
					NumberLiteral{
						Value: float64(456),
					},
					NumberLiteral{
						Value: float64(789),
					},
				},
			},
		},
		"addition": {
			input: "123 + 456",
			expected: BlockEval{
				Expressions: []Expr{
					Operation{
						OperatorType: lexer.TokenType_Plus,
						Left: NumberLiteral{
							Value: float64(123),
						},
						Right: NumberLiteral{
							Value: float64(456),
						},
					},
				},
			},
		},
		"subtraction": {
			input: "123 - 456",
			expected: BlockEval{
				Expressions: []Expr{
					Operation{
						OperatorType: lexer.TokenType_Hyphen,
						Left: NumberLiteral{
							Value: float64(123),
						},
						Right: NumberLiteral{
							Value: float64(456),
						},
					},
				},
			},
		},
		"multiplication": {
			input: "123 * 456",
			expected: BlockEval{
				Expressions: []Expr{
					Operation{
						OperatorType: lexer.TokenType_Asterisk,
						Left: NumberLiteral{
							Value: float64(123),
						},
						Right: NumberLiteral{
							Value: float64(456),
						},
					},
				},
			},
		},
		"division": {
			input: "123 / 456",
			expected: BlockEval{
				Expressions: []Expr{
					Operation{
						OperatorType: lexer.TokenType_ForwardSlash,
						Left: NumberLiteral{
							Value: float64(123),
						},
						Right: NumberLiteral{
							Value: float64(456),
						},
					},
				},
			},
		},
		"multiple_operators": {
			input: "123 + 456 * 789 / 012",
			expected: BlockEval{
				Expressions: []Expr{
					Operation{
						OperatorType: lexer.TokenType_ForwardSlash,
						Left: Operation{
							OperatorType: lexer.TokenType_Asterisk,
							Left: Operation{
								OperatorType: lexer.TokenType_Plus,
								Left: NumberLiteral{
									Value: float64(123),
								},
								Right: NumberLiteral{
									Value: float64(456),
								},
							},
							Right: NumberLiteral{
								Value: float64(789),
							},
						},
						Right: NumberLiteral{
							Value: float64(12),
						},
					},
				},
			},
		},
		"block_eval": {
			input: "(123)",
			expected: BlockEval{
				Expressions: []Expr{
					BlockEval{
						Expressions: []Expr{
							NumberLiteral{
								Value: float64(123),
							},
						},
					},
				},
			},
		},
		"block_defer": {
			input: "[123]",
			expected: BlockEval{
				Expressions: []Expr{
					BlockDefer{
						Expressions: []Expr{
							NumberLiteral{
								Value: float64(123),
							},
						},
					},
				},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			l := lexer.New(tc.input)
			p := New(l)
			actual, err := p.Parse()
			require.NoError(t, err)
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_Parse_Error(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected error
	}{
		"unexpected_eof": {
			input:    "123 +",
			expected: errUnexpectedToken,
		},
		"missing_close_paren": {
			input:    "(123",
			expected: errMissingBlockCloserToken,
		},
		"missing_close_bracket": {
			input:    "[123",
			expected: errMissingBlockCloserToken,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			l := lexer.New(tc.input)
			p := New(l)
			_, err := p.Parse()
			require.ErrorIs(t, err, tc.expected)
		})
	}
}
