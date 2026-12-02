package parser

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/fletcharoo/tarn/internal/lexer"
)

var (
	errUnexpectedToken         = errors.New("unexpected token")
	errFailedPeekToken         = errors.New("failed to peek the next token")
	errMissingBlockCloserToken = errors.New("missing block closer token")
	errFailedParseNumber       = errors.New("failed to parse nuber")
)

func New(l *lexer.Lexer) *Parser {
	return &Parser{
		lexer: l,
	}
}

type Parser struct {
	lexer  *lexer.Lexer
	buffer *lexer.Token
}

func (p *Parser) peek() (lexer.Token, error) {
	if p.buffer == nil {
		tok, err := p.lexer.GetToken()
		if err != nil {
			return lexer.Token{}, errors.Join(errFailedPeekToken, err)
		}

		p.buffer = &tok
	}

	return *p.buffer, nil
}

func (p *Parser) next() (lexer.Token, error) {
	tok, err := p.peek()
	if err != nil {
		return lexer.Token{}, errors.Join(errFailedPeekToken, err)
	}

	p.buffer = nil
	return tok, nil
}

func (p *Parser) Parse() (BlockEval, error) {
	expressions, err := p.parseBlock(lexer.TokenType_EOF)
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
			if closer != lexer.TokenType_EOF {
				if _, err := p.next(); err != nil {
					return nil, err
				}
			}
			return expressions, nil
		case lexer.TokenType_EOF, lexer.TokenType_CloseParan, lexer.TokenType_CloseBracket:
			return nil, fmt.Errorf("%w: %s", errMissingBlockCloserToken, lexer.TokenTypeStringMap[closer])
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
	case lexer.TokenType_NumberLiteral:
		value, err := strconv.ParseFloat(tok.Value, 64)
		if err != nil {
			return nil, fmt.Errorf("%w %q: %w", errFailedParseNumber, tok.Value, err)
		}
		return NumberLiteral{
			Value: value,
		}, nil
	case lexer.TokenType_StringLiteral:
		return StringLiteral{
			Value: tok.Value,
		}, nil
	case lexer.TokenType_OpenParan:
		expressions, err := p.parseBlock(lexer.TokenType_CloseParan)
		if err != nil {
			return nil, err
		}
		return BlockEval{
			Expressions: expressions,
		}, nil
	case lexer.TokenType_OpenBracket:
		expressions, err := p.parseBlock(lexer.TokenType_CloseBracket)
		if err != nil {
			return nil, err
		}
		return BlockDefer{
			Expressions: expressions,
		}, nil
	default:
		return nil, fmt.Errorf("%w %q", errUnexpectedToken, tok)
	}
}
