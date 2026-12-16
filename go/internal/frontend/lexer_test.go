package frontend

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func tokenPositions(t *testing.T, input string) []string {
	lexer := NewLexer(input)
	var positions []string
	for {
		token, err := lexer.GetToken()
		require.NoError(t, err)
		positions = append(positions, fmt.Sprintf("%s %s", token.Position, token.Type))
		if token.Type == TokenType_EOF {
			return positions
		}
	}
}

func Test_Lexer_WhileKeywordBoundaries(t *testing.T) {
	input := "while whilex xwhile while_ while1 while.x"
	expected := []string{
		"1:1 While",
		"1:7 Label",
		"1:14 Label",
		"1:21 Label",
		"1:28 Label",
		"1:35 While",
		"1:40 Period",
		"1:41 Label",
		"1:42 EOF",
	}

	assert.Equal(t, expected, tokenPositions(t, input))
}

func Test_Lexer_Bang(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected []string
	}{
		"standalone": {
			input:    "x!",
			expected: []string{"1:1 Label", "1:2 Bang", "1:3 EOF"},
		},
		"not_equal_is_longest_match": {
			input:    "a!=b",
			expected: []string{"1:1 Label", "1:2 NotEqual", "1:4 Label", "1:5 EOF"},
		},
		"not_equal_spaced": {
			input:    "a != b",
			expected: []string{"1:1 Label", "1:3 NotEqual", "1:6 Label", "1:7 EOF"},
		},
		"bang_then_equal": {
			input:    "a! = b",
			expected: []string{"1:1 Label", "1:2 Bang", "1:4 Equal", "1:6 Label", "1:7 EOF"},
		},
		"bang_bang_equal": {
			input:    "a!!=b",
			expected: []string{"1:1 Label", "1:2 Bang", "1:3 NotEqual", "1:5 Label", "1:6 EOF"},
		},
		"bang_chains_with_question": {
			input:    "x?!x",
			expected: []string{"1:1 Label", "1:2 Question", "1:3 Bang", "1:4 Label", "1:5 EOF"},
		},
		"bang_after_call_and_index": {
			input:    "f(x)!.(0)!",
			expected: []string{"1:1 Label", "1:2 OpenParan", "1:3 Label", "1:4 CloseParan", "1:5 Bang", "1:6 OpenListIndex", "1:8 Number", "1:9 CloseParan", "1:10 Bang", "1:11 EOF"},
		},
		"bang_in_string_and_comment": {
			input:    "\"!\" ! # !\nx",
			expected: []string{"1:1 String", "1:5 Bang", "1:10 Newline", "2:1 Label", "2:2 EOF"},
		},
		"bang_multiline": {
			input:    "x!\n\ty!",
			expected: []string{"1:1 Label", "1:2 Bang", "1:3 Newline", "2:2 Label", "2:3 Bang", "2:4 EOF"},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tokenPositions(t, tc.input))
		})
	}
}

func Test_Lexer_CompoundAssign(t *testing.T) {
	input := "a += b -= c /= d //= e *= f ..= g %= h %%= i"
	expected := []string{
		"1:1 Label",
		"1:3 PlusEqual",
		"1:6 Label",
		"1:8 HyphenEqual",
		"1:11 Label",
		"1:13 ForwardSlashEqual",
		"1:16 Label",
		"1:18 DoubleForwardSlashEqual",
		"1:22 Label",
		"1:24 AsteriskEqual",
		"1:27 Label",
		"1:29 ConcatEqual",
		"1:33 Label",
		"1:35 PercentEqual",
		"1:38 Label",
		"1:40 DoublePercentEqual",
		"1:44 Label",
		"1:45 EOF",
	}

	assert.Equal(t, expected, tokenPositions(t, input))
}

func Test_Lexer_IncrementDecrement(t *testing.T) {
	input := "a++ b-- c ++ d --"
	expected := []string{
		"1:1 Label",
		"1:2 DoublePlus",
		"1:5 Label",
		"1:6 DoubleHyphen",
		"1:9 Label",
		"1:11 DoublePlus",
		"1:14 Label",
		"1:16 DoubleHyphen",
		"1:18 EOF",
	}

	assert.Equal(t, expected, tokenPositions(t, input))
}

func Test_Lexer_Position(t *testing.T) {
	testCases := map[string]struct {
		input    string
		expected []string
	}{
		"empty": {
			input:    "",
			expected: []string{"1:1 EOF"},
		},
		"spaces_and_tabs": {
			input:    "  x\t= -1",
			expected: []string{"1:3 Label", "1:5 Equal", "1:7 Number", "1:9 EOF"},
		},
		"newlines_and_comments": {
			input:    "# first\r\nx # second\n\n  y",
			expected: []string{"1:8 Newline", "2:1 Label", "2:11 Newline", "4:3 Label", "4:4 EOF"},
		},
		"pipe_on_next_line": {
			input:    "x\n\t:f",
			expected: []string{"1:1 Label", "2:2 Colon", "2:3 Label", "2:4 EOF"},
		},
		"multiline_string": {
			input:    "\"a\nb\" x",
			expected: []string{"1:1 String", "2:4 Label", "2:5 EOF"},
		},
		"interpolation": {
			input:    `"a%(b)c" d`,
			expected: []string{"1:1 StringPart", "1:5 Label", "1:6 StringEnd", "1:10 Label", "1:11 EOF"},
		},
		"non_ascii": {
			input:    `"é✓" x`,
			expected: []string{"1:1 String", "1:6 Label", "1:7 EOF"},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tokenPositions(t, tc.input))
		})
	}
}

func Test_Lexer_DoubleColon(t *testing.T) {
	input := "l::getTokenNumber()"
	expected := []string{
		"1:1 Label",
		"1:2 DoubleColon",
		"1:4 Label",
		"1:18 OpenParan",
		"1:19 CloseParan",
		"1:20 EOF",
	}

	assert.Equal(t, expected, tokenPositions(t, input))
}
