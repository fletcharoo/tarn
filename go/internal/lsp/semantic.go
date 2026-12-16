package lsp

import (
	"sort"

	"github.com/fletcharoo/tarn/go/internal/frontend"
)

type rawSemanticToken struct {
	start    int
	end      int
	typeName string
}

var builtinTypeNames = map[string]bool{
	"number":   true,
	"string":   true,
	"bool":     true,
	"error":    true,
	"list":     true,
	"tuple":    true,
	"map":      true,
	"record":   true,
	"enum":     true,
	"function": true,
	"none":     true,
	"routine":  true,
}

func semanticTokenTypeIndex(name string) int {
	for i, candidate := range semanticTokenTypes {
		if candidate == name {
			return i
		}
	}
	return tokenTypeVariable
}

func semanticTokens(content string) []int {
	return semanticTokensWithCompanion(content, "")
}

func semanticTokensWithCompanion(content, companion string) []int {
	index := newSourceIndex(content)
	spans, _ := frontend.LexSpans(content)
	syms := collectSymbols(content)
	if companion != "" {
		companionSyms := collectSymbols(companion)
		for name := range companionSyms.typeNames {
			syms.typeNames[name] = true
		}
	}

	var tokens []rawSemanticToken
	var stringSpans [][2]int

	for i, span := range spans {
		tok := span.Token
		if tok.Type == frontend.TokenType_EOF || tok.Type == frontend.TokenType_Newline {
			continue
		}

		typeName := ""
		switch tok.Type {
		case frontend.TokenType_StringLiteral, frontend.TokenType_StringPart, frontend.TokenType_StringEnd:
			typeName = "string"
			stringSpans = append(stringSpans, [2]int{span.Start, span.End})
		case frontend.TokenType_NumberLiteral:
			typeName = "number"
		case frontend.TokenType_BoolTrue, frontend.TokenType_BoolFalse,
			frontend.TokenType_Match, frontend.TokenType_Underscore,
			frontend.TokenType_Each, frontend.TokenType_While,
			frontend.TokenType_In, frontend.TokenType_To,
			frontend.TokenType_Or, frontend.TokenType_And,
			frontend.TokenType_Not, frontend.TokenType_With,
			frontend.TokenType_Use, frontend.TokenType_Embed,
			frontend.TokenType_Extern, frontend.TokenType_Public,
			frontend.TokenType_Break, frontend.TokenType_Spawn,
			frontend.TokenType_Mutable:
			typeName = "keyword"
		case frontend.TokenType_Plus, frontend.TokenType_Hyphen,
			frontend.TokenType_Asterisk, frontend.TokenType_ForwardSlash,
			frontend.TokenType_DoubleForwardSlash, frontend.TokenType_Percent,
			frontend.TokenType_DoublePercent, frontend.TokenType_Caret,
			frontend.TokenType_Concat, frontend.TokenType_Equal,
			frontend.TokenType_DoubleEqual, frontend.TokenType_NotEqual,
			frontend.TokenType_GreaterThan, frontend.TokenType_GreaterThanEqual,
			frontend.TokenType_LessThan, frontend.TokenType_LessThanEqual,
			frontend.TokenType_Arrow, frontend.TokenType_Question,
			frontend.TokenType_Bang, frontend.TokenType_PlusEqual,
			frontend.TokenType_HyphenEqual, frontend.TokenType_AsteriskEqual,
			frontend.TokenType_ForwardSlashEqual, frontend.TokenType_DoubleForwardSlashEqual,
			frontend.TokenType_PercentEqual, frontend.TokenType_DoublePercentEqual,
			frontend.TokenType_ConcatEqual, frontend.TokenType_DoublePlus,
			frontend.TokenType_DoubleHyphen, frontend.TokenType_DoubleColon:
			typeName = "operator"
		case frontend.TokenType_Label:
			if declared, ok := syms.declTypes[span.Start]; ok {
				typeName = declared
			} else if syms.typeNames[tok.Value] || builtinTypeNames[tok.Value] {
				typeName = "type"
			} else if tok.Value == "none" || tok.Value == "method" {
				typeName = "keyword"
			} else if i > 0 && (spans[i-1].Token.Type == frontend.TokenType_Period || spans[i-1].Token.Type == frontend.TokenType_DoubleColon) {
				typeName = "property"
			} else if i+1 < len(spans) && spans[i+1].Token.Type == frontend.TokenType_OpenParan {
				typeName = "function"
			} else {
				typeName = "variable"
			}
		}

		if typeName != "" && span.End > span.Start {
			tokens = append(tokens, rawSemanticToken{start: span.Start, end: span.End, typeName: typeName})
		}
	}

	// Comments are skipped by the lexer; find '#' outside string spans.
	for i := 0; i < len(index.runes); {
		insideString := false
		for _, interval := range stringSpans {
			if i >= interval[0] && i < interval[1] {
				insideString = true
				i = interval[1]
				break
			}
		}
		if insideString {
			continue
		}
		if index.runes[i] == '#' {
			start := i
			for i < len(index.runes) && index.runes[i] != '\n' && index.runes[i] != '\r' {
				i++
			}
			tokens = append(tokens, rawSemanticToken{start: start, end: i, typeName: "comment"})
			continue
		}
		i++
	}

	sort.SliceStable(tokens, func(i, j int) bool {
		if tokens[i].start != tokens[j].start {
			return tokens[i].start < tokens[j].start
		}
		return tokens[i].end < tokens[j].end
	})

	data := []int{}
	prevLine, prevChar := 0, 0
	for _, token := range tokens {
		offset := token.start
		for offset < token.end {
			line := index.lineOf(offset)
			lineEnd := index.lineEnds[line]
			segmentEnd := min(token.end, lineEnd)
			if offset < segmentEnd {
				startPos := index.offsetToLSP(offset)
				length := 0
				for _, r := range index.runes[offset:segmentEnd] {
					length += utf16RuneLen(r)
				}
				if length > 0 {
					deltaLine := startPos.Line - prevLine
					deltaStart := startPos.Character
					if deltaLine == 0 {
						deltaStart -= prevChar
					}
					data = append(data, deltaLine, deltaStart, length, semanticTokenTypeIndex(token.typeName), 0)
					prevLine, prevChar = startPos.Line, startPos.Character
				}
			}
			if segmentEnd >= token.end || line+1 >= len(index.lineStarts) {
				break
			}
			offset = index.lineStarts[line+1]
		}
	}

	return data
}
