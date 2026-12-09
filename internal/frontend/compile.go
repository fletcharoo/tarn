package frontend

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/fletcharoo/tarn/internal/ir"
	"github.com/fletcharoo/tarn/internal/shared"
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
	block  ir.BlockInfo
	scopes []map[string]variableInfo
	labels int
}

func (b *blockBuilder) newLabel() int {
	b.labels++
	return b.labels - 1
}

func (b *blockBuilder) pushScope() {
	b.scopes = append(b.scopes, map[string]variableInfo{})
}

func (b *blockBuilder) popScope() {
	b.scopes = b.scopes[:len(b.scopes)-1]
}

func (b *blockBuilder) lookupVariable(label string) (variableInfo, bool) {
	for i := len(b.scopes) - 1; i >= 0; i-- {
		if v, ok := b.scopes[i][label]; ok {
			return v, true
		}
	}
	return variableInfo{}, false
}

func (b *blockBuilder) declareVariable(label string, v variableInfo) {
	b.scopes[len(b.scopes)-1][label] = v
}

func (b *blockBuilder) declareBinding(label string, register int) {
	if label == "_" {
		return
	}

	b.declareVariable(label, variableInfo{register: register})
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

func (b *blockBuilder) convertToKind(kind ir.KindInfo, valueReg int) (int, error) {
	valueKind := b.getRegisterKind(valueReg)
	if ir.IsSameKind(kind, valueKind) {
		return valueReg, nil
	}

	if !isUnionMember(kind, valueKind) {
		return 0, shared.ErrTypeMismatch
	}

	unionReg := b.declareRegister(ir.Value{Kind: kind})
	b.addInstruction(ir.MakeInstructionUnionSet(unionReg, valueReg))
	return unionReg, nil
}

func isUnionMember(unionKind, kind ir.KindInfo) bool {
	if unionKind.KindType != ir.Kind_Union {
		return false
	}

	return slices.ContainsFunc(unionKind.Params, func(member ir.KindInfo) bool {
		return ir.IsSameKind(member, kind)
	})
}

type variableInfo struct {
	register int
	mutable  bool
}

func (c *Compiler) compileBlock(exprs []Expr) (int, error) {
	blockID := len(c.program.Blocks)
	c.program.Blocks = append(c.program.Blocks, ir.BlockInfo{})

	b := &blockBuilder{
		block: ir.BlockInfo{BlockID: blockID},
	}
	b.pushScope()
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
		return 0, shared.ErrEmptyBlock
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
		b.pushScope()
		regNum, err := c.compileExprs(b, e.Expressions)
		b.popScope()
		return regNum, err
	case Operation:
		return c.compileOperation(b, e)
	case VariableReturn:
		varInfo, ok := b.lookupVariable(e.Label)
		if !ok {
			return 0, fmt.Errorf("%w: %s", shared.ErrVariableNotDefined, e.Label)
		}
		return varInfo.register, nil
	case VariableAssign:
		varInfo, ok := b.lookupVariable(e.Label)

		if !ok {
			value, err := c.compileExpr(b, e.Value)
			if err != nil {
				return 0, err
			}

			kind, err := variableKind(b, e, value)
			if err != nil {
				return 0, err
			}

			converted, err := b.convertToKind(kind, value)
			if err != nil {
				return 0, fmt.Errorf("%w: %s is declared as %s", err, e.Label, e.Annotation)
			}

			register := b.declareRegister(ir.Value{Kind: kind})
			b.declareVariable(e.Label, variableInfo{
				register: register,
				mutable:  e.Mutable,
			})
			b.addInstruction(ir.MakeInstructionCopy(register, converted))
			return register, nil
		}

		if !varInfo.mutable {
			return 0, fmt.Errorf("%w: %s", shared.ErrVariableNotMutable, e.Label)
		}

		value, err := c.compileExpr(b, e.Value)
		if err != nil {
			return 0, err
		}

		if err := checkAnnotation(b, e, varInfo.register); err != nil {
			return 0, err
		}

		converted, err := b.convertToKind(b.getRegisterKind(varInfo.register), value)
		if err != nil {
			return 0, fmt.Errorf("%w: %s", err, e.Label)
		}

		b.addInstruction(ir.MakeInstructionCopy(varInfo.register, converted))
		return varInfo.register, nil
	case ListLiteral:
		if len(e.Values) == 0 {
			return 0, shared.ErrEmptyListLiteral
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
				return 0, shared.ErrListMixedKinds
			}
		}

		listReg := b.declareRegister(ir.MakeValueList(subKind, nil))
		b.addInstruction(ir.MakeInstructionListNew(listReg))
		for _, reg := range regNums {
			b.addInstruction(ir.MakeInstructionListAdd(listReg, reg))
		}

		return listReg, nil
	case TupleLiteral:
		return c.compileTupleLiteral(b, e)
	case Index:
		return c.compileIndex(b, e)
	case IndexSet:
		return c.compileIndexSet(b, e)
	case Match:
		return c.compileMatch(b, e)
	case EachList:
		return c.compileEachList(b, e)
	case EachRange:
		return c.compileEachRange(b, e)
	default:
		return 0, fmt.Errorf("%w: %T", shared.ErrExprNotSupported, expr)
	}
}

