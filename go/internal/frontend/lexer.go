package frontend

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"unicode"

	"github.com/fletcharoo/tarn/go/internal/shared"
)

type tokenType int

func (t tokenType) String() string {
	s, ok := TokenTypeStringMap[t]
	if !ok {
		return TokenTypeStringMap[TokenType_Undefined]
	}
	return s
}

const (
	TokenType_Undefined tokenType = iota
	TokenType_EOF
	TokenType_Label
	TokenType_StringLiteral
	TokenType_NumberLiteral
	TokenType_BoolTrue
	TokenType_BoolFalse
	TokenType_Plus
	TokenType_Hyphen
	TokenType_Asterisk
	TokenType_ForwardSlash
	TokenType_DoubleForwardSlash
	TokenType_Percent
	TokenType_DoublePercent
	TokenType_Caret
	TokenType_OpenParan
	TokenType_CloseParan
	TokenType_OpenBracket
	TokenType_CloseBracket
	TokenType_OpenBrace
	TokenType_CloseBrace
	TokenType_Comma
	TokenType_Period
	TokenType_Colon
	TokenType_DoubleColon
	TokenType_Equal
	TokenType_DoubleEqual
	TokenType_NotEqual
	TokenType_GreaterThan
	TokenType_GreaterThanEqual
	TokenType_LessThan
	TokenType_LessThanEqual
	TokenType_Concat
	TokenType_Mutable
	TokenType_OpenListIndex
	TokenType_Newline
	TokenType_Semicolon
	TokenType_Match
	TokenType_Underscore
	TokenType_Each
	TokenType_While
	TokenType_In
	TokenType_To
	TokenType_Or
	TokenType_And
	TokenType_Not
	TokenType_With
	TokenType_Use
	TokenType_Embed
	TokenType_Arrow
	TokenType_Question
	TokenType_Extern
	TokenType_Public
	TokenType_Break
	TokenType_When
	TokenType_Spawn
	TokenType_StringPart
	TokenType_StringEnd
	TokenType_PlusEqual
	TokenType_HyphenEqual
	TokenType_AsteriskEqual
	TokenType_ForwardSlashEqual
	TokenType_DoubleForwardSlashEqual
	TokenType_PercentEqual
	TokenType_DoublePercentEqual
	TokenType_ConcatEqual
	TokenType_DoublePlus
	TokenType_DoubleHyphen
)

type Token struct {
	Type  tokenType
	Value string
	start int
	end   int
	shared.Position
}

func (t Token) String() string {
	return t.Type.String() + ": " + t.Value
}

