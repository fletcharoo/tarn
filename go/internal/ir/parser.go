package ir

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/fletcharoo/tarn/go/internal/shared"
)

type Parser struct {
	lexer             *Lexer
	buffer            *Token
	lineLabelsCounter int
	lineLabels        map[string]int
	enclosingRecords  []KindInfo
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

	panic(shared.ParseError{Err: err})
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

func (p *Parser) check(t tokenType) bool {
	return p.peek().Type == t
}

func (p *Parser) match(t tokenType) bool {
	if !p.check(t) {
		return false
	}

	p.next()
	return true
}

func (p *Parser) expect(t tokenType, err error, params ...any) Token {
	if !p.check(t) {
		p.fail(fmt.Errorf("%w: expected %s, got %s", err, t.String(), p.peek().Type.String()), params...)
	}

	return p.next()
}

func (p *Parser) noerr(err error, params ...any) {
	if err != nil {
		p.fail(err, params...)
	}
}

func (p *Parser) addLineLabel(label string) int {
	if n, ok := p.lineLabels[label]; ok {
		return n
	}

	n := p.lineLabelsCounter
	p.lineLabels[label] = n
	p.lineLabelsCounter++
	return n
}

func Parse(l *Lexer) (program Program, err error) {
	p := &Parser{
		lexer: l,
	}

	defer func() {
		if r := recover(); r != nil {
			pe, ok := r.(shared.ParseError)
			if !ok {
				panic(r)
			}

			err = pe.Err
		}
	}()

	return p.parse(), nil
}

func (p *Parser) parse() Program {
	var program Program

	for !p.match(TokenType_EOF) {
		p.expect(TokenType_BlockStart, shared.ErrUnexpectedToken)
		b := p.parseBlock()
		for _, v := range program.Blocks {
			if v.BlockID == b.BlockID {
				p.fail(shared.ErrBlockAlreadyExists, v.BlockID)
			}
		}
		for {
			if b.BlockID < len(program.Blocks) {
				break
			}
			program.Blocks = append(program.Blocks, BlockInfo{})
		}
		program.Blocks[b.BlockID] = b
	}

	return program
}

func (p *Parser) parseBlock() BlockInfo {
	p.lineLabelsCounter = 0
	p.lineLabels = make(map[string]int)
	b := BlockInfo{
		BlockID: p.parseBlockLabel(),
	}

	p.expect(TokenType_Result, shared.ErrUnexpectedToken)
	b.ResultKind = p.parseKind(p.next().Type)

	for !p.match(TokenType_BlockEnd) {
		switch tok := p.next(); tok.Type {
		case TokenType_EOF:
			p.fail(shared.ErrUnexpectedEOF)
		case TokenType_Result:
			p.fail(shared.ErrBlockHasResult)
		case TokenType_Local:
			switch localType := p.next(); localType.Type {
			case TokenType_StringLiteral:
				b.Declarations = append(b.Declarations, MakeValueString(localType.Value))
			case TokenType_NumberLiteral:
				num, err := strconv.ParseFloat(localType.Value, 64)
				p.noerr(err, shared.ErrFailParseNumber, localType.Value)
				b.Declarations = append(b.Declarations, MakeValueNumber(num))
			case TokenType_BoolTrue:
				b.Declarations = append(b.Declarations, MakeValueBool(true))
			case TokenType_BoolFalse:
				b.Declarations = append(b.Declarations, MakeValueBool(false))
			default:
				switch localKind := p.parseKind(localType.Type); localKind.KindType {
				case Kind_String:
					b.Declarations = append(b.Declarations, MakeValueString(""))
				case Kind_Number:
					b.Declarations = append(b.Declarations, MakeValueNumber(0))
				case Kind_Bool:
					b.Declarations = append(b.Declarations, MakeValueBool(false))
				case Kind_List:
					if len(localKind.Params) != 1 {
						p.fail(shared.ErrListNoSubKind)
					}
					b.Declarations = append(b.Declarations, MakeValueList(localKind.Params[0], nil))
				case Kind_Tuple:
					if len(localKind.Params) < 1 {
						p.fail(shared.ErrTupleNoSubKind)
					}
					b.Declarations = append(b.Declarations, MakeValueTuple(localKind.Params, nil))
				case Kind_Union:
					b.Declarations = append(b.Declarations, MakeValueUnion(localKind.Params, ZeroValue(localKind).(shared.UnionValue)))
				case Kind_Record:
					b.Declarations = append(b.Declarations, MakeValueRecord(localKind, ZeroValue(localKind).([]any)))
				case Kind_Function:
					b.Declarations = append(b.Declarations, MakeValueFunction(localKind))
				case Kind_Error:
					b.Declarations = append(b.Declarations, MakeValueError(nil))
				case Kind_Map:
					b.Declarations = append(b.Declarations, MakeValueMap(localKind.Params[0], localKind.Params[1], shared.NewMapValue()))
				case Kind_Enum:
					caseIndex := 0
					if p.check(TokenType_FieldLabel) {
						caseName := p.next().Value
						caseIndex = EnumCaseIndex(localKind, caseName)
						if caseIndex == -1 {
							p.fail(shared.ErrEnumNoCase, caseName)
						}
					}
					b.Declarations = append(b.Declarations, MakeValueEnum(localKind, caseIndex))
				case Kind_None:
					b.Declarations = append(b.Declarations, MakeValueNone())
				case Kind_Routine:
					b.Declarations = append(b.Declarations, Value{Kind: localKind})
				default:
					p.fail(shared.ErrUnsupportedKind, localKind.KindType)
				}
			}
		case TokenType_Param:
			if len(b.Declarations) != 0 {
				p.fail(shared.ErrParamNotFirst)
			}
			b.HasParam = true
			b.ParamKind = p.parseKind(p.next().Type)
			b.Declarations = append(b.Declarations, Value{Kind: b.ParamKind, Value: ZeroValue(b.ParamKind)})
		case TokenType_Parent:
			if b.HasParent {
				p.fail(shared.ErrBlockHasParent)
			}
			b.HasParent = true
			b.ParentID = p.parseBlockLabel()
		case TokenType_Extern:
			if b.IsExtern {
				p.fail(shared.ErrBlockHasExtern)
			}
			b.IsExtern = true
			b.ExternName = p.expect(TokenType_StringLiteral, shared.ErrUnexpectedToken).Value
		case TokenType_Exit:
			p1 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionExit(p1))
		case TokenType_Add:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionAdd(p1, p2, p3))
		case TokenType_Sub:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionSubtract(p1, p2, p3))
		case TokenType_Mul:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionMultiply(p1, p2, p3))
		case TokenType_Div:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionDivide(p1, p2, p3))
		case TokenType_Rem:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionRemainder(p1, p2, p3))
		case TokenType_Mod:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionModulo(p1, p2, p3))
		case TokenType_IntegerDiv:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionIntegerDivide(p1, p2, p3))
		case TokenType_Power:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionPower(p1, p2, p3))
		case TokenType_Concat:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionConcat(p1, p2, p3))
		case TokenType_Copy:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionCopy(p1, p2))
		case TokenType_ListNew:
			p1 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionListNew(p1))
		case TokenType_ListAdd:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionListAdd(p1, p2))
		case TokenType_ListSet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionListSet(p1, p2, p3))
		case TokenType_ListGet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionListGet(p1, p2, p3))
		case TokenType_ListDel:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionListDel(p1, p2))
		case TokenType_ListSlice:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionListSlice(p1, p2, p3))
		case TokenType_StrGet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionStrGet(p1, p2, p3))
		case TokenType_StrSet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionStrSet(p1, p2, p3))
		case TokenType_StrSlice:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionStrSlice(p1, p2, p3))
		case TokenType_TupleNew:
			p1 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionTupleNew(p1))
		case TokenType_TupleSet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionTupleSet(p1, p2, p3))
		case TokenType_TupleGet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionTupleGet(p1, p2, p3))
		case TokenType_UnionSet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionUnionSet(p1, p2))
		case TokenType_UnionGet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionUnionGet(p1, p2))
		case TokenType_UnionIs:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionUnionIs(p1, p2, p3))
		case TokenType_Equal:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionEqual(p1, p2, p3))
		case TokenType_NotEqual:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionNotEqual(p1, p2, p3))
		case TokenType_LessThan:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionLessThan(p1, p2, p3))
		case TokenType_LessThanEqual:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionLessThanEqual(p1, p2, p3))
		case TokenType_GreaterThan:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionGreaterThan(p1, p2, p3))
		case TokenType_GreaterThanEqual:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionGreaterThanEqual(p1, p2, p3))
		case TokenType_Not:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionNot(p1, p2))
		case TokenType_LineLabel:
			labelNum := p.addLineLabel(tok.Value)
			b.Instructions.Add(MakeInstructionLineLabel(labelNum))
		case TokenType_Jump:
			labelNum := p.addLineLabel(p.parseLineLabel())
			b.Instructions.Add(MakeInstructionJump(labelNum))
		case TokenType_JumpIf:
			p1 := p.parseRegisterLabel()
			ifLabelNum := p.addLineLabel(p.parseLineLabel())
			elseLabelNum := p.addLineLabel(p.parseLineLabel())
			b.Instructions.Add(MakeInstructionJumpIf(p1, ifLabelNum, elseLabelNum))
		case TokenType_RecordNew:
			p1 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionRecordNew(p1))
		case TokenType_RecordSet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseFieldLabel(b, p1)
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionRecordSet(p1, p2, p3))
		case TokenType_RecordGet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseFieldLabel(b, p1)
			b.Instructions.Add(MakeInstructionRecordGet(p1, p2, p3))
		case TokenType_FunctionNew:
			p1 := p.parseRegisterLabel()
			p2 := p.parseBlockLabel()
			b.Instructions.Add(MakeInstructionFunctionNew(p1, p2))
		case TokenType_Call:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := -1
			if p.check(TokenType_RegisterLabel) {
				p3 = p.parseRegisterLabel()
			}
			b.Instructions.Add(MakeInstructionCall(p1, p2, p3))
		case TokenType_OuterGet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseDepth()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionOuterGet(p1, p2, p3))
		case TokenType_OuterSet:
			p1 := p.parseDepth()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionOuterSet(p1, p2, p3))
		case TokenType_TailCall:
			p1 := p.parseRegisterLabel()
			p2 := -1
			if p.check(TokenType_RegisterLabel) {
				p2 = p.parseRegisterLabel()
			}
			b.Instructions.Add(MakeInstructionTailCall(p1, p2))
		case TokenType_Unreachable:
			b.Instructions.Add(MakeInstructionUnreachable())
		case TokenType_ToString:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionToString(p1, p2))
		case TokenType_ToNumber:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseErrorID()
			b.Instructions.Add(MakeInstructionToNumber(p1, p2, p3))
		case TokenType_Len:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionLen(p1, p2))
		case TokenType_Panic:
			p1 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionPanic(p1))
		case TokenType_ErrorNew:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseErrorID()
			b.Instructions.Add(MakeInstructionErrorNew(p1, p2, p3))
		case TokenType_ErrorConcat:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionErrorConcat(p1, p2, p3))
		case TokenType_ErrorIs:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionErrorIs(p1, p2, p3))
		case TokenType_MapNew:
			p1 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionMapNew(p1))
		case TokenType_MapSet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionMapSet(p1, p2, p3))
		case TokenType_MapHas:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionMapHas(p1, p2, p3))
		case TokenType_MapGet:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionMapGet(p1, p2, p3))
		case TokenType_MapKeyAt:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionMapKeyAt(p1, p2, p3))
		case TokenType_MapValueAt:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionMapValueAt(p1, p2, p3))
		case TokenType_Spawn:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			p3 := -1
			if p.check(TokenType_RegisterLabel) {
				p3 = p.parseRegisterLabel()
			}
			b.Instructions.Add(MakeInstructionSpawn(p1, p2, p3))
		case TokenType_Wait:
			p1 := p.parseRegisterLabel()
			p2 := p.parseRegisterLabel()
			b.Instructions.Add(MakeInstructionWait(p1, p2))
		case TokenType_Identifier:
			p.fail(shared.ErrUnknownOpcode, tok.Value)
		default:
			p.fail(shared.ErrUnexpectedToken, tok.Type.String())
		}
	}

	return b
}