func variableKind(b *blockBuilder, assign VariableAssign, value int) (ir.KindInfo, error) {
	if assign.Annotation == nil {
		return b.getRegisterKind(value), nil
	}

	return resolveType(*assign.Annotation)
}

func checkAnnotation(b *blockBuilder, assign VariableAssign, value int) error {
	if assign.Annotation == nil {
		return nil
	}

	kind, err := resolveType(*assign.Annotation)
	if err != nil {
		return err
	}

	if !ir.IsSameKind(kind, b.getRegisterKind(value)) {
		return fmt.Errorf("%w: %s is declared as %s", shared.ErrTypeMismatch, assign.Label, assign.Annotation)
	}

	return nil
}

func resolveType(t TypeAnnotation) (ir.KindInfo, error) {
	if len(t.Members) != 0 {
		return resolveUnionType(t)
	}

	params := make([]ir.KindInfo, len(t.Params))
	for i, p := range t.Params {
		kind, err := resolveType(p)
		if err != nil {
			return ir.KindInfo{}, err
		}
		params[i] = kind
	}

	switch t.Name {
	case "number", "string", "bool":
		if len(params) != 0 {
			return ir.KindInfo{}, fmt.Errorf("%w: %s takes no type parameters", shared.ErrInvalidTypeParams, t)
		}
	case "list":
		if len(params) != 1 {
			return ir.KindInfo{}, fmt.Errorf("%w: %s takes exactly 1 type parameter", shared.ErrInvalidTypeParams, t)
		}
	case "tuple":
		if len(params) == 0 {
			return ir.KindInfo{}, fmt.Errorf("%w: %s takes at least 1 type parameter", shared.ErrInvalidTypeParams, t)
		}
	}

	switch t.Name {
	case "number":
		return ir.MakeKindNumber(), nil
	case "string":
		return ir.MakeKindString(), nil
	case "bool":
		return ir.MakeKindBool(), nil
	case "list":
		return ir.MakeKindList(params[0]), nil
	case "tuple":
		return ir.MakeKindTuple(params), nil
	}

	return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnknownType, t.Name)
}

func resolveUnionType(t TypeAnnotation) (ir.KindInfo, error) {
	members := make([]ir.KindInfo, len(t.Members))
	for i, m := range t.Members {
		kind, err := resolveType(m)
		if err != nil {
			return ir.KindInfo{}, err
		}
		members[i] = kind
	}

	slices.SortFunc(members, func(a, b ir.KindInfo) int {
		return strings.Compare(fmt.Sprint(a), fmt.Sprint(b))
	})

	for i := 1; i < len(members); i++ {
		if ir.IsSameKind(members[i-1], members[i]) {
			return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnionDuplicateKind, t)
		}
	}

	return ir.MakeKindUnion(members), nil
}

func (c *Compiler) compileTupleLiteral(b *blockBuilder, tuple TupleLiteral) (int, error) {
	if len(tuple.Values) == 0 {
		return 0, shared.ErrEmptyTupleLiteral
	}

	regNums := make([]int, len(tuple.Values))
	subKinds := make([]ir.KindInfo, len(tuple.Values))
	for i, value := range tuple.Values {
		reg, err := c.compileExpr(b, value)
		if err != nil {
			return 0, err
		}
		regNums[i] = reg
		subKinds[i] = b.getRegisterKind(reg)
	}

	tupleReg := b.declareRegister(ir.MakeValueTuple(subKinds, nil))
	b.addInstruction(ir.MakeInstructionTupleNew(tupleReg))
	for i, reg := range regNums {
		indexReg := b.declareRegister(ir.MakeValueNumber(float64(i)))
		b.addInstruction(ir.MakeInstructionTupleSet(tupleReg, indexReg, reg))
	}

	return tupleReg, nil
}