var (
	TokenTypeStringMap map[tokenType]string = map[tokenType]string{
		TokenType_Undefined:               "Undefined",
		TokenType_EOF:                     "EOF",
		TokenType_Label:                   "Label",
		TokenType_StringLiteral:           "String",
		TokenType_NumberLiteral:           "Number",
		TokenType_BoolTrue:                "BoolTrue",
		TokenType_BoolFalse:               "BoolFalse",
		TokenType_Plus:                    "Plus",
		TokenType_Hyphen:                  "Hyphen",
		TokenType_Asterisk:                "Asterisk",
		TokenType_ForwardSlash:            "ForwardSlash",
		TokenType_DoubleForwardSlash:      "DoubleForwardSlash",
		TokenType_Percent:                 "Percent",
		TokenType_DoublePercent:           "DoublePercent",
		TokenType_Caret:                   "Caret",
		TokenType_OpenParan:               "OpenParan",
		TokenType_CloseParan:              "CloseParan",
		TokenType_OpenBracket:             "OpenBracket",
		TokenType_CloseBracket:            "CloseBracket",
		TokenType_OpenBrace:               "OpenBrace",
		TokenType_CloseBrace:              "CloseBrace",
		TokenType_Comma:                   "Comma",
		TokenType_Period:                  "Period",
		TokenType_Colon:                   "Colon",
		TokenType_DoubleColon:             "DoubleColon",
		TokenType_Equal:                   "Equal",
		TokenType_DoubleEqual:             "DoubleEqual",
		TokenType_NotEqual:                "NotEqual",
		TokenType_GreaterThan:             "GreaterThan",
		TokenType_GreaterThanEqual:        "GreaterThanEqual",
		TokenType_LessThan:                "LessThan",
		TokenType_LessThanEqual:           "LessThanEqual",
		TokenType_Mutable:                 "Mutable",
		TokenType_OpenListIndex:           "OpenListIndex",
		TokenType_Newline:                 "Newline",
		TokenType_Semicolon:               "Semicolon",
		TokenType_Match:                   "Match",
		TokenType_Underscore:              "Underscore",
		TokenType_Each:                    "Each",
		TokenType_While:                   "While",
		TokenType_In:                      "In",
		TokenType_To:                      "To",
		TokenType_Or:                      "Or",
		TokenType_And:                     "And",
		TokenType_Not:                     "Not",
		TokenType_With:                    "With",
		TokenType_Use:                     "Use",
		TokenType_Embed:                   "Embed",
		TokenType_Arrow:                   "Arrow",
		TokenType_Question:                "Question",
		TokenType_Extern:                  "Extern",
		TokenType_Public:                  "Public",
		TokenType_Break:                   "Break",
		TokenType_When:                    "When",
		TokenType_Spawn:                   "Spawn",
		TokenType_StringPart:              "StringPart",
		TokenType_StringEnd:               "StringEnd",
		TokenType_PlusEqual:               "PlusEqual",
		TokenType_HyphenEqual:             "HyphenEqual",
		TokenType_AsteriskEqual:           "AsteriskEqual",
		TokenType_ForwardSlashEqual:       "ForwardSlashEqual",
		TokenType_DoubleForwardSlashEqual: "DoubleForwardSlashEqual",
		TokenType_PercentEqual:            "PercentEqual",
		TokenType_DoublePercentEqual:      "DoublePercentEqual",
		TokenType_ConcatEqual:             "ConcatEqual",
		TokenType_DoublePlus:              "DoublePlus",
		TokenType_DoubleHyphen:            "DoubleHyphen",
	}

	TokenTypeSymbolMap map[string]Token = map[string]Token{
		"+":   {Type: TokenType_Plus},
		"+=":  {Type: TokenType_PlusEqual},
		"++":  {Type: TokenType_DoublePlus},
		"-":   {Type: TokenType_Hyphen},
		"-=":  {Type: TokenType_HyphenEqual},
		"--":  {Type: TokenType_DoubleHyphen},
		"*":   {Type: TokenType_Asterisk},
		"*=":  {Type: TokenType_AsteriskEqual},
		"/":   {Type: TokenType_ForwardSlash},
		"/=":  {Type: TokenType_ForwardSlashEqual},
		"//":  {Type: TokenType_DoubleForwardSlash},
		"//=": {Type: TokenType_DoubleForwardSlashEqual},
		"%":   {Type: TokenType_Percent},
		"%=":  {Type: TokenType_PercentEqual},
		"%%":  {Type: TokenType_DoublePercent},
		"%%=": {Type: TokenType_DoublePercentEqual},
		"^":   {Type: TokenType_Caret},
		"(":   {Type: TokenType_OpenParan},
		")":   {Type: TokenType_CloseParan},
		"[":   {Type: TokenType_OpenBracket},
		"]":   {Type: TokenType_CloseBracket},
		"{":   {Type: TokenType_OpenBrace},
		"}":   {Type: TokenType_CloseBrace},
		",":   {Type: TokenType_Comma},
		".":   {Type: TokenType_Period},
		":":   {Type: TokenType_Colon},
		"::":  {Type: TokenType_DoubleColon},
		";":   {Type: TokenType_Semicolon},
		"=":   {Type: TokenType_Equal},
		"==":  {Type: TokenType_DoubleEqual},
		"!=":  {Type: TokenType_NotEqual},
		">":   {Type: TokenType_GreaterThan},
		">=":  {Type: TokenType_GreaterThanEqual},
		"<":   {Type: TokenType_LessThan},
		"<=":  {Type: TokenType_LessThanEqual},
		"..":  {Type: TokenType_Concat},
		"..=": {Type: TokenType_ConcatEqual},
		".(":  {Type: TokenType_OpenListIndex},
		"->":  {Type: TokenType_Arrow},
		"?":   {Type: TokenType_Question},
	}

	TokenTypeKeywords map[string]Token = map[string]Token{
		"true":    {Type: TokenType_BoolTrue},
		"false":   {Type: TokenType_BoolFalse},
		"mutable": {Type: TokenType_Mutable},
		"match":   {Type: TokenType_Match},
		"_":       {Type: TokenType_Underscore},
		"each":    {Type: TokenType_Each},
		"while":   {Type: TokenType_While},
		"in":      {Type: TokenType_In},
		"to":      {Type: TokenType_To},
		"or":      {Type: TokenType_Or},
		"and":     {Type: TokenType_And},
		"not":     {Type: TokenType_Not},
		"with":    {Type: TokenType_With},
		"use":     {Type: TokenType_Use},
		"embed":   {Type: TokenType_Embed},
		"extern":  {Type: TokenType_Extern},
		"public":  {Type: TokenType_Public},
		"break":   {Type: TokenType_Break},
		"when":    {Type: TokenType_When},
		"spawn":   {Type: TokenType_Spawn},
	}

	ErrInvalidRune      = errors.New("invalid rune")
	ErrNumberHasDecimal = errors.New("number already has a decimal")
)

