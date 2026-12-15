package ir

import (
	"fmt"
	"io"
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
	TokenType_Result
	TokenType_Local
	TokenType_Exit
	TokenType_BlockStart
	TokenType_BlockLabel
	TokenType_BlockEnd
	TokenType_RegisterLabel
	TokenType_Add
	TokenType_Sub
	TokenType_Mul
	TokenType_Div
	TokenType_Rem
	TokenType_Mod
	TokenType_IntegerDiv
	TokenType_Power
	TokenType_Concat
	TokenType_Comma
	TokenType_Copy
	TokenType_StringLiteral
	TokenType_StringType
	TokenType_NumberLiteral
	TokenType_NumberType
	TokenType_BoolTrue
	TokenType_BoolFalse
	TokenType_BoolType
	TokenType_LeftPointy
	TokenType_RightPointy
	TokenType_ListType
	TokenType_ListNew
	TokenType_ListAdd
	TokenType_ListSet
	TokenType_ListGet
	TokenType_ListDel
	TokenType_ListSlice
	TokenType_StrGet
	TokenType_StrSet
	TokenType_StrSlice
	TokenType_TupleType
	TokenType_TupleNew
	TokenType_TupleSet
	TokenType_TupleGet
	TokenType_UnionType
	TokenType_UnionSet
	TokenType_UnionGet
	TokenType_UnionIs
	TokenType_Equal
	TokenType_NotEqual
	TokenType_LessThan
	TokenType_LessThanEqual
	TokenType_GreaterThan
	TokenType_GreaterThanEqual
	TokenType_Not
	TokenType_LineLabel
	TokenType_Jump
	TokenType_JumpIf
	TokenType_RecordType
	TokenType_RecordNew
	TokenType_RecordSet
	TokenType_RecordGet
	TokenType_FunctionType
	TokenType_Param
	TokenType_Parent
	TokenType_FunctionNew
	TokenType_Call
	TokenType_OuterGet
	TokenType_OuterSet
	TokenType_TailCall
	TokenType_Unreachable
	TokenType_ToString
	TokenType_ToNumber
	TokenType_Len
	TokenType_Panic
	TokenType_ErrorType
	TokenType_ErrorNew
	TokenType_ErrorConcat
	TokenType_ErrorIs
	TokenType_Extern
	TokenType_MapType
	TokenType_MapNew
	TokenType_MapSet
	TokenType_MapHas
	TokenType_MapGet
	TokenType_MapKeyAt
	TokenType_MapValueAt
	TokenType_Spawn
	TokenType_Wait
	TokenType_EnumType
	TokenType_NoneType
	TokenType_RoutineType
	TokenType_EqualSign
	TokenType_FieldLabel
	TokenType_Identifier
)