func (c *Compiler) compileIndex(b *blockBuilder, index Index) (int, error) {
	targetReg, err := c.compileExpr(b, index.Target)
	if err != nil {
		return 0, err
	}

	targetKind := b.getRegisterKind(targetReg)
	switch targetKind.KindType {
	case ir.Kind_List:
		indexReg, err := c.compileExpr(b, index.Index)
		if err != nil {
			return 0, err
		}

		resultReg := b.declareRegister(ir.Value{Kind: targetKind.Params[0]})
		b.addInstruction(ir.MakeInstructionListGet(targetReg, resultReg, indexReg))
		return resultReg, nil
	case ir.Kind_Tuple:
		i, err := tupleIndex(targetKind, index.Index)
		if err != nil {
			return 0, err
		}

		indexReg := b.declareRegister(ir.MakeValueNumber(float64(i)))
		resultReg := b.declareRegister(ir.Value{Kind: targetKind.Params[i]})
		b.addInstruction(ir.MakeInstructionTupleGet(targetReg, resultReg, indexReg))
		return resultReg, nil
	}

	return 0, fmt.Errorf("%w: %T", shared.ErrNotIndexable, index.Target)
}

func tupleIndex(tupleKind ir.KindInfo, expr Expr) (int, error) {
	lit, ok := expr.(NumberLiteral)
	if !ok || lit.Value != math.Trunc(lit.Value) {
		return 0, fmt.Errorf("%w: %T", shared.ErrTupleIndexNotLiteral, expr)
	}

	if lit.Value < 0 || lit.Value >= float64(len(tupleKind.Params)) {
		return 0, fmt.Errorf("%w: index %v, length %d", shared.ErrTupleIndexOutOfBounds, lit.Value, len(tupleKind.Params))
	}

	return int(lit.Value), nil
}

func (c *Compiler) compileIndexSet(b *blockBuilder, set IndexSet) (int, error) {
	if err := c.checkAssignable(b, set.Target); err != nil {
		return 0, err
	}

	valueReg, err := c.compileExpr(b, set.Value)
	if err != nil {
		return 0, err
	}

	return c.compileSet(b, set.Target, set.Index, valueReg)
}

func (c *Compiler) checkAssignable(b *blockBuilder, target Expr) error {
	switch t := target.(type) {
	case VariableReturn:
		varInfo, ok := b.lookupVariable(t.Label)
		if !ok {
			return fmt.Errorf("%w: %s", shared.ErrVariableNotDefined, t.Label)
		}
		if !varInfo.mutable {
			return fmt.Errorf("%w: %s", shared.ErrVariableNotMutable, t.Label)
		}
		return nil
	case Index:
		return c.checkAssignable(b, t.Target)
	}

	return fmt.Errorf("%w: %T", shared.ErrInvalidAssignment, target)
}

func (c *Compiler) compileSet(b *blockBuilder, target Expr, index Expr, valueReg int) (int, error) {
	var targetReg int
	switch t := target.(type) {
	case VariableReturn:
		varInfo, _ := b.lookupVariable(t.Label)
		targetReg = varInfo.register
	case Index:
		reg, err := c.compileIndex(b, t)
		if err != nil {
			return 0, err
		}
		targetReg = reg
	default:
		return 0, fmt.Errorf("%w: %T", shared.ErrInvalidAssignment, target)
	}

	targetKind := b.getRegisterKind(targetReg)
	switch targetKind.KindType {
	case ir.Kind_List:
		elementReg, err := b.convertToKind(targetKind.Params[0], valueReg)
		if err != nil {
			return 0, shared.ErrRegisterNotListKind
		}

		indexReg, err := c.compileExpr(b, index)
		if err != nil {
			return 0, err
		}

		b.addInstruction(ir.MakeInstructionListSet(targetReg, indexReg, elementReg))
	case ir.Kind_Tuple:
		i, err := tupleIndex(targetKind, index)
		if err != nil {
			return 0, err
		}

		elementReg, err := b.convertToKind(targetKind.Params[i], valueReg)
		if err != nil {
			return 0, fmt.Errorf("%w: index %d", shared.ErrRegisterNotTupleKind, i)
		}

		indexReg := b.declareRegister(ir.MakeValueNumber(float64(i)))
		b.addInstruction(ir.MakeInstructionTupleSet(targetReg, indexReg, elementReg))
	default:
		return 0, fmt.Errorf("%w: %T", shared.ErrNotIndexable, target)
	}

	if parent, ok := target.(Index); ok {
		return c.compileSet(b, parent.Target, parent.Index, targetReg)
	}

	return targetReg, nil
}

