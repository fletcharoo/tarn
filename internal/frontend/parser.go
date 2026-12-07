package frontend

import (
	"errors"
	"fmt"
	"strconv"
)

var (
	ErrUnexpectedToken         = errors.New("unexpected token")
	ErrFailedPeekToken         = errors.New("failed to peek the next token")
	ErrMissingBlockCloserToken = errors.New("missing block closer token")
	ErrFailedParseNumber       = errors.New("failed to parse nuber")
	ErrListIndexNotClosed      = errors.New("list index not closed")
)

func Parse(l *Lexer) (BlockEval, error) {
	p := &Parser{
		lexer: l,
	}
	return p.parse()
}

type Parser struct {
	lexer  *Lexer
	buffer *Token
}

func (p *Parser) peek() (Token, error) {
	if p.buffer == nil {
		tok, err := p.lexer.GetToken()
		if err != nil {
			return Token{}, errors.Join(ErrFailedPeekToken, err)
		}

		p.buffer = &tok
	}

	return *p.buffer, nil
}

func (p *Parser) next() (Token, error) {
	tok, err := p.peek()
	if err != nil {
		return Token{}, errors.Join(ErrFailedPeekToken, err)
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
		return fmt.Errorf("%w: expected %q", ErrUnexpectedToken, TokenTypeStringMap[tokType])
	}
	return nil
}

func (p *Parser) parse() (BlockEval, error) {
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
			return nil, fmt.Errorf("%w: %s", ErrMissingBlockCloserToken, TokenTypeStringMap[closer])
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
			return nil, errors.Join(ErrFailedPeekToken, err)
		}

		if _, ok := validOperationSymbols[tok.Type]; ok {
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
		} else {
			return left, nil

		}
	}
}

func (p *Parser) parseBase() (Expr, error) {
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

	for {
		tok, err := p.peek()
		if err != nil {
			return nil, err
		}

		if tok.Type == TokenType_Equal {
			target, ok := expr.(ListIndex)
			if !ok {
				return expr, nil
			}

			p.next()
			value, err := p.parseExpr()
			if err != nil {
				return nil, err
			}

			return ListSet{
				List:  target.List,
				Index: target.Index,
				Value: value,
			}, nil
		}

		if tok.Type != TokenType_OpenListIndex {
			return expr, nil
		}

		p.next()

		index, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		indexClose, err := p.next()
		if err != nil {
			return nil, err
		}
		if indexClose.Type != TokenType_CloseParan {
			return nil, ErrListIndexNotClosed
		}

		expr = ListIndex{
			List:  expr,
			Index: index,
		}
	}
}

func (p *Parser) parsePrimary() (Expr, error) {
	tok, err := p.next()
	if err != nil {
		return nil, err
	}

	switch tok.Type {
	case TokenType_NumberLiteral:
		value, err := strconv.ParseFloat(tok.Value, 64)
		if err != nil {
			return nil, fmt.Errorf("%w %q: %w", ErrFailedParseNumber, tok.Value, err)
		}
		return NumberLiteral{
			Value: value,
		}, nil
	case TokenType_StringLiteral:
		return StringLiteral{
			Value: tok.Value,
		}, nil
	case TokenType_BoolTrue:
		return BoolLiteralTrue{}, nil
	case TokenType_BoolFalse:
		return BoolLiteralFalse{}, nil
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
	case TokenType_OpenBrace:
		exprs := make([]Expr, 0)
		for {
			expr, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			exprs = append(exprs, expr)

			peekToken, err := p.next()
			if err != nil {
				return nil, err
			}
			if peekToken.Type == TokenType_Comma {
				continue
			}
			if peekToken.Type == TokenType_CloseBrace {
				break
			}
			return nil, fmt.Errorf("%w: %q", ErrUnexpectedToken, err)
		}
		return ListLiteral{
			Values: exprs,
		}, nil
	}
	return nil, fmt.Errorf("%w: %q", ErrUnexpectedToken, tok)
}