var (
	TokenTypeStringMap map[tokenType]string = map[tokenType]string{
		TokenType_Undefined:        "Undefined",
		TokenType_EOF:              "EOF",
		TokenType_Result:           "Result",
		TokenType_Local:            "Local",
		TokenType_Exit:             "Exit",
		TokenType_BlockStart:       "BlockStart",
		TokenType_BlockLabel:       "BlockLabel",
		TokenType_BlockEnd:         "BlockExit",
		TokenType_RegisterLabel:    "RegisterLabel",
		TokenType_Add:              "Add",
		TokenType_Sub:              "Sub",
		TokenType_Mul:              "Mul",
		TokenType_Div:              "Div",
		TokenType_Rem:              "Rem",
		TokenType_Mod:              "Mod",
		TokenType_IntegerDiv:       "IntegerDiv",
		TokenType_Power:            "Power",
		TokenType_Concat:           "Concat",
		TokenType_Comma:            "Comma",
		TokenType_Copy:             "Copy",
		TokenType_StringLiteral:    "StringLiteral",
		TokenType_StringType:       "StringType",
		TokenType_NumberLiteral:    "NumberLiteral",
		TokenType_NumberType:       "NumberType",
		TokenType_BoolTrue:         "BoolTrue",
		TokenType_BoolFalse:        "BoolFalse",
		TokenType_BoolType:         "BoolType",
		TokenType_ListType:         "ListType",
		TokenType_ListNew:          "ListNew",
		TokenType_ListAdd:          "ListAdd",
		TokenType_ListSet:          "ListSet",
		TokenType_ListGet:          "ListGet",
		TokenType_ListDel:          "ListDel",
		TokenType_ListSlice:        "ListSlice",
		TokenType_StrGet:           "StrGet",
		TokenType_StrSet:           "StrSet",
		TokenType_StrSlice:         "StrSlice",
		TokenType_TupleType:        "TupleType",
		TokenType_TupleNew:         "TupleNew",
		TokenType_TupleSet:         "TupleSet",
		TokenType_TupleGet:         "TupleGet",
		TokenType_UnionType:        "UnionType",
		TokenType_UnionSet:         "UnionSet",
		TokenType_UnionGet:         "UnionGet",
		TokenType_UnionIs:          "UnionIs",
		TokenType_Equal:            "Equal",
		TokenType_NotEqual:         "NotEqual",
		TokenType_LessThan:         "LessThan",
		TokenType_LessThanEqual:    "LessThanEqual",
		TokenType_GreaterThan:      "GreaterThan",
		TokenType_GreaterThanEqual: "GreaterThanEqual",
		TokenType_Not:              "Not",
		TokenType_LineLabel:        "LineLabel",
		TokenType_Jump:             "Jump",
		TokenType_JumpIf:           "JumpIf",
		TokenType_RecordType:       "RecordType",
		TokenType_RecordNew:        "RecordNew",
		TokenType_RecordSet:        "RecordSet",
		TokenType_RecordGet:        "RecordGet",
		TokenType_FunctionType:     "FunctionType",
		TokenType_Param:            "Param",
		TokenType_Parent:           "Parent",
		TokenType_FunctionNew:      "FunctionNew",
		TokenType_Call:             "Call",
		TokenType_OuterGet:         "OuterGet",
		TokenType_OuterSet:         "OuterSet",
		TokenType_TailCall:         "TailCall",
		TokenType_Unreachable:      "Unreachable",
		TokenType_ToString:         "ToString",
		TokenType_ToNumber:         "ToNumber",
		TokenType_Len:              "Len",
		TokenType_Panic:            "Panic",
		TokenType_ErrorType:        "ErrorType",
		TokenType_ErrorNew:         "ErrorNew",
		TokenType_ErrorConcat:      "ErrorConcat",
		TokenType_ErrorIs:          "ErrorIs",
		TokenType_Extern:           "Extern",
		TokenType_MapType:          "MapType",
		TokenType_MapNew:           "MapNew",
		TokenType_MapSet:           "MapSet",
		TokenType_MapHas:           "MapHas",
		TokenType_MapGet:           "MapGet",
		TokenType_MapKeyAt:         "MapKeyAt",
		TokenType_MapValueAt:       "MapValueAt",
		TokenType_Spawn:            "Spawn",
		TokenType_Wait:             "Wait",
		TokenType_EnumType:         "EnumType",
		TokenType_NoneType:         "NoneType",
		TokenType_RoutineType:      "RoutineType",
		TokenType_EqualSign:        "EqualSign",
		TokenType_FieldLabel:       "FieldLabel",
		TokenType_Identifier:       "Identifier",
	}

	TokenTypeKeywords map[string]Token = map[string]Token{
		"result":      {Type: TokenType_Result},
		"local":       {Type: TokenType_Local},
		"exit":        {Type: TokenType_Exit},
		"start":       {Type: TokenType_BlockStart},
		"end":         {Type: TokenType_BlockEnd},
		"add":         {Type: TokenType_Add},
		"sub":         {Type: TokenType_Sub},
		"mul":         {Type: TokenType_Mul},
		"div":         {Type: TokenType_Div},
		"rem":         {Type: TokenType_Rem},
		"mod":         {Type: TokenType_Mod},
		"idiv":        {Type: TokenType_IntegerDiv},
		"pow":         {Type: TokenType_Power},
		"concat":      {Type: TokenType_Concat},
		"copy":        {Type: TokenType_Copy},
		"str":         {Type: TokenType_StringType},
		"num":         {Type: TokenType_NumberType},
		"true":        {Type: TokenType_BoolTrue},
		"false":       {Type: TokenType_BoolFalse},
		"bool":        {Type: TokenType_BoolType},
		"list":        {Type: TokenType_ListType},
		"list_new":    {Type: TokenType_ListNew},
		"list_add":    {Type: TokenType_ListAdd},
		"list_set":    {Type: TokenType_ListSet},
		"list_get":    {Type: TokenType_ListGet},
		"list_del":    {Type: TokenType_ListDel},
		"list_slice":  {Type: TokenType_ListSlice},
		"str_get":     {Type: TokenType_StrGet},
		"str_set":     {Type: TokenType_StrSet},
		"str_slice":   {Type: TokenType_StrSlice},
		"tuple":       {Type: TokenType_TupleType},
		"tuple_new":   {Type: TokenType_TupleNew},
		"tuple_set":   {Type: TokenType_TupleSet},
		"tuple_get":   {Type: TokenType_TupleGet},
		"union":       {Type: TokenType_UnionType},
		"union_set":   {Type: TokenType_UnionSet},
		"union_get":   {Type: TokenType_UnionGet},
		"union_is":    {Type: TokenType_UnionIs},
		"eq":          {Type: TokenType_Equal},
		"neq":         {Type: TokenType_NotEqual},
		"lt":          {Type: TokenType_LessThan},
		"lte":         {Type: TokenType_LessThanEqual},
		"gt":          {Type: TokenType_GreaterThan},
		"gte":         {Type: TokenType_GreaterThanEqual},
		"not":         {Type: TokenType_Not},
		"jmp":         {Type: TokenType_Jump},
		"jif":         {Type: TokenType_JumpIf},
		"record":      {Type: TokenType_RecordType},
		"record_new":  {Type: TokenType_RecordNew},
		"record_set":  {Type: TokenType_RecordSet},
		"record_get":  {Type: TokenType_RecordGet},
		"func":        {Type: TokenType_FunctionType},
		"param":       {Type: TokenType_Param},
		"parent":      {Type: TokenType_Parent},
		"func_new":    {Type: TokenType_FunctionNew},
		"call":        {Type: TokenType_Call},
		"outer_get":   {Type: TokenType_OuterGet},
		"outer_set":   {Type: TokenType_OuterSet},
		"tail_call":   {Type: TokenType_TailCall},
		"unreachable": {Type: TokenType_Unreachable},
		"to_str":      {Type: TokenType_ToString},
		"to_num":      {Type: TokenType_ToNumber},
		"len":         {Type: TokenType_Len},
		"panic":       {Type: TokenType_Panic},
		"err":         {Type: TokenType_ErrorType},
		"err_new":     {Type: TokenType_ErrorNew},
		"err_concat":  {Type: TokenType_ErrorConcat},
		"err_is":      {Type: TokenType_ErrorIs},
		"extern":      {Type: TokenType_Extern},
		"map":         {Type: TokenType_MapType},
		"map_new":     {Type: TokenType_MapNew},
		"map_set":     {Type: TokenType_MapSet},
		"map_has":     {Type: TokenType_MapHas},
		"map_get":     {Type: TokenType_MapGet},
		"map_key_at":  {Type: TokenType_MapKeyAt},
		"map_val_at":  {Type: TokenType_MapValueAt},
		"spawn":       {Type: TokenType_Spawn},
		"wait":        {Type: TokenType_Wait},
		"enum":        {Type: TokenType_EnumType},
		"none":        {Type: TokenType_NoneType},
		"routine":     {Type: TokenType_RoutineType},
	}

	TokenTypeSymbolMap map[rune]Token = map[rune]Token{
		'<': {Type: TokenType_LeftPointy},
		'>': {Type: TokenType_RightPointy},
		',': {Type: TokenType_Comma},
		'=': {Type: TokenType_EqualSign},
	}
)