func (p *Parser) parseKind(typ tokenType) KindInfo {
	switch typ {
	case TokenType_StringType:
		return MakeKindString()
	case TokenType_NumberType:
		return MakeKindNumber()
	case TokenType_BoolType:
		return MakeKindBool()
	case TokenType_ErrorType:
		return MakeKindError()
	case TokenType_NoneType:
		return MakeKindNone()
	case TokenType_ListType:
		p.expect(TokenType_LeftPointy, shared.ErrUnexpectedToken)
		subKind := p.parseKind(p.next().Type)
		p.expect(TokenType_RightPointy, shared.ErrUnexpectedToken)
		return MakeKindList(subKind)
	case TokenType_RoutineType:
		p.expect(TokenType_LeftPointy, shared.ErrUnexpectedToken)
		resultKind := p.parseKind(p.next().Type)
		p.expect(TokenType_RightPointy, shared.ErrUnexpectedToken)
		return MakeKindRoutine(resultKind)
	case TokenType_MapType:
		p.expect(TokenType_LeftPointy, shared.ErrUnexpectedToken)
		subKinds := make([]KindInfo, 0)
		for !p.match(TokenType_RightPointy) {
			subKinds = append(subKinds, p.parseKind(p.next().Type))
			p.match(TokenType_Comma)
		}
		if len(subKinds) != 2 {
			p.fail(shared.ErrInvalidTypeParams, len(subKinds))
		}
		if !IsValidMapKeyKind(subKinds[0]) {
			p.fail(shared.ErrMapKeyKind)
		}
		return MakeKindMap(subKinds[0], subKinds[1])
	case TokenType_TupleType:
		p.expect(TokenType_LeftPointy, shared.ErrUnexpectedToken)
		subKinds := make([]KindInfo, 0)
		for !p.match(TokenType_RightPointy) {
			subKind := p.parseKind(p.next().Type)
			subKinds = append(subKinds, subKind)
			p.match(TokenType_Comma)
		}
		return MakeKindTuple(subKinds)
	case TokenType_UnionType:
		p.expect(TokenType_LeftPointy, shared.ErrUnexpectedToken)
		unionKind := MakeKindUnion(make([]KindInfo, 0))
		for !p.match(TokenType_RightPointy) {
			memberKind := p.parseKind(p.next().Type)
			if UnionMemberIndex(unionKind, memberKind) != -1 {
				p.fail(shared.ErrUnionDuplicateKind)
			}
			unionKind.Params = append(unionKind.Params, memberKind)
			p.match(TokenType_Comma)
		}
		if len(unionKind.Params) < 2 {
			p.fail(shared.ErrUnionTooFewKinds)
		}
		return unionKind
	case TokenType_RecordType:
		p.expect(TokenType_LeftPointy, shared.ErrUnexpectedToken)
		recordKind := MakeKindRecord(p.expect(TokenType_Identifier, shared.ErrUnexpectedToken).Value, nil)
		kindName := recordKind.KindName
		recordKind.Module = p.parseModuleQualifier("")
		if p.match(TokenType_RightPointy) {
			if !slices.ContainsFunc(p.enclosingRecords, func(enclosing KindInfo) bool {
				return enclosing.KindName == kindName && enclosing.Module == recordKind.Module
			}) {
				p.fail(shared.ErrRecordUnknownReference, kindName)
			}
			return recordKind
		}
		p.expect(TokenType_EqualSign, shared.ErrUnexpectedToken)
		p.enclosingRecords = append(p.enclosingRecords, recordKind)
		recordKind.Params = make([]KindInfo, 0)
		for !p.match(TokenType_RightPointy) {
			fieldName := p.expect(TokenType_FieldLabel, shared.ErrUnexpectedToken).Value
			if RecordFieldIndex(recordKind, fieldName) != -1 {
				p.fail(shared.ErrRecordDuplicateField, fieldName)
			}
			fieldOwner := p.parseModuleQualifier(recordKind.Module)
			field := p.parseKind(p.next().Type)
			field.FieldName = fieldName
			field.FieldOwner = fieldOwner
			recordKind.Params = append(recordKind.Params, field)
			p.match(TokenType_Comma)
		}
		p.enclosingRecords = p.enclosingRecords[:len(p.enclosingRecords)-1]
		if len(recordKind.Params) < 1 {
			p.fail(shared.ErrRecordNoFields)
		}
		LinkRecordReferences(recordKind.Params, recordKind, make(map[*KindInfo]bool))
		if len(p.enclosingRecords) == 0 {
			p.checkRecordsInhabited(recordKind, make(map[*KindInfo]bool))
		}
		return recordKind
	case TokenType_EnumType:
		p.expect(TokenType_LeftPointy, shared.ErrUnexpectedToken)
		kindName := p.expect(TokenType_Identifier, shared.ErrUnexpectedToken).Value
		p.expect(TokenType_EqualSign, shared.ErrUnexpectedToken)
		caseNames := make([]string, 0)
		for !p.match(TokenType_RightPointy) {
			caseName := p.expect(TokenType_FieldLabel, shared.ErrUnexpectedToken).Value
			if slices.Contains(caseNames, caseName) {
				p.fail(shared.ErrEnumDuplicateCase, caseName)
			}
			caseNames = append(caseNames, caseName)
			p.match(TokenType_Comma)
		}
		if len(caseNames) < 1 {
			p.fail(shared.ErrEnumNoCases)
		}
		return MakeKindEnum(kindName, caseNames)
	case TokenType_FunctionType:
		p.expect(TokenType_LeftPointy, shared.ErrUnexpectedToken)
		paramAndResultKinds := make([]KindInfo, 0)
		for !p.match(TokenType_RightPointy) {
			kind := p.parseKind(p.next().Type)
			paramAndResultKinds = append(paramAndResultKinds, kind)
			p.match(TokenType_Comma)
		}
		if len(paramAndResultKinds) < 1 || len(paramAndResultKinds) > 2 {
			p.fail(shared.ErrInvalidTypeParams, len(paramAndResultKinds))
		}
		return MakeKindFunction(paramAndResultKinds)
	default:
		p.fail(shared.ErrUnexpectedToken, typ.String())
	}
	return KindInfo{}
}

