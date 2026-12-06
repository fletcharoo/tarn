package frontend

import (
	"errors"
	"fmt"

	"github.com/fletcharoo/tarn/internal/ir"
)

var (
	errEmptyBlock       = errors.New("block is empty; block must have at least 1 instruction")
	errExprNotSupported = errors.New("expression type is not yet supported")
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
	block ir.BlockInfo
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

func (c *Compiler) compileBlock(exprs []Expr) (int, error) {
	blockID := len(c.program.Blocks)
	c.program.Blocks = append(c.program.Blocks, ir.BlockInfo{})

	b := &blockBuilder{block: ir.BlockInfo{BlockID: blockID}}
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
		return 0, errEmptyBlock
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
	case BlockEval:
		return c.compileExprs(b, e.Expressions)
	case Operation:
		return c.compileOperation(b, e)
	default:
		return 0, fmt.Errorf("%w: %T", errExprNotSupported, expr)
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
