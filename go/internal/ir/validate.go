package ir

import (
	"fmt"

	"github.com/fletcharoo/tarn/go/internal/shared"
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
		b.validateBlock(p.Blocks)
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

func (b BlockInfo) checkDeclarationError(regNum int) {
	value := b.getDeclaration(regNum)
	if value.Kind.KindType != Kind_Error {
		b.fail(shared.ErrRegisterNotError, regNum)
	}
}

func (b BlockInfo) getMapKind(regNum int) KindInfo {
	value := b.getDeclaration(regNum)
	b.expectKind(value.Kind.KindType, Kind_Map, shared.ErrRegisterNotMap, regNum)
	return value.Kind
}

func (b BlockInfo) checkMapKey(mapKind KindInfo, mapRegNum, keyRegNum int) {
	key := b.getDeclaration(keyRegNum)
	b.expectSameKind(key.Kind, mapKind.Params[0], shared.ErrRegisterNotMapKeyKind, mapRegNum, keyRegNum)
}

func (b BlockInfo) checkMapValue(mapKind KindInfo, mapRegNum, valueRegNum int) {
	value := b.getDeclaration(valueRegNum)
	b.expectSameKind(value.Kind, mapKind.Params[1], shared.ErrRegisterNotMapValueKind, mapRegNum, valueRegNum)
}

func (b BlockInfo) checkUnionMember(unionRegNum, memberRegNum int) {
	union := b.getDeclaration(unionRegNum)
	b.expectKind(union.Kind.KindType, Kind_Union, shared.ErrRegisterNotUnion, unionRegNum)

	member := b.getDeclaration(memberRegNum)
	if UnionMemberIndex(union.Kind, member.Kind) == -1 {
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

func (b BlockInfo) getOuterDeclaration(blocks []BlockInfo, depth, regNum int) Value {
	if depth < 1 {
		b.fail(shared.ErrOuterDepthInvalid, depth)
	}

	ancestor := b
	for range depth {
		if !ancestor.HasParent {
			b.fail(shared.ErrBlockNoParent, ancestor.BlockID)
		}
		if ancestor.ParentID < 0 || len(blocks) <= ancestor.ParentID {
			b.fail(shared.ErrBlockNotFound, ancestor.ParentID)
		}
		ancestor = blocks[ancestor.ParentID]
	}

	return ancestor.getDeclaration(regNum)
}

func functionKindOfBlock(block BlockInfo) KindInfo {
	if block.HasParam {
		return MakeKindFunction([]KindInfo{block.ParamKind, block.ResultKind})
	}

	return MakeKindFunction([]KindInfo{block.ResultKind})
}

func (b BlockInfo) checkCallArg(functionRegNum, argRegNum int) {
	function := b.getDeclaration(functionRegNum)
	hasParam := len(function.Kind.Params) == 2
	hasArg := argRegNum != -1
	if hasParam != hasArg {
		b.fail(shared.ErrCallArgMismatch, functionRegNum)
	}
	if hasArg {
		arg := b.getDeclaration(argRegNum)
		b.expectSameKind(arg.Kind, function.Kind.Params[0], shared.ErrRegisterNotParamKind, functionRegNum, argRegNum)
	}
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

func (b BlockInfo) validateBlock(blocks []BlockInfo) {
	if b.BlockID == 0 && b.HasParam {
		b.fail(shared.ErrEntryBlockHasParam)
	}

	if b.BlockID == 0 && b.HasParent {
		b.fail(shared.ErrEntryBlockHasParent)
	}

	if b.BlockID == 0 && b.IsExtern {
		b.fail(shared.ErrEntryBlockExtern)
	}

	if b.IsExtern {
		b.validateExternBlock()
		return
	}

	if b.HasParent && (b.ParentID < 0 || len(blocks) <= b.ParentID) {
		b.fail(shared.ErrBlockNotFound, b.ParentID)
	}

	for _, instr := range b.Instructions {
		switch instr.Type {
		case Opcode_Exit:
			value := b.getDeclaration(instr.Param1)
			b.expectSameKind(b.ResultKind, value.Kind, shared.ErrExitKindNotResultKind)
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
		case Opcode_Remainder:
			b.checkDeclarationNumber(instr.Param1)
			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_IntegerDivide:
			b.checkDeclarationNumber(instr.Param1)
			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_Power:
			b.checkDeclarationNumber(instr.Param1)
			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_Modulo:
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
			to := b.getDeclaration(instr.Param2)
			if from.Kind.KindType == Kind_Error {
				b.expectKind(to.Kind.KindType, Kind_Error, shared.ErrRegisterNotError, instr.Param2)
			} else {
				b.expectKind(from.Kind.KindType, Kind_List, shared.ErrRegisterNotList, instr.Param1)
				if len(from.Kind.Params) != 1 {
					b.fail(shared.ErrListNoSubKind, instr.Param1)
				}

				b.expectSameKind(to.Kind, from.Kind.Params[0], shared.ErrRegisterNotListKind, instr.Param1, instr.Param2)
			}

			index := b.getDeclaration(instr.Param3)
			b.expectKind(index.Kind.KindType, Kind_Number, shared.ErrRegisterNotNumber, instr.Param3)
		case Opcode_ListDel:
			target := b.getDeclaration(instr.Param1)
			b.expectKind(target.Kind.KindType, Kind_List, shared.ErrRegisterNotList, instr.Param1)
			if len(target.Kind.Params) != 1 {
				b.fail(shared.ErrListNoSubKind, instr.Param1)
			}

			index := b.getDeclaration(instr.Param2)
			b.expectKind(index.Kind.KindType, Kind_Number, shared.ErrRegisterNotNumber, instr.Param2)
		case Opcode_ListSlice:
			target := b.getDeclaration(instr.Param1)
			b.expectKind(target.Kind.KindType, Kind_List, shared.ErrRegisterNotList, instr.Param1)
			if len(target.Kind.Params) != 1 {
				b.fail(shared.ErrListNoSubKind, instr.Param1)
			}

			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_StrGet:
			b.checkDeclarationString(instr.Param1)
			b.checkDeclarationString(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_StrSet:
			b.checkDeclarationString(instr.Param1)
			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationString(instr.Param3)
		case Opcode_StrSlice:
			b.checkDeclarationString(instr.Param1)
			b.checkDeclarationNumber(instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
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
		case Opcode_FunctionNew:
			target := b.getDeclaration(instr.Param1)
			b.expectKind(target.Kind.KindType, Kind_Function, shared.ErrRegisterNotFunction, instr.Param1)
			if instr.Param2 < 0 || len(blocks) <= instr.Param2 {
				b.fail(shared.ErrBlockNotFound, instr.Param2)
			}

			child := blocks[instr.Param2]
			if !child.IsExtern && (!child.HasParent || child.ParentID != b.BlockID) {
				b.fail(shared.ErrBlockNotChild, instr.Param2)
			}
			b.expectSameKind(target.Kind, functionKindOfBlock(child), shared.ErrFunctionKindMismatch, instr.Param1, instr.Param2)
		case Opcode_Call:
			function := b.getDeclaration(instr.Param2)
			b.expectKind(function.Kind.KindType, Kind_Function, shared.ErrRegisterNotFunction, instr.Param2)

			to := b.getDeclaration(instr.Param1)
			resultKind := function.Kind.Params[len(function.Kind.Params)-1]
			b.expectSameKind(to.Kind, resultKind, shared.ErrRegisterNotResultKind, instr.Param2, instr.Param1)

			b.checkCallArg(instr.Param2, instr.Param3)
		case Opcode_TailCall:
			function := b.getDeclaration(instr.Param1)
			b.expectKind(function.Kind.KindType, Kind_Function, shared.ErrRegisterNotFunction, instr.Param1)

			resultKind := function.Kind.Params[len(function.Kind.Params)-1]
			b.expectSameKind(b.ResultKind, resultKind, shared.ErrTailCallResultKind, instr.Param1)

			b.checkCallArg(instr.Param1, instr.Param2)
		case Opcode_Spawn:
			function := b.getDeclaration(instr.Param2)
			b.expectKind(function.Kind.KindType, Kind_Function, shared.ErrRegisterNotFunction, instr.Param2)

			to := b.getDeclaration(instr.Param1)
			b.expectKind(to.Kind.KindType, Kind_Routine, shared.ErrRegisterNotRoutine, instr.Param1)
			resultKind := function.Kind.Params[len(function.Kind.Params)-1]
			b.expectSameKind(to.Kind.Params[0], resultKind, shared.ErrRegisterNotResultKind, instr.Param2, instr.Param1)

			b.checkCallArg(instr.Param2, instr.Param3)
		case Opcode_Wait:
			to := b.getDeclaration(instr.Param1)
			from := b.getDeclaration(instr.Param2)
			if !IsWaitedKind(to.Kind, from.Kind) {
				b.fail(shared.ErrRegisterNotWaitedKind, instr.Param1, instr.Param2)
			}
		case Opcode_OuterGet:
			to := b.getDeclaration(instr.Param1)
			from := b.getOuterDeclaration(blocks, instr.Param2, instr.Param3)
			b.expectSameKind(to.Kind, from.Kind, shared.ErrRegistersNotSameKind, instr.Param1, instr.Param3)
		case Opcode_OuterSet:
			to := b.getOuterDeclaration(blocks, instr.Param1, instr.Param2)
			from := b.getDeclaration(instr.Param3)
			b.expectSameKind(to.Kind, from.Kind, shared.ErrRegistersNotSameKind, instr.Param2, instr.Param3)
		case Opcode_ToString:
			b.checkDeclarationString(instr.Param1)
			b.getDeclaration(instr.Param2)
		case Opcode_ToNumber:
			destination := b.getDeclaration(instr.Param1)
			isNumberOrError := destination.Kind.KindType == Kind_Union &&
				len(destination.Kind.Params) == 2 &&
				UnionMemberIndex(destination.Kind, MakeKindNumber()) != -1 &&
				UnionMemberIndex(destination.Kind, MakeKindError()) != -1
			if !isNumberOrError {
				b.fail(shared.ErrToNumberDestKind, instr.Param1)
			}
			b.checkDeclarationString(instr.Param2)
			if instr.Param3 < 0 {
				b.fail(shared.ErrErrorIDInvalid, instr.Param3)
			}
		case Opcode_Len:
			b.checkDeclarationNumber(instr.Param1)
			source := b.getDeclaration(instr.Param2)
			switch source.Kind.KindType {
			case Kind_String, Kind_List, Kind_Tuple, Kind_Record, Kind_Error, Kind_Map:
			default:
				b.fail(shared.ErrLenUnsupportedKind, instr.Param2)
			}
		case Opcode_Panic:
			b.checkDeclarationString(instr.Param1)
		case Opcode_ErrorNew:
			b.checkDeclarationError(instr.Param1)
			b.checkDeclarationString(instr.Param2)
			if instr.Param3 < 0 {
				b.fail(shared.ErrErrorIDInvalid, instr.Param3)
			}
		case Opcode_ErrorConcat:
			b.checkDeclarationError(instr.Param1)
			b.checkDeclarationError(instr.Param2)
			part := b.getDeclaration(instr.Param3)
			switch part.Kind.KindType {
			case Kind_Error, Kind_String:
			default:
				b.fail(shared.ErrErrorPartKind, instr.Param3)
			}
		case Opcode_ErrorIs:
			b.checkDeclarationBool(instr.Param1)
			b.checkDeclarationError(instr.Param2)
			b.checkDeclarationError(instr.Param3)
		case Opcode_MapNew:
			b.getMapKind(instr.Param1)
		case Opcode_MapSet:
			mapKind := b.getMapKind(instr.Param1)
			b.checkMapKey(mapKind, instr.Param1, instr.Param2)
			b.checkMapValue(mapKind, instr.Param1, instr.Param3)
		case Opcode_MapHas:
			b.checkDeclarationBool(instr.Param1)
			mapKind := b.getMapKind(instr.Param2)
			b.checkMapKey(mapKind, instr.Param2, instr.Param3)
		case Opcode_MapGet:
			mapKind := b.getMapKind(instr.Param1)
			b.checkMapValue(mapKind, instr.Param1, instr.Param2)
			b.checkMapKey(mapKind, instr.Param1, instr.Param3)
		case Opcode_MapKeyAt:
			mapKind := b.getMapKind(instr.Param1)
			b.checkMapKey(mapKind, instr.Param1, instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
		case Opcode_MapValueAt:
			mapKind := b.getMapKind(instr.Param1)
			b.checkMapValue(mapKind, instr.Param1, instr.Param2)
			b.checkDeclarationNumber(instr.Param3)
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

	if len(b.Instructions) == 0 || !isTerminator(b.Instructions[len(b.Instructions)-1].Type) {
		b.fail(shared.ErrNoExit)
	}
}

func (b BlockInfo) validateExternBlock() {
	if b.HasParent {
		b.fail(shared.ErrExternHasParent)
	}

	paramCount := 0
	if b.HasParam {
		paramCount = 1
	}
	if len(b.Instructions) != 0 || len(b.Declarations) != paramCount {
		b.fail(shared.ErrExternHasBody)
	}

	if !isValidExternName(b.ExternName) {
		b.fail(shared.ErrExternNameInvalid, b.ExternName)
	}
}

func isValidExternName(name string) bool {
	if name == "" {
		return false
	}

	for _, r := range name {
		isLetter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		isDigit := r >= '0' && r <= '9'
		if !isLetter && !isDigit && r != '_' && r != '.' {
			return false
		}
	}

	return true
}

func isTerminator(op opcode) bool {
	switch op {
	case Opcode_Exit, Opcode_TailCall, Opcode_Jump, Opcode_JumpIf, Opcode_Unreachable, Opcode_Panic:
		return true
	}
	return false
}