type Token struct {
	Type  tokenType
	Value string
}

func (t Token) String() string {
	return t.Type.String() + ": " + t.Value
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		input: []rune(input),
	}
}

type Lexer struct {
	input []rune
	index int
	buf   *Token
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

func (l *Lexer) GetToken() (Token, error) {
	tok := Token{}
	if l.buf != nil {
		tok = *l.buf
		l.buf = nil
		return tok, nil
	}

	var r rune
	var err error

	for {
		r, err = l.peekRune()
		if err == io.EOF {
			return Token{Type: TokenType_EOF}, nil
		}
		if err != nil {
			return Token{}, err
		}
		if unicode.IsSpace(r) {
			l.index++
			continue
		}

		if unicode.IsNumber(r) {
			return l.getTokenNumber()
		}

		if unicode.IsLetter(r) {
			label, err := l.getLabel()
			if err != nil {
				return Token{}, err
			}

			if t, ok := TokenTypeKeywords[label]; ok {
				return t, nil
			}

			return Token{
				Type:  TokenType_Identifier,
				Value: label,
			}, nil
		}

		if tok, ok := TokenTypeSymbolMap[r]; ok {
			l.index++
			return tok, nil
		}

		switch r {
		case '"':
			l.index++
			return l.getTokenString()
		case '@':
			l.index++
			label, err := l.getLabel()
			if err != nil {
				return Token{}, err
			}
			return Token{
				Type:  TokenType_BlockLabel,
				Value: label,
			}, nil
		case '%':
			l.index++
			label, err := l.getLabel()
			if err != nil {
				return Token{}, err
			}
			return Token{
				Type:  TokenType_RegisterLabel,
				Value: label,
			}, nil
		case '.':
			l.index++
			label, err := l.getLabel()
			if err != nil {
				return Token{}, err
			}
			return Token{
				Type:  TokenType_FieldLabel,
				Value: label,
			}, nil
		case ':':
			l.index++
			label, err := l.getLabel()
			if err != nil {
				return Token{}, err
			}
			return Token{
				Type:  TokenType_LineLabel,
				Value: label,
			}, nil
		case '#':
			if err = l.skipComments(); err != nil {
				return Token{}, nil
			}
		}

		return Token{}, fmt.Errorf("%w: %v", shared.ErrInvalidRune, r)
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
				return Token{}, shared.ErrNumberHasDecimal
			}

			l.index++
			tok.Value += string(r)
			hasDecimalPoint = true
			continue
		}

		return tok, nil
	}
}

func (l *Lexer) getTokenString() (Token, error) {
	tok := Token{
		Type: TokenType_StringLiteral,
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

func (l *Lexer) getLabel() (string, error) {
	var label string
	var r rune
	var err error

	for {
		r, err = l.peekRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}

		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' {
			l.index++
			label += string(r)
			continue
		}

		break
	}

	return label, nil
}

func (l *Lexer) skipComments() error {
	for {
		r, err := l.peekRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		if r == '\n' || r == '\r' {
			break
		}

		l.index++
	}

	return nil
}