func isLabelStartRune(r rune) bool {
	return unicode.IsLetter(r) || r == '_'
}

func isLabelRune(r rune) bool {
	return unicode.IsNumber(r) || isLabelStartRune(r)
}

func NewLexer(input string) *Lexer {
	runes := []rune(input)
	lineStarts := []int{0}
	for i, r := range runes {
		if r == '\n' {
			lineStarts = append(lineStarts, i+1)
		}
	}

	return &Lexer{
		input:      runes,
		lineStarts: lineStarts,
	}
}

type Lexer struct {
	input                    []rune
	index                    int
	buf                      *Token
	interpolationParenDepths []int
	path                     string
	lineStarts               []int
	tokenStart               int
}

func (l *Lexer) getRune() (rune, error) {
	if l.index >= len(l.input) {
		return 0, io.EOF
	}

	r := l.input[l.index]
	l.index++
	return r, nil
}

func (l *Lexer) peekRune() (rune, error) {
	if l.index >= len(l.input) {
		return 0, io.EOF
	}

	return l.input[l.index], nil
}

func (l *Lexer) positionAt(index int) shared.Position {
	line, isLineStart := slices.BinarySearch(l.lineStarts, index)
	if !isLineStart {
		line--
	}

	return shared.Position{Path: l.path, Line: line + 1, Column: index - l.lineStarts[line] + 1}
}

func (l *Lexer) GetToken() (Token, error) {
	if l.buf != nil {
		tok := *l.buf
		l.buf = nil
		return tok, nil
	}

	tok, err := l.readToken()
	tok.start = l.tokenStart
	tok.end = l.index
	tok.Position = l.positionAt(l.tokenStart)
	return tok, err
}

func (l *Lexer) readToken() (Token, error) {
	tok := Token{}
	var r rune
	var err error
	var ok bool

	for {
		l.tokenStart = l.index
		r, err = l.peekRune()
		if err == io.EOF {
			return Token{Type: TokenType_EOF}, nil
		}

		if err != nil {
			return Token{}, err
		}

		if r == '\n' || r == '\r' {
			l.skipWhitespace()
			if next, err := l.peekRune(); err == nil && next == ':' {
				continue
			}
			return Token{Type: TokenType_Newline}, nil
		}

		if unicode.IsSpace(r) {
			l.index++
			continue
		}

		if r == '#' {
			if err = l.skipComments(); err != nil {
				return Token{}, err
			}
			continue
		}

		if unicode.IsNumber(r) {
			return l.getTokenNumber()
		}

		if isLabelStartRune(r) {
			return l.getTokenLabel()
		}

		if r == '"' {
			l.index++
			return l.getTokenString(TokenType_StringLiteral)
		}

		if r == '-' && l.index+1 < len(l.input) && unicode.IsNumber(l.input[l.index+1]) {
			l.index++
			tok, err = l.getTokenNumber()
			tok.Value = "-" + tok.Value
			return tok, err
		}

		tok, ok = l.getSymbol()
		if ok {
			return l.trackInterpolation(tok)
		}

		return Token{}, fmt.Errorf("%w: %s", ErrInvalidRune, string(r))
	}
}

