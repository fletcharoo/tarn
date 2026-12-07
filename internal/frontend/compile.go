package frontend

import (
	"errors"
	"fmt"

	"github.com/fletcharoo/tarn/internal/ir"
)

var (
	ErrEmptyBlock         = errors.New("block is empty; block must have at least 1 instruction")
	ErrExprNotSupported   = errors.New("expression type is not yet supported")
	ErrVariableNotDefined = errors.New("variable is not defined")
	ErrVariableNotMutable = errors.New("attempting to assign an immutable variable")
	ErrEmptyListLiteral   = errors.New("list literal is empty; lists must have at least 1 value")
	ErrListMixedKinds     = errors.New("list has mutliple different kinds; every value in a list must be of the same kind")
	ErrRegisterNotList    = errors.New("register is not of kind list")
)

type Compiler struct {
	program ir.Program
}

func Compile(input BlockEval) (ir.Program, error) {
	c := new(Compiler)
	if _, err := c.compileBlock(input.Expressions); err != nil {
		return ir.Program{}, err
	}
	return c.program, nil
}

type blockBuilder struct {
	block     ir.BlockInfo
	variables map[string]variableInfo
}

func (b *blockBuilder) declareRegister(value ir.Value) int {
	b.block.Declarations = append(b.block.Declarations, value)
	return len(b.block.Declarations) - 1
}

func (b *blockBuilder) getRegisterKind(regNum int) ir.KindInfo {
	return b.block.Declarations[regNum].Kind
}

func (b *blockBuilder) addInstruction(instr ir.Instruction) {
	b.block.Instructions = append(b.block.Instructions, instr)
}

type variableInfo struct {
	register int
	mutable  bool
	scope    int
}

func (c *Compiler) compileBlock(exprs []Expr) (int, error) {
	blockID := len(c.program.Blocks)
	c.program.Blocks = append(c.program.Blocks, ir.BlockInfo{})

	b := &blockBuilder{
		block:     ir.BlockInfo{BlockID: blockID},
		variables: map[string]variableInfo{},
	}
	result, err := c.compileExprs(b, exprs)
	if err != nil {
		return 0, err
	}

	b.block.ResultKind = b.block.Declarations[result].Kind
	b.addInstruction(ir.MakeInstructionExit(result))
	c.program.Blocks[blockID] = b.block
	return blockID, nil
}

func (c *Compiler) compileExprs(b *blockBuilder, exprs []Expr) (int, error) {
	if len(exprs) == 0 {
		return 0, ErrEmptyBlock
	}

	result := 0
	for _, e := range exprs {
		reg, err := c.compileExpr(b, e)
		if err != nil {
			return 0, err
		}

		result = reg
	}
	return result, nil
}