// parseModuleQualifier reads the optional quoted module path after a record
// name or field label.
func (p *Parser) parseModuleQualifier(fallback string) string {
	if !p.check(TokenType_StringLiteral) {
		return fallback
	}

	return p.next().Value
}

// LinkRecordReferences points every by-name reference to record at its fields.
func LinkRecordReferences(kinds []KindInfo, record KindInfo, linked map[*KindInfo]bool) {
	for i := range kinds {
		kind := &kinds[i]
		if kind.KindType == Kind_Record && kind.KindName == record.KindName && kind.Module == record.Module && len(kind.Params) == 0 {
			kind.Params = record.Params
			continue
		}

		if identity := recordIdentity(*kind); identity != nil {
			if linked[identity] {
				continue
			}
			linked[identity] = true
		}

		LinkRecordReferences(kind.Params, record, linked)
	}
}

func (p *Parser) checkRecordsInhabited(kind KindInfo, checked map[*KindInfo]bool) {
	if identity := recordIdentity(kind); identity != nil {
		if checked[identity] {
			return
		}
		checked[identity] = true

		if !isInhabited(kind, make(map[*KindInfo]bool)) {
			p.fail(shared.ErrRecordNoBaseCase, kind.KindName)
		}
	}

	for _, param := range kind.Params {
		p.checkRecordsInhabited(param, checked)
	}
}