func (c *Compiler) compileMatch(b *blockBuilder, match Match) (int, error) {
	subjectReg := -1
	var subjectKind ir.KindInfo
	if match.Subject != nil {
		reg, err := c.compileExpr(b, match.Subject)
		if err != nil {
			return 0, err
		}
		subjectReg = reg
		subjectKind = b.getRegisterKind(reg)
	}

	resultReg := -1
	endLabel := b.newLabel()
	for _, arm := range match.Arms {
		nextLabel := b.newLabel()
		if !arm.Default {
			condReg, err := c.compileMatchCondition(b, arm, subjectReg)
			if err != nil {
				return 0, err
			}

			bodyLabel := b.newLabel()
			b.addInstruction(ir.MakeInstructionJumpIf(condReg, bodyLabel, nextLabel))
			b.addInstruction(ir.MakeInstructionLineLabel(bodyLabel))
		}

		bodyReg, err := c.compileMatchArmBody(b, arm, subjectReg)
		if err != nil {
			return 0, err
		}

		if resultReg == -1 {
			resultReg = b.declareRegister(ir.Value{Kind: b.getRegisterKind(bodyReg)})
		}

		if !ir.IsSameKind(b.getRegisterKind(resultReg), b.getRegisterKind(bodyReg)) {
			return 0, shared.ErrMatchArmKindMismatch
		}

		b.addInstruction(ir.MakeInstructionCopy(resultReg, bodyReg))
		b.addInstruction(ir.MakeInstructionJump(endLabel))
		b.addInstruction(ir.MakeInstructionLineLabel(nextLabel))
	}
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))

	if !isMatchExhaustive(match, subjectKind) {
		return 0, shared.ErrMatchNotExhaustive
	}

	return resultReg, nil
}

func (c *Compiler) compileMatchCondition(b *blockBuilder, arm MatchArm, subjectReg int) (int, error) {
	if arm.Type != nil {
		return c.compileMatchTypeCondition(b, arm, subjectReg)
	}

	patternReg, err := c.compileExpr(b, arm.Pattern)
	if err != nil {
		return 0, err
	}

	if subjectReg == -1 {
		if b.getRegisterKind(patternReg).KindType != ir.Kind_Bool {
			return 0, shared.ErrMatchGuardNotBool
		}
		return patternReg, nil
	}

	if !ir.IsSameKind(b.getRegisterKind(subjectReg), b.getRegisterKind(patternReg)) {
		return 0, shared.ErrMatchPatternKind
	}

	condReg := b.declareRegister(ir.MakeValueBool(false))
	b.addInstruction(ir.MakeInstructionEqual(condReg, subjectReg, patternReg))
	return condReg, nil
}

func (c *Compiler) compileMatchTypeCondition(b *blockBuilder, arm MatchArm, subjectReg int) (int, error) {
	armKind, err := resolveType(*arm.Type)
	if err != nil {
		return 0, err
	}

	subjectKind := b.getRegisterKind(subjectReg)
	if isUnionMember(subjectKind, armKind) {
		witnessReg := b.declareRegister(ir.Value{Kind: armKind})
		condReg := b.declareRegister(ir.MakeValueBool(false))
		b.addInstruction(ir.MakeInstructionUnionIs(condReg, subjectReg, witnessReg))
		return condReg, nil
	}

	if !ir.IsSameKind(subjectKind, armKind) {
		return 0, fmt.Errorf("%w: %s", shared.ErrMatchPatternKind, arm.Type)
	}

	return b.declareRegister(ir.MakeValueBool(true)), nil
}

func (c *Compiler) compileMatchArmBody(b *blockBuilder, arm MatchArm, subjectReg int) (int, error) {
	if arm.Type == nil {
		return c.compileExpr(b, arm.Body)
	}

	armKind, err := resolveType(*arm.Type)
	if err != nil {
		return 0, err
	}

	bindingReg := subjectReg
	if isUnionMember(b.getRegisterKind(subjectReg), armKind) {
		bindingReg = b.declareRegister(ir.Value{Kind: armKind})
		b.addInstruction(ir.MakeInstructionUnionGet(subjectReg, bindingReg))
	}

	b.pushScope()
	b.declareBinding(arm.Binding, bindingReg)
	bodyReg, err := c.compileExpr(b, arm.Body)
	b.popScope()
	return bodyReg, err
}

func isMatchExhaustive(match Match, subjectKind ir.KindInfo) bool {
	hasTrue := false
	hasFalse := false
	var coveredKinds []ir.KindInfo
	for _, arm := range match.Arms {
		if arm.Default {
			return true
		}

		if match.Subject == nil {
			continue
		}

		if arm.Type != nil {
			armKind, _ := resolveType(*arm.Type)
			if !isUnionMember(subjectKind, armKind) {
				return true
			}
			coveredKinds = append(coveredKinds, armKind)
			continue
		}

		switch arm.Pattern.(type) {
		case BoolLiteralTrue:
			hasTrue = true
		case BoolLiteralFalse:
			hasFalse = true
		}
	}

	return (hasTrue && hasFalse) || coversAllMembers(subjectKind, coveredKinds)
}

