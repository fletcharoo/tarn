package frontend

import (
	"errors"
	"fmt"
	"strconv"
)

var (
	errUnexpectedToken         = errors.New("unexpected token")
	errFailedPeekToken         = errors.New("failed to peek the next token")
	errMissingBlockCloserToken = errors.New("missing block closer token")
	errFailedParseNumber       = errors.New("failed to parse nuber")
	errMissingAssignEqual      = errors.New("assign statement missing equals")
)

func NewParser(l *Lexer) *Parser {
	return &Parser{
		lexer: l,
	}
}

type Parser struct {
	lexer  *Lexer
	buffer *Token
}

func (p *Parser) peek() (Token, error) {
	if p.buffer == nil {
		tok, err := p.lexer.GetToken()
		if err != nil {
			return Token{}, errors.Join(errFailedPeekToken, err)
		}

		p.buffer = &tok
	}

	return *p.buffer, nil
}

func (p *Parser) next() (Token, error) {
	tok, err := p.peek()
	if err != nil {
		return Token{}, errors.Join(errFailedPeekToken, err)
	}

	p.buffer = nil
	return tok, nil
}

func (p *Parser) expect(tokType int) error {
	tok, err := p.next()
	if err != nil {
		return err
	}
	if tok.Type != tokType {
		return fmt.Errorf("%w: expected %q", errUnexpectedToken, TokenTypeStringMap[tokType])
	}
	return nil
}

func (p *Parser) Parse() (BlockEval, error) {
	expressions, err := p.parseBlock(TokenType_EOF)
	if err != nil {
		return BlockEval{}, err
	}

	return BlockEval{
		Expressions: expressions,
	}, nil
}

func (p *Parser) parseBlock(closer int) ([]Expr, error) {
	var expressions []Expr

	for {
		tok, err := p.peek()
		if err != nil {
			return nil, err
		}

		switch tok.Type {
		case closer:
			// we want to consume the closing block token but not if it's an EOF
			if closer != TokenType_EOF {
				if _, err := p.next(); err != nil {
					return nil, err
				}
			}
			return expressions, nil
		case TokenType_EOF, TokenType_CloseParan, TokenType_CloseBracket:
			return nil, fmt.Errorf("%w: %s", errMissingBlockCloserToken, TokenTypeStringMap[closer])
		}

		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}

		expressions = append(expressions, expr)
	}
}

func (p *Parser) parseExpr() (Expr, error) {
	left, err := p.parseBase()
	if err != nil {
		return nil, err
	}

	for {
		tok, err := p.peek()
		if err != nil {
			return nil, errors.Join(errFailedPeekToken, err)
		}

		if _, ok := validOperationSymbols[tok.Type]; !ok {
			return left, nil
		}

		operator, err := p.next()
		if err != nil {
			return nil, err
		}

		right, err := p.parseBase()
		if err != nil {
			return nil, err
		}

		left = Operation{
			OperatorType: operator.Type,
			Left:         left,
			Right:        right,
		}
	}
}

func (p *Parser) parseBase() (Expr, error) {
	tok, err := p.next()
	if err != nil {
		return nil, err
	}

	switch tok.Type {
	case TokenType_NumberLiteral:
		value, err := strconv.ParseFloat(tok.Value, 64)
		if err != nil {
			return nil, fmt.Errorf("%w %q: %w", errFailedParseNumber, tok.Value, err)
		}
		return NumberLiteral{
			Value: value,
		}, nil
	case TokenType_StringLiteral:
		return StringLiteral{
			Value: tok.Value,
		}, nil
	case TokenType_OpenParan:
		expressions, err := p.parseBlock(TokenType_CloseParan)
		if err != nil {
			return nil, err
		}
		return BlockEval{
			Expressions: expressions,
		}, nil
	case TokenType_OpenBracket:
		expressions, err := p.parseBlock(TokenType_CloseBracket)
		if err != nil {
			return nil, err
		}
		return BlockDefer{
			Expressions: expressions,
		}, nil
	case TokenType_Label:
		tokPeek, err := p.peek()
		if err != nil {
			return nil, err
		}

		switch tokPeek.Type {
		case TokenType_Mutable:
			p.next()
			if err := p.expect(TokenType_Equal); err != nil {
				return nil, err
			}
			value, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			return VariableAssign{
				Label:   tok.Value,
				Value:   value,
				Mutable: true,
			}, nil
		case TokenType_Equal:
			p.next()
			value, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			return VariableAssign{
				Label:   tok.Value,
				Value:   value,
				Mutable: false,
			}, nil
		default:
			return VariableReturn{
				Label: tok.Value,
			}, nil
		}
	}
	return nil, fmt.Errorf("%w %q", errUnexpectedToken, tok)
}
