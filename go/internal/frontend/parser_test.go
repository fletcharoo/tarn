package frontend

import (
	"errors"
	"testing"

	"github.com/fletcharoo/tarn/go/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Parser_While(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected Expr
	}{
		"simple": {
			input: "while ready [\n\tstep()\n]",
			expected: While{
				Position:  shared.Position{Line: 1, Column: 1},
				Condition: VariableReturn{Position: shared.Position{Line: 1, Column: 7}, Label: "ready"},
				Body: []Expr{
					Call{
						Position: shared.Position{Line: 2, Column: 2},
						Target:   VariableReturn{Position: shared.Position{Line: 2, Column: 2}, Label: "step"},
					},
				},
			},
		},
		"compound_condition_with_break": {
			input: "while a and b [ break ]",
			expected: While{
				Position: shared.Position{Line: 1, Column: 1},
				Condition: Operation{
					Position:     shared.Position{Line: 1, Column: 9},
					OperatorType: TokenType_And,
					Left:         VariableReturn{Position: shared.Position{Line: 1, Column: 7}, Label: "a"},
					Right:        VariableReturn{Position: shared.Position{Line: 1, Column: 13}, Label: "b"},
				},
				Body: []Expr{
					Break{Position: shared.Position{Line: 1, Column: 17}},
				},
			},
		},
		"nested_while": {
			input: "while a [\n\twhile b []\n]",
			expected: While{
				Position:  shared.Position{Line: 1, Column: 1},
				Condition: VariableReturn{Position: shared.Position{Line: 1, Column: 7}, Label: "a"},
				Body: []Expr{
					While{
						Position:  shared.Position{Line: 2, Column: 2},
						Condition: VariableReturn{Position: shared.Position{Line: 2, Column: 8}, Label: "b"},
					},
				},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			block, err := Parse(NewLexer(tc.input))
			require.NoError(t, err)
			require.Len(t, block.Expressions, 1)
			assert.Equal(t, tc.expected, block.Expressions[0])
		})
	}
}

func Test_Parser_MatchGuardBodyNextLine(t *testing.T) {
	input := "match [\n\tf(x)\n\t(\n\t\ty = 2\n\t\ty\n\t)\n]"
	block, err := Parse(NewLexer(input))
	require.NoError(t, err)
	require.Len(t, block.Expressions, 1)
	assert.Equal(t, Match{
		Position: shared.Position{Line: 1, Column: 1},
		Arms: []MatchArm{{
			Position: shared.Position{Line: 2, Column: 2},
			Pattern: Call{
				Position: shared.Position{Line: 2, Column: 2},
				Target:   VariableReturn{Position: shared.Position{Line: 2, Column: 2}, Label: "f"},
				Args:     []Expr{VariableReturn{Position: shared.Position{Line: 2, Column: 4}, Label: "x"}},
			},
			Body: BlockEval{
				Position: shared.Position{Line: 3, Column: 2},
				Expressions: []Expr{
					VariableAssign{
						Position: shared.Position{Line: 4, Column: 3},
						Label:    "y",
						Value:    NumberLiteral{Position: shared.Position{Line: 4, Column: 7}, Value: 2},
					},
					VariableReturn{Position: shared.Position{Line: 5, Column: 3}, Label: "y"},
				},
			},
		}},
	}, block.Expressions[0])
}