func (p *Parser) parseLabel(typ tokenType) int {
	tok := p.expect(typ, shared.ErrUnexpectedToken)
	regNum, err := strconv.Atoi(tok.Value)
	p.noerr(err)
	return regNum
}

func (p *Parser) parseBlockLabel() int {
	return p.parseLabel(TokenType_BlockLabel)
}

func (p *Parser) parseRegisterLabel() int {
	return p.parseLabel(TokenType_RegisterLabel)
}

func (p *Parser) parseDepth() int {
	tok := p.expect(TokenType_NumberLiteral, shared.ErrUnexpectedToken)
	depth, err := strconv.Atoi(tok.Value)
	p.noerr(err)
	return depth
}

func (p *Parser) parseErrorID() int {
	tok := p.expect(TokenType_NumberLiteral, shared.ErrUnexpectedToken)
	errorID, err := strconv.Atoi(tok.Value)
	p.noerr(err)
	return errorID
}

func (p *Parser) parseFieldLabel(b BlockInfo, recordReg int) int {
	fieldName := p.expect(TokenType_FieldLabel, shared.ErrUnexpectedToken).Value
	if len(b.Declarations) <= recordReg {
		p.fail(shared.ErrRegisterOutOfBounds, recordReg)
	}

	recordKind := b.Declarations[recordReg].Kind
	if recordKind.KindType != Kind_Record {
		p.fail(shared.ErrRegisterNotRecord, recordReg)
	}

	fieldIndex := RecordFieldIndex(recordKind, fieldName)
	if fieldIndex == -1 {
		p.fail(shared.ErrRecordNoField, fieldName)
	}

	return fieldIndex
}

func (p *Parser) parseLineLabel() string {
	tok := p.expect(TokenType_LineLabel, shared.ErrUnexpectedToken)
	return tok.Value
}
