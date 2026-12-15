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
