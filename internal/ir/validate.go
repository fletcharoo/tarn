package ir

import (
	"fmt"

	"github.com/fletcharoo/tarn/internal/shared"
)

func (p *Program) Validate() error {
	if len(p.Blocks) == 0 {
		return shared.ErrNoBlocks
	}

	for _, b := range p.Blocks {
		if err := b.validateBlock(); err != nil {
			return err
		}
	}

	return nil
}

func (b BlockInfo) validateBlock() error {
	exitFound := false

	for _, instr := range b.Instructions {
		switch instr.Type {
		case Opcode_Exit:
			if exitFound {
				return shared.ErrMultipleExitFound
			}

			value, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}

			if !IsSameKind(b.ResultKind, value.Kind) {
				return shared.ErrExitKindNotResultKind
			}

			exitFound = true
		case Opcode_Add:
			if err := b.checkDeclarationNumber(instr.Param1); err != nil {
				return err
			}
			if err := b.checkDeclarationNumber(instr.Param2); err != nil {
				return err
			}
			if err := b.checkDeclarationNumber(instr.Param3); err != nil {
				return err
			}
		case Opcode_Subtract:
			if err := b.checkDeclarationNumber(instr.Param1); err != nil {
				return err
			}
			if err := b.checkDeclarationNumber(instr.Param2); err != nil {
				return err
			}
			if err := b.checkDeclarationNumber(instr.Param3); err != nil {
				return err
			}
		case Opcode_Multiply:
			if err := b.checkDeclarationNumber(instr.Param1); err != nil {
				return err
			}
			if err := b.checkDeclarationNumber(instr.Param2); err != nil {
				return err
			}
			if err := b.checkDeclarationNumber(instr.Param3); err != nil {
				return err
			}
		case Opcode_Divide:
			if err := b.checkDeclarationNumber(instr.Param1); err != nil {
				return err
			}
			if err := b.checkDeclarationNumber(instr.Param2); err != nil {
				return err
			}
			if err := b.checkDeclarationNumber(instr.Param3); err != nil {
				return err
			}
		case Opcode_Concat:
			if err := b.checkDeclarationString(instr.Param1); err != nil {
				return err
			}
			if err := b.checkDeclarationString(instr.Param2); err != nil {
				return err
			}
			if err := b.checkDeclarationString(instr.Param3); err != nil {
				return err
			}
		case Opcode_Copy:
			to, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}

			from, err := b.getDeclaration(instr.Param2)
			if err != nil {
				return err
			}

			if !IsSameKind(to.Kind, from.Kind) {
				return fmt.Errorf("%w: %d %d", shared.ErrRegistersNotSameKind, instr.Param1, instr.Param2)
			}
		case Opcode_ListNew:
			target, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}
			if len(target.Kind.Params) != 1 {
				return fmt.Errorf("%w: %d", shared.ErrListNoSubKind, instr.Param1)
			}

			if target.Kind.KindType != Kind_List {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotList, instr.Param1)
			}
		case Opcode_ListAdd:
			target, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}
			if target.Kind.KindType != Kind_List {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotList, instr.Param1)
			}
			if len(target.Kind.Params) != 1 {
				return fmt.Errorf("%w: %d", shared.ErrListNoSubKind, instr.Param1)
			}

			from, err := b.getDeclaration(instr.Param2)
			if err != nil {
				return err
			}
			if from.Kind.KindType != target.Kind.Params[0].KindType {
				return fmt.Errorf("%w: %d %d", shared.ErrRegisterNotListKind, instr.Param1, instr.Param2)
			}
		case Opcode_ListSet:
			target, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}
			if target.Kind.KindType != Kind_List {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotList, instr.Param1)
			}
			if len(target.Kind.Params) != 1 {
				return fmt.Errorf("%w: %d", shared.ErrListNoSubKind, instr.Param1)
			}

			index, err := b.getDeclaration(instr.Param2)
			if err != nil {
				return err
			}
			if index.Kind.KindType != Kind_Number {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotNumber, instr.Param2)
			}

			value, err := b.getDeclaration(instr.Param3)
			if err != nil {
				return err
			}
			if value.Kind.KindType != target.Kind.Params[0].KindType {
				return fmt.Errorf("%w: %d %d", shared.ErrRegisterNotListKind, instr.Param1, instr.Param3)
			}
		case Opcode_ListGet:
			from, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}
			if from.Kind.KindType != Kind_List {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotList, instr.Param1)
			}
			if len(from.Kind.Params) != 1 {
				return fmt.Errorf("%w: %d", shared.ErrListNoSubKind, instr.Param1)
			}

			to, err := b.getDeclaration(instr.Param2)
			if err != nil {
				return err
			}
			if to.Kind.KindType != from.Kind.Params[0].KindType {
				return fmt.Errorf("%w: %d %d", shared.ErrRegisterNotListKind, instr.Param1, instr.Param2)
			}

			index, err := b.getDeclaration(instr.Param3)
			if err != nil {
				return err
			}
			if index.Kind.KindType != Kind_Number {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotNumber, instr.Param3)
			}
		case Opcode_ListDel, Opcode_ListLen:
			target, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}
			if target.Kind.KindType != Kind_List {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotList, instr.Param1)
			}
			if len(target.Kind.Params) != 1 {
				return fmt.Errorf("%w: %d", shared.ErrListNoSubKind, instr.Param1)
			}

			index, err := b.getDeclaration(instr.Param2)
			if err != nil {
				return err
			}
			if index.Kind.KindType != Kind_Number {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotNumber, instr.Param2)
			}
		case Opcode_TupleNew:
			target, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}
			if len(target.Kind.Params) < 1 {
				return fmt.Errorf("%w: %d", shared.ErrTupleNoSubKind, instr.Param1)
			}

			if target.Kind.KindType != Kind_Tuple {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotTuple, instr.Param1)
			}
		case Opcode_TupleSet:
			target, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}
			if target.Kind.KindType != Kind_Tuple {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotTuple, instr.Param1)
			}
			if len(target.Kind.Params) < 1 {
				return fmt.Errorf("%w: %d", shared.ErrTupleNoSubKind, instr.Param1)
			}

			index, err := b.getDeclaration(instr.Param2)
			if err != nil {
				return err
			}
			if index.Kind.KindType != Kind_Number {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotNumber, instr.Param2)
			}

			if _, err := b.getDeclaration(instr.Param3); err != nil {
				return err
			}
		case Opcode_TupleGet:
			from, err := b.getDeclaration(instr.Param1)
			if err != nil {
				return err
			}
			if from.Kind.KindType != Kind_Tuple {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotTuple, instr.Param1)
			}
			if len(from.Kind.Params) < 1 {
				return fmt.Errorf("%w: %d", shared.ErrTupleNoSubKind, instr.Param1)
			}

			if _, err := b.getDeclaration(instr.Param2); err != nil {
				return err
			}

			index, err := b.getDeclaration(instr.Param3)
			if err != nil {
				return err
			}
			if index.Kind.KindType != Kind_Number {
				return fmt.Errorf("%w: %d", shared.ErrRegisterNotNumber, instr.Param3)
			}
		}
	}

	if !exitFound {
		return shared.ErrNoExit
	}

	return nil
}

func (b BlockInfo) getDeclaration(regNum int) (Value, error) {
	if len(b.Declarations) <= regNum {
		return Value{}, fmt.Errorf("%w: %d", shared.ErrRegisterOutOfBounds, regNum)
	}

	return b.Declarations[regNum], nil
}

func (b BlockInfo) checkDeclarationString(regNum int) error {
	value, err := b.getDeclaration(regNum)
	if err != nil {
		return err
	}

	if value.Kind.KindType != Kind_String {
		return fmt.Errorf("%w: %d", shared.ErrRegisterNotString, regNum)
	}

	return nil
}

func (b BlockInfo) checkDeclarationNumber(regNum int) error {
	value, err := b.getDeclaration(regNum)
	if err != nil {
		return err
	}

	if value.Kind.KindType != Kind_Number {
		return fmt.Errorf("%w: %d", shared.ErrRegisterNotNumber, regNum)
	}

	return nil
}
