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

func Test_Parser_MatchGuardBodyAfterSpace(t *testing.T) {
	input := "match [\n\terr == shared.errEOF (\n\t\tshared.errUnexpectedEOF\n\t)\n\t_ err\n]"
	block, err := Parse(NewLexer(input))
	require.NoError(t, err)
	require.Len(t, block.Expressions, 1)
	match, ok := block.Expressions[0].(Match)
	require.True(t, ok)
	require.Len(t, match.Arms, 2)
	guard, ok := match.Arms[0].Pattern.(Operation)
	require.True(t, ok)
	assert.Equal(t, TokenType_DoubleEqual, guard.OperatorType)
	_, ok = match.Arms[0].Body.(BlockEval)
	assert.True(t, ok)
}

func Test_Parser_CallRequiresNoWhitespaceBeforeParen(t *testing.T) {
	testCases := map[string]struct {
		input    string
		position shared.Position
	}{
		"space": {
			input:    "f ()",
			position: shared.Position{Line: 1, Column: 3},
		},
		"tab": {
			input:    "f\t()",
			position: shared.Position{Line: 1, Column: 3},
		},
		"space_after_field": {
			input:    "f.g ()",
			position: shared.Position{Line: 1, Column: 5},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse(NewLexer(tc.input))
			require.ErrorIs(t, err, shared.ErrUnexpectedToken)
			var positioned shared.PositionError
			require.True(t, errors.As(err, &positioned))
			assert.Equal(t, tc.position, positioned.Position)
		})
	}
}

func Test_Parser_ParenFirstStatementDestructure(t *testing.T) {
	input := "(l, tok = f(l)\n\tbreak)"
	block, err := Parse(NewLexer(input))
	require.NoError(t, err)
	require.Len(t, block.Expressions, 1)
	body, ok := block.Expressions[0].(BlockEval)
	require.True(t, ok)
	require.Len(t, body.Expressions, 2)

	destructure, ok := body.Expressions[0].(DestructureAssign)
	require.True(t, ok)
	assert.Equal(t, shared.Position{Line: 1, Column: 2}, destructure.Position)
	require.Len(t, destructure.Targets, 2)
	assert.Equal(t, "l", destructure.Targets[0].Label)
	assert.Equal(t, "tok", destructure.Targets[1].Label)
	_, ok = destructure.Value.(Call)
	assert.True(t, ok)

	assert.Equal(t, Break{Position: shared.Position{Line: 2, Column: 2}}, body.Expressions[1])
}

func Test_Parser_ParenFirstStatementDestructureUnderscore(t *testing.T) {
	input := "(_, b = (1, 2)\n\tb)"
	block, err := Parse(NewLexer(input))
	require.NoError(t, err)
	require.Len(t, block.Expressions, 1)
	body, ok := block.Expressions[0].(BlockEval)
	require.True(t, ok)
	require.Len(t, body.Expressions, 2)

	destructure, ok := body.Expressions[0].(DestructureAssign)
	require.True(t, ok)
	require.Len(t, destructure.Targets, 2)
	assert.Equal(t, "_", destructure.Targets[0].Label)
	assert.Equal(t, "b", destructure.Targets[1].Label)
}

func Test_Parser_ParenTupleUnchanged(t *testing.T) {
	block, err := Parse(NewLexer("(a, b)"))
	require.NoError(t, err)
	require.Len(t, block.Expressions, 1)
	_, ok := block.Expressions[0].(TupleLiteral)
	assert.True(t, ok)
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

func Test_Parser_CompoundAssign(t *testing.T) {
	testCases := map[string]struct {
		input    string
		operator tokenType
	}{
		"plus":           {input: "a += 1", operator: TokenType_Plus},
		"minus":          {input: "a -= 1", operator: TokenType_Hyphen},
		"multiply":       {input: "a *= 1", operator: TokenType_Asterisk},
		"divide":         {input: "a /= 1", operator: TokenType_ForwardSlash},
		"integer_divide": {input: "a //= 1", operator: TokenType_DoubleForwardSlash},
		"remainder":      {input: "a %= 1", operator: TokenType_Percent},
		"modulo":         {input: "a %%= 1", operator: TokenType_DoublePercent},
		"concat":         {input: `a ..= "hello"`, operator: TokenType_Concat},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			block, err := Parse(NewLexer(tc.input))
			require.NoError(t, err)
			require.Len(t, block.Expressions, 1)
			assign, ok := block.Expressions[0].(VariableAssign)
			require.True(t, ok)
			assert.Equal(t, "a", assign.Label)
			operation, ok := assign.Value.(Operation)
			require.True(t, ok)
			assert.Equal(t, tc.operator, operation.OperatorType)
			assert.Equal(t, VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "a"}, operation.Left)
		})
	}
}