func (l *Lexer) skipWhitespace() {
	for l.index < len(l.input) && (unicode.IsSpace(l.input[l.index]) || l.input[l.index] == '#') {
		if l.input[l.index] == '#' {
			l.skipComments()
			continue
		}
		l.index++
	}
}

func (l *Lexer) getTokenNumber() (Token, error) {
	tok := Token{
		Type: TokenType_NumberLiteral,
	}

	var r rune
	var err error
	hasDecimalPoint := false

	for {
		r, err = l.peekRune()
		if err == io.EOF {
			return tok, nil
		}

		if err != nil {
			return Token{}, err
		}

		if unicode.IsNumber(r) {
			l.index++
			tok.Value += string(r)
			continue
		}

		if r == '.' {
			if hasDecimalPoint {
				return Token{}, ErrNumberHasDecimal
			}

			l.index++
			tok.Value += string(r)
			hasDecimalPoint = true
			continue
		}

		return tok, nil
	}
}

func (l *Lexer) getTokenLabel() (Token, error) {
	tok := Token{
		Type: TokenType_Label,
	}
	var r rune
	var err error

	for {
		r, err = l.peekRune()
		if err == io.EOF {
			break
		}

		if err != nil {
			return Token{}, err
		}

		if isLabelRune(r) {
			l.index++
			tok.Value += string(r)
			continue
		}

		break
	}

	if t, ok := TokenTypeKeywords[tok.Value]; ok {
		tok = t
	}

	return tok, nil
}

func (l *Lexer) trackInterpolation(tok Token) (Token, error) {
	open := len(l.interpolationParenDepths)
	if open == 0 {
		return tok, nil
	}

	switch tok.Type {
	case TokenType_OpenParan, TokenType_OpenListIndex:
		l.interpolationParenDepths[open-1]++
	case TokenType_CloseParan:
		if l.interpolationParenDepths[open-1] == 0 {
			l.interpolationParenDepths = l.interpolationParenDepths[:open-1]
			return l.getTokenString(TokenType_StringEnd)
		}
		l.interpolationParenDepths[open-1]--
	}

	return tok, nil
}

func (l *Lexer) getTokenString(closingType tokenType) (Token, error) {
	tok := Token{
		Type: closingType,
	}
	var r rune
	var err error

	for {
		r, err = l.getRune()

		if err == io.EOF {
			return Token{}, shared.ErrUnexpectedEOF
		}

		if err != nil {
			return Token{}, err
		}

		if r == '"' {
			break
		}

		if next, err := l.peekRune(); r == '%' && err == nil && next == '(' {
			l.index++
			l.interpolationParenDepths = append(l.interpolationParenDepths, 0)
			tok.Type = TokenType_StringPart
			break
		}

		if r == '\\' {
			r, err = l.getEscapedRune()
			if err != nil {
				return Token{}, err
			}
		}

		tok.Value += string(r)
	}

	return tok, nil
}

func (l *Lexer) getEscapedRune() (rune, error) {
	r, err := l.getRune()
	if err == io.EOF {
		return 0, shared.ErrUnexpectedEOF
	}

	if err != nil {
		return 0, err
	}

	decoded, ok := shared.DecodeEscape(r)
	if !ok {
		return 0, shared.ErrInvalidEscape
	}

	return decoded, nil
}

func (l *Lexer) getSymbol() (Token, bool) {
	for n := 3; n >= 1; n-- {
		if l.index+n > len(l.input) {
			continue
		}

		s := string(l.input[l.index : l.index+n])
		if tok, ok := TokenTypeSymbolMap[s]; ok {
			l.index += n
			return tok, true
		}
	}

	return Token{}, false
}

func (l *Lexer) skipComments() error {
	for {
		r, err := l.peekRune()
		if err == io.EOF {
			break
		}

		if err != nil {
			return errors.Join(errors.New("unexpected error"), err)
		}

		if r == '\n' || r == '\r' {
			break
		}

		l.index++
	}

	return nil
}
