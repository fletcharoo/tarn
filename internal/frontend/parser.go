package frontend

import (
	"fmt"
	"strconv"

	"github.com/fletcharoo/tarn/internal/shared"
)

// Tarn Grammar
//
// program    = statement* EOF
// statement  = expression ( "mutable"? "=" expression )?
// expression = postfix ( operator postfix )*
// postfix    = base ( ".(" expression ")" )*
// base       = NUMBER | STRING | "true" | "false" | LABEL
//            | "(" statement* ")"
//            | "[" statement* "]"
//            | "{" expression ( "," expression )* "}"
// operator   = "+" | "-" | "*" | "/" | ".."

func Parse(l *Lexer) (program BlockEval, err error) {
	p := &Parser{
		lexer: l,
	}

	defer func() {
		if r := recover(); r != nil {
			pe, ok := r.(ParseError)
			if !ok {
				panic(r)
			}

			err = pe.err
		}
	}()

	return p.parseProgram(), nil
}

type Parser struct {
	lexer  *Lexer
	buffer *Token
}

type ParseError struct {
	err error
}

func (p *Parser) parseProgram() BlockEval {
	return BlockEval{
		Expressions: p.parseStatements(TokenType_EOF),
	}
}

func (p *Parser) parseStatements(closer int) []Expr {
	var statements []Expr
	for !p.match(closer) {
		if p.check(TokenType_EOF) || p.check(TokenType_CloseParan) || p.check(TokenType_CloseBracket) {
			p.fail(shared.ErrMissingBlockCloseToken, TokenTypeStringMap[closer])
		}
		statements = append(statements, p.parseStatement())
	}

	return statements
}

func (p *Parser) parseStatement() Expr {
	target := p.parseExpression()
	switch {
	case p.match(TokenType_Mutable):
		p.expect(TokenType_Equal, shared.ErrUnexpectedToken)
		return p.parseAssignment(target, true)
	case p.match(TokenType_Equal):
		return p.parseAssignment(target, false)
	}

	return target
}

func (p *Parser) parseAssignment(target Expr, mutable bool) Expr {
	value := p.parseExpression()
	switch t := target.(type) {
	case VariableReturn:
		return VariableAssign{
			Label:   t.Label,
			Value:   value,
			Mutable: mutable,
		}
	case ListIndex:
		if mutable {
			p.fail(shared.ErrInvalidAssignment, target, t)
		}
		return ListSet{
			List:  t.List,
			Index: t.Index,
			Value: value,
		}
	}

	p.fail(shared.ErrInvalidAssignment, target)
	return nil
}

func (p *Parser) parseExpression() Expr {
	left := p.parsePostfix()
	for p.isOperator() {
		operator := p.next()
		right := p.parsePostfix()
		left = Operation{
			OperatorType: operator.Type,
			Left:         left,
			Right:        right,
		}
	}

	return left
}

func (p *Parser) parsePostfix() Expr {
	expr := p.parseBase()
	for p.match(TokenType_OpenListIndex) {
		index := p.parseExpression()
		p.expect(TokenType_CloseParan, shared.ErrUnexpectedToken)
		expr = ListIndex{
			List:  expr,
			Index: index,
		}
	}

	return expr
}

func (p *Parser) parseBase() Expr {
	tok := p.next()

	switch tok.Type {
	case TokenType_NumberLiteral:
		return p.parseNumber(tok)
	case TokenType_StringLiteral:
		return StringLiteral{
			Value: tok.Value,
		}

	case TokenType_BoolTrue:
		return BoolLiteralTrue{}
	case TokenType_BoolFalse:
		return BoolLiteralFalse{}
	case TokenType_Label:
		return VariableReturn{
			Label: tok.Value,
		}
	case TokenType_OpenParan:
		return BlockEval{
			Expressions: p.parseStatements(TokenType_CloseParan),
		}
	case TokenType_OpenBracket:
		return BlockDefer{
			Expressions: p.parseStatements(TokenType_CloseBracket),
		}
	case TokenType_OpenBrace:
		return p.parseList()
	default:
		p.fail(shared.ErrUnexpectedToken, tok.Type)
	}
	return nil
}

func (p *Parser) parseList() Expr {
	values := []Expr{p.parseExpression()}
	for p.match(TokenType_Comma) {
		values = append(values, p.parseExpression())
	}

	p.expect(TokenType_CloseBrace, shared.ErrUnexpectedToken)
	return ListLiteral{
		Values: values,
	}
}

func (p *Parser) parseNumber(tok Token) Expr {
	value, err := strconv.ParseFloat(tok.Value, 64)
	if err != nil {
		p.fail(shared.ErrFailParseNumber, err, tok.Value)
	}

	return NumberLiteral{
		Value: value,
	}
}

func (p *Parser) fail(err error, params ...any) {
	for _, v := range params {
		switch e := v.(type) {
		case error:
			err = fmt.Errorf("%w: %w", err, e)
		default:
			err = fmt.Errorf("%w: %v", err, e)
		}
	}
	panic(ParseError{err: err})
}

func (p *Parser) peek() Token {
	if p.buffer == nil {
		tok, err := p.lexer.GetToken()
		if err != nil {
			p.fail(shared.ErrFailPeekToken, err)
		}

		p.buffer = &tok
	}

	return *p.buffer
}

func (p *Parser) next() Token {
	tok := p.peek()
	p.buffer = nil
	return tok
}

func (p *Parser) check(t int) bool {
	return p.peek().Type == t
}

func (p *Parser) match(t int) bool {
	if !p.check(t) {
		return false
	}

	p.next()
	return true
}

func (p *Parser) expect(t int, err error, params ...any) Token {
	if !p.check(t) {
		p.fail(fmt.Errorf("%w: expected %s, got %s", err, TokenTypeStringMap[t], TokenTypeStringMap[p.peek().Type]), params...)
	}

	return p.next()
}

func (p *Parser) isOperator() bool {
	_, ok := validOperationSymbols[p.peek().Type]
	return ok
}
