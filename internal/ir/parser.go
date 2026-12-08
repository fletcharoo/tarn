package ir

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/fletcharoo/tarn/internal/shared"
)

var ()

type Parser struct {
	lexer  *Lexer
	buffer *Token
}

func (p *Parser) peek() (Token, error) {
	if p.buffer == nil {
		tok, err := p.lexer.GetToken()
		if err != nil {
			return Token{}, errors.Join(shared.ErrFailPeekToken, err)
		}

		p.buffer = &tok
	}

	return *p.buffer, nil
}

func (p *Parser) next() (Token, error) {
	tok, err := p.peek()
	if err != nil {
		return Token{}, errors.Join(shared.ErrFailPeekToken, err)
	}

	p.buffer = nil
	return tok, nil
}

func Parse(l *Lexer) (Program, error) {
	p := &Parser{
		lexer: l,
	}
	return p.parse()
}

func (p *Parser) parse() (Program, error) {
	var program Program

	for {
		tok, err := p.peek()
		if err != nil {
			return Program{}, err
		}

		switch tok.Type {
		case TokenType_EOF:
			return program, nil
		case TokenType_BlockStart:
			p.next()
			b, err := p.parseBlock()
			if err != nil {
				return Program{}, err
			}
			for {
				if b.BlockID < len(program.Blocks) {
					break
				}
				program.Blocks = append(program.Blocks, BlockInfo{})
			}
			program.Blocks[b.BlockID] = b
		default:
			return Program{}, fmt.Errorf("%w: %d", shared.ErrUnexpectedToken, tok.Type)
		}
	}
}

func (p *Parser) parseBlock() (BlockInfo, error) {
	var b BlockInfo
	var tok Token
	var err error

	blockID, err := p.parseBlockLabel()
	if err != nil {
		return BlockInfo{}, err
	}

	b.BlockID = blockID

	hasResult := false

	for {
		tok, err = p.next()
		if err != nil {
			return BlockInfo{}, err
		}

		switch tok.Type {
		case TokenType_EOF:
			return BlockInfo{}, shared.ErrUnexpectedEOF
		case TokenType_BlockEnd:
			return b, nil
		case TokenType_Result:
			if hasResult {
				return BlockInfo{}, shared.ErrBlockHasResult
			}

			hasResult = true
			resultType, err := p.next()
			if err != nil {
				return BlockInfo{}, err
			}

			b.ResultKind, err = p.parseKind(resultType.Type)
			if err != nil {
				return BlockInfo{}, err
			}
		case TokenType_Local:
			localType, err := p.next()
			if err != nil {
				return BlockInfo{}, err
			}

			switch localType.Type {
			case TokenType_StringLiteral:
				b.Declarations = append(b.Declarations, MakeValueString(localType.Value))
			case TokenType_NumberLiteral:
				num, err := strconv.ParseFloat(localType.Value, 64)
				if err != nil {
					return BlockInfo{}, fmt.Errorf("%w: %s", shared.ErrFailParseNumber, localType.Value)
				}
				b.Declarations = append(b.Declarations, MakeValueNumber(num))
			case TokenType_BoolTrue:
				b.Declarations = append(b.Declarations, MakeValueBool(true))
			case TokenType_BoolFalse:
				b.Declarations = append(b.Declarations, MakeValueBool(false))
			default:
				localKind, err := p.parseKind(localType.Type)
				if err != nil {
					return BlockInfo{}, err
				}

				switch localKind.KindType {
				case Kind_String:
					b.Declarations = append(b.Declarations, MakeValueString(""))
				case Kind_Number:
					b.Declarations = append(b.Declarations, MakeValueNumber(0))
				case Kind_Bool:
					b.Declarations = append(b.Declarations, MakeValueBool(false))
				case Kind_List:
					if len(localKind.Params) != 1 {
						return BlockInfo{}, shared.ErrListNoSubKind
					}
					b.Declarations = append(b.Declarations, MakeValueList(localKind.Params[0], nil))
				case Kind_Tuple:
					if len(localKind.Params) < 1 {
						return BlockInfo{}, shared.ErrTupleNoSubKind
					}
					b.Declarations = append(b.Declarations, MakeValueTuple(localKind.Params, nil))
				default:
					return BlockInfo{}, fmt.Errorf("%w: %d", shared.ErrUnsupportedKind, localKind.KindType)
				}
			}

		case TokenType_Exit:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionExit(p1))
		case TokenType_Add:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p3, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionAdd(p1, p2, p3))
		case TokenType_Sub:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p3, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionSubtract(p1, p2, p3))
		case TokenType_Mul:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p3, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionMultiply(p1, p2, p3))
		case TokenType_Div:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p3, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionDivide(p1, p2, p3))
		case TokenType_Concat:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p3, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionConcat(p1, p2, p3))
		case TokenType_Copy:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionCopy(p1, p2))
		case TokenType_ListNew:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionListNew(p1))
		case TokenType_ListAdd:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionListAdd(p1, p2))
		case TokenType_ListSet:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p3, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionListSet(p1, p2, p3))
		case TokenType_ListGet:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p3, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionListGet(p1, p2, p3))
		case TokenType_ListDel:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionListDel(p1, p2))
		case TokenType_ListLen:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionListLen(p1, p2))
		case TokenType_TupleNew:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionTupleNew(p1))
		case TokenType_TupleSet:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p3, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionTupleSet(p1, p2, p3))
		case TokenType_TupleGet:
			p1, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p2, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			p3, err := p.parseRegisterLabel()
			if err != nil {
				return BlockInfo{}, err
			}
			b.Instructions = append(b.Instructions, MakeInstructionTupleGet(p1, p2, p3))
		default:
			return BlockInfo{}, fmt.Errorf("%w: %s", shared.ErrUnexpectedToken, tok.Type.String())
		}
	}
}