func Test_Parser_IncrementDecrement(t *testing.T) {
	testCases := map[string]struct {
		input    string
		operator tokenType
	}{
		"increment": {input: "a++", operator: TokenType_Plus},
		"decrement": {input: "a--", operator: TokenType_Hyphen},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			block, err := Parse(NewLexer(tc.input))
			require.NoError(t, err)
			require.Len(t, block.Expressions, 1)
			assign, ok := block.Expressions[0].(VariableAssign)
			require.True(t, ok)
			assert.Equal(t, "a", assign.Label)
			operation, ok := assign.Value.(Operation)
			require.True(t, ok)
			assert.Equal(t, tc.operator, operation.OperatorType)
			assert.Equal(t, VariableReturn{Position: shared.Position{Line: 1, Column: 1}, Label: "a"}, operation.Left)
			assert.Equal(t, NumberLiteral{Position: shared.Position{Line: 1, Column: 2}, Value: 1}, operation.Right)
		})
	}
}

func Test_Parser_Lambda(t *testing.T) {
	block, err := Parse(NewLexer("g(function<x number -> number>[x * 2])"))
	require.NoError(t, err)
	require.Len(t, block.Expressions, 1)
	call, ok := block.Expressions[0].(Call)
	require.True(t, ok)
	require.Len(t, call.Args, 1)
	assert.Equal(t, Lambda{
		Position: shared.Position{Line: 1, Column: 3},
		Annotation: TypeAnnotation{
			Name: "function",
			Inputs: []FunctionInput{{
				Name: "x",
				Type: TypeAnnotation{Name: "number"},
			}},
			Outputs: []TypeAnnotation{{Name: "number"}},
		},
		Body: BlockDefer{
			Position: shared.Position{Line: 1, Column: 31},
			Expressions: []Expr{Operation{
				Position:     shared.Position{Line: 1, Column: 34},
				OperatorType: TokenType_Asterisk,
				Left:         VariableReturn{Position: shared.Position{Line: 1, Column: 32}, Label: "x"},
				Right:        NumberLiteral{Position: shared.Position{Line: 1, Column: 36}, Value: 2},
			}},
		},
	}, call.Args[0])
}

func Test_Parser_MethodCall(t *testing.T) {
	block, err := Parse(NewLexer("l, tok = l::getTokenNumber()?"))
	require.NoError(t, err)
	require.Len(t, block.Expressions, 1)

	destructure, ok := block.Expressions[0].(DestructureAssign)
	require.True(t, ok)
	require.Len(t, destructure.Targets, 2)
	assert.Equal(t, "l", destructure.Targets[0].Label)
	assert.Equal(t, "tok", destructure.Targets[1].Label)

	propagate, ok := destructure.Value.(ErrorPropagate)
	require.True(t, ok)
	assert.Equal(t, shared.Position{Line: 1, Column: 29}, propagate.Position)

	method, ok := propagate.Value.(MethodCall)
	require.True(t, ok)
	assert.Equal(t, shared.Position{Line: 1, Column: 10}, method.Position)
	assert.Equal(t, VariableReturn{Position: shared.Position{Line: 1, Column: 10}, Label: "l"}, method.Receiver)
	assert.Equal(t, "getTokenNumber", method.Method)
	assert.Empty(t, method.Args)
}

func Test_Parser_MethodCallArgs(t *testing.T) {
	block, err := Parse(NewLexer("l::add(1, 2)"))
	require.NoError(t, err)
	require.Len(t, block.Expressions, 1)

	method, ok := block.Expressions[0].(MethodCall)
	require.True(t, ok)
	assert.Equal(t, "add", method.Method)
	require.Len(t, method.Args, 2)
	assert.Equal(t, NumberLiteral{Position: shared.Position{Line: 1, Column: 8}, Value: 1}, method.Args[0])
	assert.Equal(t, NumberLiteral{Position: shared.Position{Line: 1, Column: 11}, Value: 2}, method.Args[1])
}

func Test_Parser_MethodCallRequiresNoWhitespaceBeforeParen(t *testing.T) {
	_, err := Parse(NewLexer("l::getTokenNumber ()"))
	require.ErrorIs(t, err, shared.ErrUnexpectedToken)

	var positioned shared.PositionError
	require.True(t, errors.As(err, &positioned))
	assert.Equal(t, shared.Position{Line: 1, Column: 19}, positioned.Position)
}

func Test_Parser_MethodDefinition(t *testing.T) {
	block, err := Parse(NewLexer("getTokenNumber public method<l mutable Lexer -> tuple<Lexer, Token> or error> = [l]"))
	require.NoError(t, err)
	require.Len(t, block.Expressions, 1)

	method, ok := block.Expressions[0].(MethodDefinition)
	require.True(t, ok)
	assert.Equal(t, shared.Position{Line: 1, Column: 1}, method.Position)
	assert.Equal(t, "getTokenNumber", method.Label)
	assert.True(t, method.Public)
	require.Len(t, method.Annotation.Inputs, 1)
	assert.Equal(t, "l", method.Annotation.Inputs[0].Name)
	assert.True(t, method.Annotation.Inputs[0].Mutable)
	assert.Equal(t, TypeAnnotation{Name: "Lexer"}, method.Annotation.Inputs[0].Type)
	require.Len(t, method.Annotation.Outputs, 1)
	require.Len(t, method.Annotation.Outputs[0].Members, 2)
	require.Len(t, method.Body.Expressions, 1)
	assert.Equal(t, VariableReturn{Position: shared.Position{Line: 1, Column: 82}, Label: "l"}, method.Body.Expressions[0])
}