func coversAllMembers(unionKind ir.KindInfo, kinds []ir.KindInfo) bool {
	if unionKind.KindType != ir.Kind_Union {
		return false
	}

	for _, member := range unionKind.Params {
		if !slices.ContainsFunc(kinds, func(kind ir.KindInfo) bool {
			return ir.IsSameKind(kind, member)
		}) {
			return false
		}
	}

	return true
}

func (c *Compiler) compileEachList(b *blockBuilder, each EachList) (int, error) {
	listReg, err := c.compileExpr(b, each.List)
	if err != nil {
		return 0, err
	}

	listKind := b.getRegisterKind(listReg)
	if listKind.KindType != ir.Kind_List {
		return 0, shared.ErrEachNotList
	}

	counterReg := b.declareRegister(ir.MakeValueNumber(0))
	zeroReg := b.declareRegister(ir.MakeValueNumber(0))
	oneReg := b.declareRegister(ir.MakeValueNumber(1))
	lengthReg := b.declareRegister(ir.MakeValueNumber(0))
	conditionReg := b.declareRegister(ir.MakeValueBool(false))
	indexReg := b.declareRegister(ir.MakeValueNumber(0))
	valueReg := b.declareRegister(ir.Value{Kind: listKind.Params[0]})
	loopLabel := b.newLabel()
	bodyLabel := b.newLabel()
	endLabel := b.newLabel()

	b.addInstruction(ir.MakeInstructionCopy(counterReg, zeroReg))
	b.addInstruction(ir.MakeInstructionLineLabel(loopLabel))
	b.addInstruction(ir.MakeInstructionListLen(listReg, lengthReg))
	b.addInstruction(ir.MakeInstructionLessThan(conditionReg, counterReg, lengthReg))
	b.addInstruction(ir.MakeInstructionJumpIf(conditionReg, bodyLabel, endLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(bodyLabel))
	b.addInstruction(ir.MakeInstructionCopy(indexReg, counterReg))
	b.addInstruction(ir.MakeInstructionListGet(listReg, valueReg, counterReg))

	b.pushScope()
	b.declareBinding(each.Index, indexReg)
	b.declareBinding(each.Value, valueReg)
	bodyReg, err := c.compileExprs(b, each.Body)
	b.popScope()
	if err != nil {
		return 0, err
	}

	b.addInstruction(ir.MakeInstructionAdd(counterReg, counterReg, oneReg))
	b.addInstruction(ir.MakeInstructionJump(loopLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	return bodyReg, nil
}

func (c *Compiler) compileEachRange(b *blockBuilder, each EachRange) (int, error) {
	fromReg, err := c.compileExpr(b, each.From)
	if err != nil {
		return 0, err
	}

	toReg, err := c.compileExpr(b, each.To)
	if err != nil {
		return 0, err
	}

	if b.getRegisterKind(fromReg).KindType != ir.Kind_Number || b.getRegisterKind(toReg).KindType != ir.Kind_Number {
		return 0, shared.ErrEachRangeNotNumber
	}

	counterReg := b.declareRegister(ir.MakeValueNumber(0))
	oneReg := b.declareRegister(ir.MakeValueNumber(1))
	conditionReg := b.declareRegister(ir.MakeValueBool(false))
	valueReg := b.declareRegister(ir.MakeValueNumber(0))
	loopLabel := b.newLabel()
	bodyLabel := b.newLabel()
	endLabel := b.newLabel()

	b.addInstruction(ir.MakeInstructionCopy(counterReg, fromReg))
	b.addInstruction(ir.MakeInstructionLineLabel(loopLabel))
	b.addInstruction(ir.MakeInstructionLessThanEqual(conditionReg, counterReg, toReg))
	b.addInstruction(ir.MakeInstructionJumpIf(conditionReg, bodyLabel, endLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(bodyLabel))
	b.addInstruction(ir.MakeInstructionCopy(valueReg, counterReg))

	b.pushScope()
	b.declareBinding(each.Value, valueReg)
	bodyReg, err := c.compileExprs(b, each.Body)
	b.popScope()
	if err != nil {
		return 0, err
	}

	b.addInstruction(ir.MakeInstructionAdd(counterReg, counterReg, oneReg))
	b.addInstruction(ir.MakeInstructionJump(loopLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	return bodyReg, nil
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
