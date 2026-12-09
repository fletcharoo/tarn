package ir

import (
	"fmt"

	"github.com/fletcharoo/tarn/internal/shared"
)

func (p *Program) Validate() (err error) {
	if len(p.Blocks) == 0 {
		return shared.ErrNoBlocks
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

	for _, b := range p.Blocks {
		b.validateBlock()
	}

	return nil
}

func (b BlockInfo) fail(err error, params ...any) {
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

func (b BlockInfo) noerr(err error, params ...any) {
	if err != nil {
		b.fail(err, params...)
	}
}

func (b BlockInfo) getDeclaration(regNum int) Value {
	if len(b.Declarations) <= regNum {
		b.fail(shared.ErrRegisterOutOfBounds, regNum)
	}

	return b.Declarations[regNum]
}

func (b BlockInfo) checkDeclarationString(regNum int) {
	value := b.getDeclaration(regNum)
	if value.Kind.KindType != Kind_String {
		b.fail(shared.ErrRegisterNotString, regNum)
	}
}

func (b BlockInfo) checkDeclarationNumber(regNum int) {
	value := b.getDeclaration(regNum)
	if value.Kind.KindType != Kind_Number {
		b.fail(shared.ErrRegisterNotNumber, regNum)
	}
}

func (b BlockInfo) checkDeclarationBool(regNum int) {
	value := b.getDeclaration(regNum)
	if value.Kind.KindType != Kind_Bool {
		b.fail(shared.ErrRegisterNotBool, regNum)
	}
}

func (b BlockInfo) checkUnionMember(unionRegNum, memberRegNum int) {
	union := b.getDeclaration(unionRegNum)
	b.expectKind(union.Kind.KindType, Kind_Union, shared.ErrRegisterNotUnion, unionRegNum)

	member := b.getDeclaration(memberRegNum)
	if unionMemberIndex(union.Kind, member.Kind) == -1 {
		b.fail(shared.ErrRegisterNotUnionMember, unionRegNum, memberRegNum)
	}
}

func (b BlockInfo) getRecordField(recordRegNum, fieldIndex int) KindInfo {
	record := b.getDeclaration(recordRegNum)
	b.expectKind(record.Kind.KindType, Kind_Record, shared.ErrRegisterNotRecord, recordRegNum)
	if fieldIndex < 0 || len(record.Kind.Params) <= fieldIndex {
		b.fail(shared.ErrRecordFieldOutOfBounds, recordRegNum, fieldIndex)
	}

	return record.Kind.Params[fieldIndex]
}

func (b BlockInfo) checkLineLabel(labelNum int) {
	if len(b.LineLabels) <= labelNum {
		b.fail(shared.ErrLineLabelNotDeclared, labelNum)
	}
	if b.LineLabels[labelNum] < 0 {
		b.fail(shared.ErrLineLabelNotDeclared, labelNum)
	}
}

func (b BlockInfo) expectKind(k1 kindType, k2 kindType, err error, params ...any) {
	if k1 != k2 {
		b.fail(err, params...)
	}
}

func (b BlockInfo) expectSameKind(k1 KindInfo, k2 KindInfo, err error, params ...any) {
	if !IsSameKind(k1, k2) {
		b.fail(err, params...)
	}
}

func (b BlockInfo) validateBlock() {
	exitFound := false

	for _, instr := range b.Instructions {
		switch instr.Type {
		case Opcode_Exit:
			if exitFound {
				b.fail(shared.ErrMultipleExitFound)
			}

			value := b.getDeclaration(instr.Param1)
			b.expectSameKind(b.ResultKind, value.Kind, shared.ErrExitKindNotResultKind)
			exitFound = true
		case Opcode_Add:
			b.checkDeclarationNumber(instr.Param1)
			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_Subtract:
			b.checkDeclarationNumber(instr.Param1)
			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_Multiply:
			b.checkDeclarationNumber(instr.Param1)
			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_Divide:
			b.checkDeclarationNumber(instr.Param1)
			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_Concat:
			b.checkDeclarationString(instr.Param1)
			b.checkDeclarationString(instr.Param2)
			b.checkDeclarationString(instr.Param3)
		case Opcode_Copy:
			to := b.getDeclaration(instr.Param1)
			from := b.getDeclaration(instr.Param2)
			b.expectSameKind(to.Kind, from.Kind, shared.ErrRegistersNotSameKind, instr.Param1, instr.Param2)
		case Opcode_ListNew:
			target := b.getDeclaration(instr.Param1)
			if len(target.Kind.Params) != 1 {
				b.fail(shared.ErrListNoSubKind, instr.Param1)
			}
			b.expectKind(target.Kind.KindType, Kind_List, shared.ErrRegisterNotList, instr.Param1)
		case Opcode_ListAdd:
			target := b.getDeclaration(instr.Param1)
			b.expectKind(target.Kind.KindType, Kind_List, shared.ErrRegisterNotList, instr.Param1)
			if len(target.Kind.Params) != 1 {
				b.fail(shared.ErrListNoSubKind, instr.Param1)
			}

			from := b.getDeclaration(instr.Param2)
			b.expectSameKind(from.Kind, target.Kind.Params[0], shared.ErrRegisterNotListKind, instr.Param1, instr.Param2)
		case Opcode_ListSet:
			target := b.getDeclaration(instr.Param1)
			b.expectKind(target.Kind.KindType, Kind_List, shared.ErrRegisterNotList, instr.Param1)
			if len(target.Kind.Params) != 1 {
				b.fail(shared.ErrListNoSubKind, instr.Param1)
			}

			index := b.getDeclaration(instr.Param2)
			b.expectKind(index.Kind.KindType, Kind_Number, shared.ErrRegisterNotNumber, instr.Param2)

			value := b.getDeclaration(instr.Param3)
			b.expectSameKind(value.Kind, target.Kind.Params[0], shared.ErrRegisterNotListKind, instr.Param1, instr.Param3)
		case Opcode_ListGet:
			from := b.getDeclaration(instr.Param1)
			b.expectKind(from.Kind.KindType, Kind_List, shared.ErrRegisterNotList, instr.Param1)
			if len(from.Kind.Params) != 1 {
				b.fail(shared.ErrListNoSubKind, instr.Param1)
			}

			to := b.getDeclaration(instr.Param2)
			b.expectSameKind(to.Kind, from.Kind.Params[0], shared.ErrRegisterNotListKind, instr.Param1, instr.Param2)

			index := b.getDeclaration(instr.Param3)
			b.expectKind(index.Kind.KindType, Kind_Number, shared.ErrRegisterNotNumber, instr.Param3)
		case Opcode_ListDel, Opcode_ListLen:
			target := b.getDeclaration(instr.Param1)
			b.expectKind(target.Kind.KindType, Kind_List, shared.ErrRegisterNotList, instr.Param1)
			if len(target.Kind.Params) != 1 {
				b.fail(shared.ErrListNoSubKind, instr.Param1)
			}

			index := b.getDeclaration(instr.Param2)
			b.expectKind(index.Kind.KindType, Kind_Number, shared.ErrRegisterNotNumber, instr.Param2)
		case Opcode_TupleNew:
			target := b.getDeclaration(instr.Param1)
			if len(target.Kind.Params) < 1 {
				b.fail(shared.ErrTupleNoSubKind, instr.Param1)
			}
			b.expectKind(target.Kind.KindType, Kind_Tuple, shared.ErrRegisterNotTuple, instr.Param1)
		case Opcode_TupleSet:
			target := b.getDeclaration(instr.Param1)
			b.expectKind(target.Kind.KindType, Kind_Tuple, shared.ErrRegisterNotTuple, instr.Param1)
			if len(target.Kind.Params) < 1 {
				b.fail(shared.ErrTupleNoSubKind, instr.Param1)
			}

			index := b.getDeclaration(instr.Param2)
			b.expectKind(index.Kind.KindType, Kind_Number, shared.ErrRegisterNotNumber, instr.Param2)

			b.getDeclaration(instr.Param3)
		case Opcode_TupleGet:
			from := b.getDeclaration(instr.Param1)
			b.expectKind(from.Kind.KindType, Kind_Tuple, shared.ErrRegisterNotTuple, instr.Param1)
			if len(from.Kind.Params) < 1 {
				b.fail(shared.ErrTupleNoSubKind, instr.Param1)
			}

			b.getDeclaration(instr.Param2)

			index := b.getDeclaration(instr.Param3)
			b.expectKind(index.Kind.KindType, Kind_Number, shared.ErrRegisterNotNumber, instr.Param3)
		case Opcode_UnionSet, Opcode_UnionGet:
			b.checkUnionMember(instr.Param1, instr.Param2)
		case Opcode_UnionIs:
			b.checkDeclarationBool(instr.Param1)
			b.checkUnionMember(instr.Param2, instr.Param3)
		case Opcode_RecordNew:
			target := b.getDeclaration(instr.Param1)
			b.expectKind(target.Kind.KindType, Kind_Record, shared.ErrRegisterNotRecord, instr.Param1)
		case Opcode_RecordSet:
			field := b.getRecordField(instr.Param1, instr.Param2)
			value := b.getDeclaration(instr.Param3)
			b.expectSameKind(value.Kind, field, shared.ErrRegisterNotRecordKind, instr.Param1, instr.Param3)
		case Opcode_RecordGet:
			field := b.getRecordField(instr.Param1, instr.Param3)
			to := b.getDeclaration(instr.Param2)
			b.expectSameKind(to.Kind, field, shared.ErrRegisterNotRecordKind, instr.Param1, instr.Param2)
		case Opcode_Equal, Opcode_NotEqual:
			b.checkDeclarationBool(instr.Param1)
			v1 := b.getDeclaration(instr.Param2)
			v2 := b.getDeclaration(instr.Param3)
			b.expectSameKind(v1.Kind, v2.Kind, shared.ErrRegistersNotSameKind, instr.Param2, instr.Param3)
		case Opcode_LessThan, Opcode_LessThanEqual, Opcode_GreaterThan, Opcode_GreaterThanEqual:
			b.checkDeclarationBool(instr.Param1)
			v1 := b.getDeclaration(instr.Param2)
			b.expectKind(v1.Kind.KindType, Kind_Number, shared.ErrRegisterNotNumber, instr.Param2)
			v2 := b.getDeclaration(instr.Param3)
			b.expectKind(v2.Kind.KindType, Kind_Number, shared.ErrRegisterNotNumber, instr.Param3)
		case Opcode_Not:
			b.checkDeclarationBool(instr.Param1)
			b.checkDeclarationBool(instr.Param2)
		case Opcode_LineLabel:
			continue
		case Opcode_Jump:
			b.checkLineLabel(instr.Param1)
		case Opcode_JumpIf:
			v1 := b.getDeclaration(instr.Param1)
			b.expectKind(v1.Kind.KindType, Kind_Bool, shared.ErrRegisterNotBool, instr.Param1)
			b.checkLineLabel(instr.Param2)
			b.checkLineLabel(instr.Param3)
		}
	}

	if !exitFound {
		b.fail(shared.ErrNoExit)
	}
}