func (p *Parser) parseLabel(typ tokenType) (int, error) {
	tok, err := p.next()
	if err != nil {
		return 0, err
	}
	if tok.Type != typ {
		return 0, fmt.Errorf("%w: %s", shared.ErrUnexpectedToken, tok.Type.String())
	}

	regNum, err := strconv.Atoi(tok.Value)
	if err != nil {
		return 0, fmt.Errorf("%w: %q", shared.ErrFailConvertID, tok.Value)
	}
	return regNum, nil
}

func (p *Parser) parseBlockLabel() (int, error) {
	return p.parseLabel(TokenType_BlockLabel)
}

func (p *Parser) parseRegisterLabel() (int, error) {
	return p.parseLabel(TokenType_RegisterLabel)
}

func (p *Parser) parseKind(typ tokenType) (KindInfo, error) {
	switch typ {
	case TokenType_StringType:
		return MakeKindString(), nil
	case TokenType_NumberType:
		return MakeKindNumber(), nil
	case TokenType_BoolType:
		return MakeKindBool(), nil
	case TokenType_ListType:
		openPointy, err := p.next()
		if err != nil {
			return KindInfo{}, err
		}
		if openPointy.Type != TokenType_LessThan {
			return KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnexpectedToken, openPointy.Type.String())
		}

		subType, err := p.next()
		if err != nil {
			return KindInfo{}, err
		}
		subKind, err := p.parseKind(subType.Type)
		if err != nil {
			return KindInfo{}, err
		}

		closePointy, err := p.next()
		if err != nil {
			return KindInfo{}, err
		}
		if closePointy.Type != TokenType_GreaterThan {
			return KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnexpectedToken, closePointy.Type.String())
		}

		return MakeKindList(subKind), nil
	case TokenType_TupleType:
		openPointy, err := p.next()
		if err != nil {
			return KindInfo{}, err
		}
		if openPointy.Type != TokenType_LessThan {
			return KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnexpectedToken, openPointy.Type.String())
		}

		subKinds := make([]KindInfo, 0)
		for {
			tok, err := p.next()
			if err != nil {
				return KindInfo{}, err
			}
			subKind, err := p.parseKind(tok.Type)
			if err != nil {
				return KindInfo{}, err
			}
			subKinds = append(subKinds, subKind)

			tok, err = p.next()
			if err != nil {
				return KindInfo{}, err
			}

			if tok.Type == TokenType_GreaterThan {
				break
			} else if tok.Type == TokenType_Comma {
				continue
			} else {
				return KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnexpectedToken, tok.Type.String())
			}
		}

		return MakeKindTuple(subKinds), nil
	default:
		return KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnexpectedToken, typ.String())
	}
}