func Test_Parser_SuccessPropagate(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected Expr
	}{
		"standalone_bang": {
			input: "x!",
			expected: SuccessPropagate{
				Position: shared.Position{Line: 1, Column: 2},
				Value:    VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "x"},
			},
		},
		"bang_after_call": {
			input: "f(x)!",
			expected: SuccessPropagate{
				Position: shared.Position{Line: 1, Column: 5},
				Value: Call{
					Position: shared.Position{Line: 1, Column: 1},
					Target:   VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "f"},
					Args:     []Expr{VariableReturn{Position: shared.Position{Line: 1, Column: 3}, Label: "x"}},
				},
			},
		},
		"bang_before_call": {
			input: "x!()",
			expected: Call{
				Position: shared.Position{Line: 1, Column: 1},
				Target: SuccessPropagate{
					Position: shared.Position{Line: 1, Column: 2},
					Value:    VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "x"},
				},
			},
		},
		"bang_chain": {
			input: "x!!",
			expected: SuccessPropagate{
				Position: shared.Position{Line: 1, Column: 3},
				Value: SuccessPropagate{
					Position: shared.Position{Line: 1, Column: 2},
					Value:    VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "x"},
				},
			},
		},
		"bang_then_question": {
			input: "x!?",
			expected: ErrorPropagate{
				Position: shared.Position{Line: 1, Column: 3},
				Value: SuccessPropagate{
					Position: shared.Position{Line: 1, Column: 2},
					Value:    VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "x"},
				},
			},
		},
		"question_then_bang": {
			input: "x?!",
			expected: SuccessPropagate{
				Position: shared.Position{Line: 1, Column: 3},
				Value: ErrorPropagate{
					Position: shared.Position{Line: 1, Column: 2},
					Value:    VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "x"},
				},
			},
		},
		"bang_around_field_access": {
			input: "x!.y!",
			expected: SuccessPropagate{
				Position: shared.Position{Line: 1, Column: 5},
				Value: FieldAccess{
					Position: shared.Position{Line: 1, Column: 3},
					Target: SuccessPropagate{
						Position: shared.Position{Line: 1, Column: 2},
						Value:    VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "x"},
					},
					Field: "y",
				},
			},
		},
		"bang_after_pipe": {
			input: "x:f()!",
			expected: SuccessPropagate{
				Position: shared.Position{Line: 1, Column: 6},
				Value: Call{
					Position: shared.Position{Line: 1, Column: 3},
					Target:   VariableReturn{Position: shared.Position{Line: 1, Column: 3}, Label: "f"},
					Args:     []Expr{VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "x"}},
				},
			},
		},
		"bang_in_parentheses": {
			input: "(x!)!",
			expected: SuccessPropagate{
				Position: shared.Position{Line: 1, Column: 5},
				Value: BlockEval{
					Position: shared.Position{Line: 1, Column: 1},
					Expressions: []Expr{
						SuccessPropagate{
							Position: shared.Position{Line: 1, Column: 3},
							Value:    VariableReturn{Position: shared.Position{Line: 1, Column: 2}, Label: "x"},
						},
					},
				},
			},
		},
		"bang_under_not": {
			input: "not x!",
			expected: Not{
				Position: shared.Position{Line: 1, Column: 1},
				Value: SuccessPropagate{
					Position: shared.Position{Line: 1, Column: 6},
					Value:    VariableReturn{Position: shared.Position{Line: 1, Column: 5}, Label: "x"},
				},
			},
		},
		"not_equal_still_compares": {
			input: "a != b",
			expected: Operation{
				Position:     shared.Position{Line: 1, Column: 3},
				OperatorType: TokenType_NotEqual,
				Left:         VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "a"},
				Right:        VariableReturn{Position: shared.Position{Line: 1, Column: 6}, Label: "b"},
			},
		},
		"bang_then_not_equal": {
			input: "a!!=b",
			expected: Operation{
				Position:     shared.Position{Line: 1, Column: 3},
				OperatorType: TokenType_NotEqual,
				Left: SuccessPropagate{
					Position: shared.Position{Line: 1, Column: 2},
					Value:    VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "a"},
				},
				Right: VariableReturn{Position: shared.Position{Line: 1, Column: 5}, Label: "b"},
			},
		},
		"bang_positions_across_lines": {
			input: "x!\n\ty!",
			expected: SuccessPropagate{
				Position: shared.Position{Line: 2, Column: 3},
				Value:    VariableReturn{Position: shared.Position{Line: 2, Column: 2}, Label: "y"},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			block, err := Parse(NewLexer(tc.input))
			require.NoError(t, err)
			require.NotEmpty(t, block.Expressions)
			assert.Equal(t, tc.expected, block.Expressions[len(block.Expressions)-1])
		})
	}
}

func Test_Parser_SuccessPropagateMalformed(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected error
		position shared.Position
	}{
		"prefix_bang": {
			input:    "!x",
			expected: shared.ErrUnexpectedToken,
			position: shared.Position{Line: 1, Column: 1},
		},
		"lone_bang": {
			input:    "!",
			expected: shared.ErrUnexpectedToken,
			position: shared.Position{Line: 1, Column: 1},
		},
		"bang_before_operator": {
			input:    "! = 1",
			expected: shared.ErrUnexpectedToken,
			position: shared.Position{Line: 1, Column: 1},
		},
		"bang_assignment": {
			input:    "x! = 1",
			expected: shared.ErrInvalidAssignment,
			position: shared.Position{Line: 1, Column: 7},
		},
		"missing_not_equal_operand": {
			input:    "x != ",
			expected: shared.ErrUnexpectedToken,
			position: shared.Position{Line: 1, Column: 6},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(NewLexer(tc.input))
			require.ErrorIs(t, err, tc.expected)
			var positioned shared.PositionError
			require.True(t, errors.As(err, &positioned))
			assert.Equal(t, tc.position, positioned.Position)
		})
	}
}

func Test_Parser_WhileMalformed(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected error
		position shared.Position
	}{
		"missing_condition": {
			input:    "while",
			expected: shared.ErrUnexpectedToken,
			position: shared.Position{Line: 1, Column: 6},
		},
		"missing_body": {
			input:    "while ready",
			expected: shared.ErrUnexpectedToken,
			position: shared.Position{Line: 1, Column: 12},
		},
		"invalid_condition": {
			input:    "while )",
			expected: shared.ErrUnexpectedToken,
			position: shared.Position{Line: 1, Column: 7},
		},
		"missing_close_bracket": {
			input:    "while true [\n\t1\n",
			expected: shared.ErrMissingBlockCloseToken,
			position: shared.Position{Line: 3, Column: 1},
		},
		"reserved_keyword_as_label": {
			input:    "while = 1",
			expected: shared.ErrUnexpectedToken,
			position: shared.Position{Line: 1, Column: 7},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(NewLexer(tc.input))
			require.ErrorIs(t, err, tc.expected)
			var positioned shared.PositionError
			require.True(t, errors.As(err, &positioned))
			assert.Equal(t, tc.position, positioned.Position)
		})
	}
}
