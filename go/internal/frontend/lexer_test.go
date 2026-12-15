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