func (c *Compiler) compileExpr(b *blockBuilder, expr Expr) (int, error) {
	switch e := expr.(type) {
	case NumberLiteral:
		return b.declareRegister(ir.MakeValueNumber(e.Value)), nil
	case StringLiteral:
		return b.declareRegister(ir.MakeValueString(e.Value)), nil
	case BoolLiteralTrue:
		return b.declareRegister(ir.MakeValueBool(true)), nil
	case BoolLiteralFalse:
		return b.declareRegister(ir.MakeValueBool(false)), nil
	case BlockEval:
		for label, v := range b.variables {
			v.scope++
			b.variables[label] = v
		}

		regNum, err := c.compileExprs(b, e.Expressions)
		if err != nil {
			return 0, err
		}

		for label, v := range b.variables {
			if v.scope == 0 {
				delete(b.variables, label)
				continue
			}
			v.scope -= 1
			b.variables[label] = v
		}
		return regNum, nil
	case Operation:
		return c.compileOperation(b, e)
	case VariableReturn:
		varInfo, ok := b.variables[e.Label]
		if !ok {
			return 0, fmt.Errorf("%w: %s", ErrVariableNotDefined, e.Label)
		}
		return varInfo.register, nil
	case VariableAssign:
		varInfo, ok := b.variables[e.Label]

		if !ok {
			value, err := c.compileExpr(b, e.Value)
			if err != nil {
				return 0, err
			}

			register := b.declareRegister(b.block.Declarations[value])
			b.variables[e.Label] = variableInfo{
				register: register,
				mutable:  e.Mutable,
			}
			b.addInstruction(ir.MakeInstructionCopy(register, value))
			return register, nil
		}

		if !varInfo.mutable {
			return 0, fmt.Errorf("%w: %s", ErrVariableNotMutable, e.Label)
		}

		value, err := c.compileExpr(b, e.Value)
		if err != nil {
			return 0, err
		}
		b.addInstruction(ir.MakeInstructionCopy(varInfo.register, value))
		return varInfo.register, nil
	case ListLiteral:
		if len(e.Values) == 0 {
			return 0, ErrEmptyListLiteral
		}

		regNums := make([]int, len(e.Values))
		for i, value := range e.Values {
			reg, err := c.compileExpr(b, value)
			if err != nil {
				return 0, err
			}
			regNums[i] = reg
		}

		subKind := b.getRegisterKind(regNums[0])
		for _, reg := range regNums {
			if !ir.IsSameKind(subKind, b.getRegisterKind(reg)) {
				return 0, ErrListMixedKinds
			}
		}

		listReg := b.declareRegister(ir.MakeValueList(subKind, nil))
		b.addInstruction(ir.MakeInstructionListNew(listReg))
		for _, reg := range regNums {
			b.addInstruction(ir.MakeInstructionListAdd(listReg, reg))
		}

		return listReg, nil
	case ListIndex:
		var listReg int
		switch lst := e.List.(type) {
		case ListLiteral, VariableReturn:
			reg, err := c.compileExpr(b, lst)
			if err != nil {
				return 0, err
			}
			listReg = reg
		default:
			return 0, fmt.Errorf("%w: indexing %T", ErrExprNotSupported, e.List)
		}

		indexReg, err := c.compileExpr(b, e.Index)
		if err != nil {
			return 0, err
		}

		listKind := b.getRegisterKind(listReg)
		resultReg := b.declareRegister(ir.Value{Kind: listKind.Params[0]})
		b.addInstruction(ir.MakeInstructionListGet(listReg, resultReg, indexReg))
		return resultReg, nil
	case ListSet:
		target, ok := e.List.(VariableReturn)
		if !ok {
			return 0, fmt.Errorf("%w: %T", ErrExprNotSupported, e.List)
		}

		varInfo, ok := b.variables[target.Label]
		if !ok {
			return 0, fmt.Errorf("%w: %s", ErrVariableNotDefined, target.Label)
		}
		if !varInfo.mutable {
			return 0, fmt.Errorf("%w: %s", ErrVariableNotMutable, target.Label)
		}

		indexReg, err := c.compileExpr(b, e.Index)
		if err != nil {
			return 0, err
		}

		valueReg, err := c.compileExpr(b, e.Value)
		if err != nil {
			return 0, err
		}

		b.addInstruction(ir.MakeInstructionListSet(varInfo.register, indexReg, valueReg))
		return varInfo.register, nil
	default:
		return 0, fmt.Errorf("%w: %T", ErrExprNotSupported, expr)
	}
}

func (c *Compiler) compileOperation(b *blockBuilder, operation Operation) (int, error) {
	left, err := c.compileExpr(b, operation.Left)
	if err != nil {
		return 0, err
	}

	right, err := c.compileExpr(b, operation.Right)
	if err != nil {
		return 0, err
	}

	var instr ir.Instruction
	switch operation.OperatorType {
	case TokenType_Plus:
		param1 := b.declareRegister(ir.MakeValueNumber(0))
		instr = ir.MakeInstructionAdd(param1, left, right)
	case TokenType_Hyphen:
		param1 := b.declareRegister(ir.MakeValueNumber(0))
		instr = ir.MakeInstructionSubtract(param1, left, right)
	case TokenType_Asterisk:
		param1 := b.declareRegister(ir.MakeValueNumber(0))
		instr = ir.MakeInstructionMultiply(param1, left, right)
	case TokenType_ForwardSlash:
		param1 := b.declareRegister(ir.MakeValueNumber(0))
		instr = ir.MakeInstructionDivide(param1, left, right)
	case TokenType_Concat:
		param1 := b.declareRegister(ir.MakeValueString(""))
		instr = ir.MakeInstructionConcat(param1, left, right)
	}

	b.addInstruction(instr)
	return instr.Param1, nil
}
