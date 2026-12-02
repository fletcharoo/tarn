package parser

import "github.com/fletcharoo/tarn/internal/lexer"

const (
	ExprType_Undefined = iota
	ExprType_BlockEval
	ExprType_BlockDefer
	ExprType_NumberLiteral
	ExprType_StringLiteral
	ExprType_Operation
)

type Expr interface {
	Type() int
}

func (BlockEval) Type() int     { return ExprType_BlockEval }
func (BlockDefer) Type() int    { return ExprType_BlockDefer }
func (NumberLiteral) Type() int { return ExprType_NumberLiteral }
func (StringLiteral) Type() int { return ExprType_StringLiteral }
func (Operation) Type() int     { return ExprType_Operation }

type BlockEval struct {
	Expressions []Expr
}

type BlockDefer struct {
	Expressions []Expr
}

type NumberLiteral struct {
	Value float64
}

type StringLiteral struct {
	Value string
}

var validOperationSymbols map[int]struct{} = map[int]struct{}{
	lexer.TokenType_Plus:         {},
	lexer.TokenType_Hyphen:       {},
	lexer.TokenType_Asterisk:     {},
	lexer.TokenType_ForwardSlash: {},
}

type Operation struct {
	OperatorType int
	Left         Expr
	Right        Expr
}
