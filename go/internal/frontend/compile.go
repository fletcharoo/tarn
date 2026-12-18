package frontend

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

type Compiler struct {
	program      ir.Program
	nextErrorID  int
	externErrors map[string]shared.ExternError
	modules      map[string]*moduleInfo
	moduleOrder  []*moduleInfo
	imports      map[string]*moduleInfo
	// currentModule is the path of the module whose code is being compiled,
	// "" for the entry file.
	currentModule string
	checking      int
}

type moduleInfo struct {
	variables map[string]variableInfo
	types     map[string]typeInfo
	public    map[string]bool
}

func Compile(input BlockEval, externErrors map[string]shared.ExternError) (ir.Program, error) {
	if slices.ContainsFunc(input.Expressions, isUseModule) {
		return ir.Program{}, shared.ErrUseEmbedded
	}

	return CompileProgram(LoadedProgram{Entry: File{Body: input}}, externErrors)
}

func CompileProgram(loaded LoadedProgram, externErrors map[string]shared.ExternError) (ir.Program, error) {
	c := &Compiler{externErrors: externErrors, modules: map[string]*moduleInfo{}}
	c.program.Blocks = append(c.program.Blocks, ir.BlockInfo{})
	b := &blockBuilder{compiler: c}
	for _, module := range loaded.Modules {
		if err := c.compileModule(b, module); err != nil {
			return ir.Program{}, err
		}
	}

	b.scopes, b.typeScopes, b.hoistedRecords = nil, nil, nil
	b.pushScope()
	c.currentModule = ""
	result, err := c.compileFile(b, loaded.Entry, nil)
	if err != nil {
		return ir.Program{}, err
	}

	if err := b.checkScopeRoutines(); err != nil {
		return ir.Program{}, fileEndError(loaded.Entry, err)
	}

	if isLinearKind(b.block.Declarations[result].Kind) {
		return ir.Program{}, fileEndError(loaded.Entry, shared.ErrRoutineNotWaited)
	}

	b.block.ResultKind = b.block.Declarations[result].Kind
	b.addInstruction(ir.MakeInstructionExit(result))
	c.program.Blocks[0] = b.block
	return c.program, nil
}

func isUseModule(expr Expr) bool {
	_, ok := expr.(UseModule)
	return ok
}

func (c *Compiler) compileModule(b *blockBuilder, module File) error {
	info := &moduleInfo{public: map[string]bool{}}
	c.currentModule = module.Path
	b.scopes, b.typeScopes, b.hoistedRecords = nil, nil, nil
	b.pushScope()
	if _, err := c.compileFile(b, module, info); err != nil {
		return err
	}

	if err := b.checkScopeRoutines(); err != nil {
		return fileEndError(module, err)
	}

	info.variables, info.types = b.scopes[0], b.typeScopes[0]
	c.modules[module.Path] = info
	c.moduleOrder = append(c.moduleOrder, info)
	return nil
}

func (c *Compiler) compileFile(b *blockBuilder, file File, module *moduleInfo) (int, error) {
	c.imports = map[string]*moduleInfo{}
	statements := file.Body.Expressions
	for len(statements) > 0 {
		use, ok := statements[0].(UseModule)
		if !ok {
			break
		}

		if err := c.declareImport(b, use, file.Imports[use.Label]); err != nil {
			return 0, fileError(file, err)
		}
		statements = statements[1:]
	}

	if module == nil {
		result, err := c.compileExprs(b, statements)
		return result, fileError(file, err)
	}

	if err := b.hoistTypeKinds(statements); err != nil {
		return 0, fileError(file, err)
	}

	for _, statement := range statements {
		if err := c.compileModuleStatement(b, statement, module); err != nil {
			return 0, fileError(file, err)
		}
	}

	return 0, nil
}

func fileError(file File, err error) error {
	return shared.LocateError(err, file.Path)
}

func fileEndError(file File, err error) error {
	lastStatement := file.Body.Expressions[len(file.Body.Expressions)-1]
	return fileError(file, shared.AtPosition(err, lastStatement.SourcePosition()))
}

func (c *Compiler) declareImport(b *blockBuilder, use UseModule, modulePath string) (err error) {
	defer func() { err = shared.AtPosition(err, use.Position) }()

	if isBuiltinName(use.Label) {
		return fmt.Errorf("%w: %s", shared.ErrBuiltinReserved, use.Label)
	}

	_, isVariable := b.lookupVariable(use.Label)
	_, isType := b.lookupType(use.Label)
	_, isImport := c.imports[use.Label]
	if isVariable || isType || isImport {
		return fmt.Errorf("%w: %s", shared.ErrLabelAlreadyDeclared, use.Label)
	}

	module, ok := c.modules[modulePath]
	if !ok {
		return fmt.Errorf("%w: %s", shared.ErrModuleNotFound, use.Path)
	}

	c.imports[use.Label] = module
	return nil
}

func (c *Compiler) compileModuleStatement(b *blockBuilder, statement Expr, module *moduleInfo) (err error) {
	defer func() { err = shared.AtPosition(err, statement.SourcePosition()) }()

	switch s := statement.(type) {
	case VariableAssign:
		if _, ok := b.lookupVariable(s.Label); ok {
			return fmt.Errorf("%w: %s", shared.ErrLabelAlreadyDeclared, s.Label)
		}

		module.public[s.Label] = s.Public
		s.Public = false
		_, err := c.compileExpr(b, s)
		return err
	case RecordDefinition:
		module.public[s.Label] = s.Public
		_, err := c.defineRecord(b, s)
		return err
	case EnumDefinition:
		module.public[s.Label] = s.Public
		s.Public = false
		_, err := c.compileExpr(b, s)
		return err
	case MethodDefinition:
		_, err := c.compileMethodDefinition(b, s, true)
		return err
	case DestructureAssign:
		for _, target := range s.Targets {
			if target.Field != nil {
				continue
			}
			if _, ok := b.lookupVariable(target.Label); ok {
				return fmt.Errorf("%w: %s", shared.ErrLabelAlreadyDeclared, target.Label)
			}
		}

		_, err := c.compileExpr(b, s)
		return err
	case UseModule:
		_, err := c.compileExpr(b, s)
		return err
	}

	return fmt.Errorf("%w: %T", shared.ErrModuleBodyNotDeclaration, statement)
}

func ResolveType(t TypeAnnotation) (ir.KindInfo, error) {
	b := &blockBuilder{}
	b.pushScope()
	return b.resolveType(t)
}

type typeInfo struct {
	kind            ir.KindInfo
	defaultRegister int
	methods         map[string]methodInfo
}

type methodInfo struct {
	kind      ir.KindInfo
	register  int
	declaring *blockBuilder
	public    bool
	generic   *genericFunction
}

type blockBuilder struct {
	compiler         *Compiler
	block            ir.BlockInfo
	parent           *blockBuilder
	scopes           []map[string]variableInfo
	typeScopes       []map[string]typeInfo
	hoistedRecords   []map[string]ir.KindInfo
	labels           int
	never            map[int]bool
	loopEndLabels    []int
	loopRoutines     []routineLoop
	liveRoutines     map[int]bool
	inFlightRoutines map[int]bool
	dead             int
	deadBody         int // loop bodies that never run: no scope-end routine debt or exit result, uses still checked
	typeVars         map[string]ir.KindInfo
	origin           *blockBuilder
}

func isTypeVar(name string) bool {
	return strings.HasPrefix(name, "*")
}

func makeKindTypeVar(name string) ir.KindInfo {
	return ir.KindInfo{KindType: ir.Kind_Undefined, KindName: name}
}

func isKindTypeVar(kind ir.KindInfo) bool {
	return kind.KindType == ir.Kind_Undefined && isTypeVar(kind.KindName)
}

func (b *blockBuilder) lookupTypeVar(name string) (ir.KindInfo, bool) {
	for builder := b; builder != nil; builder = builder.parent {
		if kind, ok := builder.typeVars[name]; ok {
			return kind, true
		}
	}
	return ir.KindInfo{}, false
}

func (b *blockBuilder) newLabel() int {
	b.labels++
	return b.labels - 1
}

func (b *blockBuilder) pushScope() {
	b.scopes = append(b.scopes, map[string]variableInfo{})
	b.typeScopes = append(b.typeScopes, map[string]typeInfo{})
	b.hoistedRecords = append(b.hoistedRecords, map[string]ir.KindInfo{})
}

func (b *blockBuilder) popScope() {
	b.scopes = b.scopes[:len(b.scopes)-1]
	b.typeScopes = b.typeScopes[:len(b.typeScopes)-1]
	b.hoistedRecords = b.hoistedRecords[:len(b.hoistedRecords)-1]
}

func (b *blockBuilder) lookupTypeInfo(label string) (typeInfo, bool) {
	for i := len(b.typeScopes) - 1; i >= 0; i-- {
		if info, ok := b.typeScopes[i][label]; ok {
			return info, true
		}
	}

	if b.parent == nil {
		return typeInfo{}, false
	}
	return b.parent.lookupTypeInfo(label)
}

func (b *blockBuilder) lookupType(label string) (ir.KindInfo, bool) {
	info, ok := b.lookupTypeInfo(label)
	return info.kind, ok
}

func (b *blockBuilder) recordTypeInfo(kind ir.KindInfo) (typeInfo, bool) {
	if kind.KindType != ir.Kind_Record {
		return typeInfo{}, false
	}

	if info, ok := b.lookupTypeInfo(kind.KindName); ok && ir.IsSameKind(info.kind, kind) {
		return info, true
	}

	if kind.Module != "" {
		if compiler := b.root().compiler; compiler != nil {
			if module, ok := compiler.modules[kind.Module]; ok {
				if info, ok := module.types[kind.KindName]; ok && ir.IsSameKind(info.kind, kind) {
					return info, true
				}
			}
		}
	}

	return typeInfo{}, false
}

func (b *blockBuilder) lookupMethod(receiverKind ir.KindInfo, name string) (methodInfo, error) {
	if receiverKind.KindType != ir.Kind_Record {
		return methodInfo{}, shared.ErrNotRecord
	}

	info, ok := b.recordTypeInfo(receiverKind)
	if !ok {
		return methodInfo{}, fmt.Errorf("%w: %s", shared.ErrRecordNoMethod, name)
	}

	method, ok := info.methods[name]
	if !ok {
		return methodInfo{}, fmt.Errorf("%w: %s", shared.ErrRecordNoMethod, name)
	}
	if !method.public && receiverKind.Module != b.currentModule() {
		return methodInfo{}, fmt.Errorf("%w: %s", shared.ErrMethodNotPublic, name)
	}

	return method, nil
}

func (b *blockBuilder) readMethodFunction(method methodInfo) int {
	depth := 0
	for builder := b; builder != nil && builder != method.declaring && builder.origin != method.declaring; builder = builder.parent {
		depth++
	}

	if depth == 0 {
		return method.register
	}

	localReg := b.declareRegister(ir.Value{Kind: method.kind})
	b.addInstruction(ir.MakeInstructionOuterGet(localReg, depth, method.register))
	return localReg
}

func (b *blockBuilder) lookupRecordDefault(kind ir.KindInfo) (int, bool) {
	if kind.KindType != ir.Kind_Record {
		return 0, false
	}

	for depth, builder := 0, b; builder != nil; depth, builder = depth+1, builder.parent {
		for i := len(builder.typeScopes) - 1; i >= 0; i-- {
			if info, ok := builder.typeScopes[i][kind.KindName]; ok && ir.IsSameKind(info.kind, kind) {
				return b.readVariable(variableInfo{register: info.defaultRegister, depth: depth}), true
			}
		}
	}

	compiler := b.root().compiler
	if compiler == nil {
		return 0, false
	}

	for _, module := range compiler.moduleOrder {
		if info, ok := module.types[kind.KindName]; ok && ir.IsSameKind(info.kind, kind) {
			return b.readVariable(variableInfo{register: info.defaultRegister, depth: b.rootDepth()}), true
		}
	}
	return 0, false
}

func (b *blockBuilder) root() *blockBuilder {
	root := b
	for root.parent != nil {
		root = root.parent
	}
	return root
}

func (b *blockBuilder) rootDepth() int {
	depth := 0
	for builder := b; builder.parent != nil; builder = builder.parent {
		depth++
	}
	return depth
}

func (b *blockBuilder) currentModule() string {
	compiler := b.root().compiler
	if compiler == nil {
		return ""
	}

	return compiler.currentModule
}

// makeRecordKind makes the kind of a record declared by the current module.
func (b *blockBuilder) makeRecordKind(label string, fields []ir.KindInfo) ir.KindInfo {
	kind := ir.MakeKindRecord(label, fields)
	kind.Module = b.currentModule()
	return kind
}

func (b *blockBuilder) importedModule(label string) (*moduleInfo, bool) {
	compiler := b.root().compiler
	if compiler == nil {
		return nil, false
	}

	module, ok := compiler.imports[label]
	return module, ok
}

func (b *blockBuilder) readModuleMember(module *moduleInfo, name string) (int, error) {
	v, ok := module.variables[name]
	if !ok {
		return 0, fmt.Errorf("%w: %s", shared.ErrModuleMemberNotFound, name)
	}

	if !module.public[name] {
		return 0, fmt.Errorf("%w: %s", shared.ErrModuleMemberNotPublic, name)
	}

	if v.generic != nil {
		return 0, fmt.Errorf("%w: %s", shared.ErrGenericFunctionValue, name)
	}

	if isLinearKind(b.root().getRegisterKind(v.register)) {
		return 0, fmt.Errorf("%w: %s", shared.ErrRoutineOperation, name)
	}

	v.depth = b.rootDepth()
	return b.readVariable(v), nil
}

func (b *blockBuilder) resolveModuleType(t TypeAnnotation) (ir.KindInfo, error) {
	module, ok := b.importedModule(t.Module)
	if !ok {
		return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnknownType, t)
	}

	info, ok := module.types[t.Name]
	if !ok {
		return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnknownType, t)
	}

	if !module.public[t.Name] {
		return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrModuleMemberNotPublic, t)
	}

	if len(t.Params) != 0 {
		return ir.KindInfo{}, fmt.Errorf("%w: %s takes no type parameters", shared.ErrInvalidTypeParams, t)
	}

	return info.kind, nil
}

func (b *blockBuilder) declareType(label string, info typeInfo) {
	b.typeScopes[len(b.typeScopes)-1][label] = info
}

func (b *blockBuilder) lookupVariable(label string) (variableInfo, bool) {
	for i := len(b.scopes) - 1; i >= 0; i-- {
		if v, ok := b.scopes[i][label]; ok {
			return v, true
		}
	}

	if b.parent == nil {
		return variableInfo{}, false
	}

	v, ok := b.parent.lookupVariable(label)
	v.depth++
	return v, ok
}

func (b *blockBuilder) ancestor(depth int) *blockBuilder {
	ancestor := b
	for range depth {
		ancestor = ancestor.parent
	}
	return ancestor
}

func (b *blockBuilder) variableKind(v variableInfo) ir.KindInfo {
	return b.ancestor(v.depth).getRegisterKind(v.register)
}

func (b *blockBuilder) readVariable(v variableInfo) int {
	if v.depth == 0 {
		return v.register
	}

	localReg := b.declareRegister(ir.Value{Kind: b.variableKind(v)})
	b.addInstruction(ir.MakeInstructionOuterGet(localReg, v.depth, v.register))
	return localReg
}

func (b *blockBuilder) writeVariable(v variableInfo, valueReg int) {
	if v.depth == 0 {
		b.addInstruction(ir.MakeInstructionCopy(v.register, valueReg))
		return
	}

	b.addInstruction(ir.MakeInstructionOuterSet(v.depth, v.register, valueReg))
}

func (b *blockBuilder) declareVariable(label string, v variableInfo) error {
	if isBuiltinName(label) {
		return fmt.Errorf("%w: %s", shared.ErrBuiltinReserved, label)
	}

	if _, ok := b.importedModule(label); ok {
		return fmt.Errorf("%w: %s", shared.ErrLabelAlreadyDeclared, label)
	}

	if _, ok := b.lookupType(label); ok {
		return fmt.Errorf("%w: %s", shared.ErrLabelAlreadyDeclared, label)
	}

	b.scopes[len(b.scopes)-1][label] = v
	return nil
}

func (b *blockBuilder) declareBinding(label string, register int) error {
	if label == "_" {
		return nil
	}

	return b.declareVariable(label, variableInfo{register: register})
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

func (b *blockBuilder) isNever(regNum int) bool {
	return b.never[regNum]
}

func (b *blockBuilder) markNever(regNum int) {
	if b.never == nil {
		b.never = map[int]bool{}
	}
	b.never[regNum] = true
}

func (b *blockBuilder) declareNever(kind ir.KindInfo) int {
	regNum := b.declareRegister(ir.Value{Kind: kind})
	b.markNever(regNum)
	return regNum
}

func (b *blockBuilder) convertToKind(kind ir.KindInfo, valueReg int) (int, error) {
	valueKind := b.getRegisterKind(valueReg)
	if ir.IsSameKind(kind, valueKind) {
		return valueReg, nil
	}

	if b.isNever(valueReg) {
		return b.declareNever(kind), nil
	}

	if isUnionSubset(kind, valueKind) {
		widenedReg := b.widenUnion(kind, valueReg)
		b.transferInFlight([]int{valueReg}, widenedReg)
		return widenedReg, nil
	}

	if !isUnionMember(kind, valueKind) {
		if kind.KindType == ir.Kind_Record && valueKind.KindType == ir.Kind_Record {
			return 0, fmt.Errorf("%w: expected %s, got %s", shared.ErrTypeMismatch, kindTypeName(kind), kindTypeName(valueKind))
		}
		return 0, shared.ErrTypeMismatch
	}

	unionReg := b.declareRegister(ir.Value{Kind: kind})
	b.addInstruction(ir.MakeInstructionUnionSet(unionReg, valueReg))
	b.transferInFlight([]int{valueReg}, unionReg)
	return unionReg, nil
}

func containsTypeVarKind(kind ir.KindInfo) bool {
	return kindContains(kind, isKindTypeVar, make(map[*ir.KindInfo]bool))
}

func kindContains(kind ir.KindInfo, matches func(ir.KindInfo) bool, checked map[*ir.KindInfo]bool) bool {
	if matches(kind) {
		return true
	}

	if kind.KindType == ir.Kind_Record && len(kind.Params) != 0 {
		if checked[&kind.Params[0]] {
			return false
		}
		checked[&kind.Params[0]] = true
	}

	return slices.ContainsFunc(kind.Params, func(param ir.KindInfo) bool {
		return kindContains(param, matches, checked)
	})
}

func isUnionSubset(unionKind, kind ir.KindInfo) bool {
	if unionKind.KindType != ir.Kind_Union || kind.KindType != ir.Kind_Union {
		return false
	}

	return !slices.ContainsFunc(kind.Params, func(member ir.KindInfo) bool {
		return !isUnionMember(unionKind, member)
	})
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
	depth    int
	generic  *genericFunction
}

// compileDeadExpr compiles an expression that can never be reached. Names and types
// are still checked, but the expression imposes no routine or exit obligations.
func (c *Compiler) compileDeadExpr(b *blockBuilder, expr Expr) (int, error) {
	b.dead++
	defer func() { b.dead-- }()
	return c.compileExpr(b, expr)
}

func (c *Compiler) compileDeadExprFor(b *blockBuilder, expr Expr, kind ir.KindInfo) (int, error) {
	b.dead++
	defer func() { b.dead-- }()
	return c.compileExprFor(b, expr, kind)
}

func (c *Compiler) compileDeadValueAs(b *blockBuilder, expr Expr, kind ir.KindInfo) (int, error) {
	b.dead++
	defer func() { b.dead-- }()
	return c.compileValueAs(b, expr, kind)
}

func (c *Compiler) compileExprs(b *blockBuilder, exprs []Expr) (int, error) {
	return c.compileExprsAs(b, exprs, ir.KindInfo{})
}

// compileExprsAs compiles a block whose final expression must produce kind, so a literal
// or call at the end can be built for the type its context expects.
func (c *Compiler) compileExprsAs(b *blockBuilder, exprs []Expr, kind ir.KindInfo) (int, error) {
	if len(exprs) == 0 {
		return 0, shared.ErrEmptyBlock
	}

	if err := b.hoistTypeKinds(exprs); err != nil {
		return 0, err
	}

	result := 0
	unreachable := false
	for i, e := range exprs {
		last := i == len(exprs)-1 && kind.KindType != ir.Kind_Undefined
		var reg int
		var err error
		switch {
		case unreachable && last:
			reg, err = c.compileDeadExprFor(b, e, kind)
		case unreachable:
			reg, err = c.compileDeadExpr(b, e)
		case last:
			reg, err = c.compileExprFor(b, e, kind)
		default:
			reg, err = c.compileExpr(b, e)
		}
		if err != nil {
			return 0, err
		}

		if !unreachable {
			if i != len(exprs)-1 && !isTypeDefinition(e) && !b.isNever(reg) && isLinearKind(b.getRegisterKind(reg)) {
				return 0, shared.ErrRoutineNotWaited
			}

			if b.isNever(reg) {
				unreachable = true
			}
		}

		result = reg
	}

	if isTypeDefinition(exprs[len(exprs)-1]) {
		return 0, shared.ErrBlockEndsWithType
	}

	if unreachable && !b.isNever(result) {
		result = b.declareNever(b.getRegisterKind(result))
	}

	return result, nil
}

func (c *Compiler) compileExpr(b *blockBuilder, expr Expr) (register int, err error) {
	defer func() { err = shared.AtPosition(err, expr.SourcePosition()) }()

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
		if err == nil {
			err = b.checkScopeRoutines()
		}
		b.popScope()
		return regNum, err
	case Operation:
		return c.compileOperation(b, e)
	case Not:
		return c.compileNot(b, e)
	case VariableReturn:
		if slices.Contains(builtinFunctionNames, e.Label) {
			return 0, fmt.Errorf("%w: %s", shared.ErrBuiltinNotValue, e.Label)
		}

		if e.Label == "none" {
			return b.declareRegister(ir.MakeValueNone()), nil
		}

		if e.Label == "errInvalidNumber" {
			return c.compileErrorNew(b, shared.InvalidNumberErrorMessage, shared.InvalidNumberErrorID), nil
		}

		varInfo, ok := b.lookupVariable(e.Label)
		if _, isModule := b.importedModule(e.Label); !ok && isModule {
			return 0, fmt.Errorf("%w: %s", shared.ErrModuleNotValue, e.Label)
		}
		if !ok {
			return 0, fmt.Errorf("%w: %s", shared.ErrVariableNotDefined, e.Label)
		}
		if varInfo.generic != nil {
			return 0, fmt.Errorf("%w: %s", shared.ErrGenericFunctionValue, e.Label)
		}
		if isLinearKind(b.variableKind(varInfo)) {
			if err := b.moveRoutine(e.Label, varInfo); err != nil {
				return 0, err
			}
			reg := b.readVariable(varInfo)
			if varInfo.mutable && varInfo.depth == 0 && b.dead == 0 {
				// A mutable variable can be reassigned while this value is still in flight, so the
				// move takes a fresh register: each ownership snapshot stays its own register.
				moved := b.declareRegister(ir.Value{Kind: b.getRegisterKind(reg)})
				b.addInstruction(ir.MakeInstructionCopy(moved, reg))
				reg = moved
			}
			b.markInFlight(reg)
			return reg, nil
		}
		return b.readVariable(varInfo), nil
	case VariableAssign:
		if e.Public {
			return 0, fmt.Errorf("%w: %s", shared.ErrPublicNotModuleTopLevel, e.Label)
		}

		if e.Value == nil {
			return c.compileDeclaration(b, e)
		}

		switch e.Value.(type) {
		case BlockDefer, ExternFunction:
			return c.compileFunctionAssign(b, e)
		}

		varInfo, ok := b.lookupVariable(e.Label)

		if !ok {
			kind, converted, err := c.compileNewVariableValue(b, e)
			if err != nil {
				return 0, err
			}

			register := b.declareRegister(ir.Value{Kind: kind})
			if err := b.declareVariable(e.Label, variableInfo{
				register: register,
				mutable:  e.Mutable,
			}); err != nil {
				return 0, err
			}
			b.addInstruction(ir.MakeInstructionCopy(register, converted))
			if b.isNever(converted) {
				return b.declareNever(kind), nil
			}
			if isLinearKind(kind) {
				b.consumeInFlight(converted)
				b.markRoutineLive(register)
				return b.declareRegister(ir.MakeValueNone()), nil
			}
			return register, nil
		}

		if !varInfo.mutable {
			return 0, fmt.Errorf("%w: %s", shared.ErrVariableNotMutable, e.Label)
		}

		if err := checkAnnotation(b, e, b.variableKind(varInfo)); err != nil {
			return 0, err
		}

		isLinear := isLinearKind(b.variableKind(varInfo))
		if isLinear && varInfo.depth != 0 {
			return 0, fmt.Errorf("%w: %s", shared.ErrRoutineCaptured, e.Label)
		}

		converted, err := c.compileValueAs(b, e.Value, b.variableKind(varInfo))
		if err != nil {
			return 0, fmt.Errorf("%w: %s", err, e.Label)
		}

		if b.isNever(converted) {
			return b.declareNever(b.variableKind(varInfo)), nil
		}

		if isLinear {
			if b.liveRoutines[varInfo.register] {
				return 0, fmt.Errorf("%w: %s", shared.ErrRoutineOverwritten, e.Label)
			}
			b.consumeInFlight(converted)
			b.writeVariable(varInfo, converted)
			b.markRoutineLive(varInfo.register)
			return b.declareRegister(ir.MakeValueNone()), nil
		}

		b.writeVariable(varInfo, converted)
		if varInfo.depth == 0 {
			return varInfo.register, nil
		}
		return converted, nil
	case ListLiteral:
		return c.compileListLiteral(b, e)
	case TupleLiteral:
		return c.compileTupleLiteral(b, e)
	case MapLiteral:
		return c.compileMapLiteral(b, e)
	case Index:
		return c.compileIndex(b, e)
	case Slice:
		return c.compileSlice(b, e)
	case IndexSet:
		return c.compileAssignSet(b, Index{Position: e.Position, Target: e.Target, Index: e.Index}, e.Value)
	case FieldSet:
		return c.compileAssignSet(b, FieldAccess{Position: e.Position, Target: e.Target, Field: e.Field}, e.Value)
	case Match:
		return c.compileMatch(b, e)
	case EachList:
		return c.compileEachList(b, e)
	case EachRange:
		return c.compileEachRange(b, e)
	case While:
		return c.compileWhile(b, e)
	case RecordDefinition:
		if e.Public {
			return 0, fmt.Errorf("%w: %s", shared.ErrPublicNotModuleTopLevel, e.Label)
		}
		for _, field := range e.Fields {
			if field.Public {
				err := fmt.Errorf("%w: %s.%s", shared.ErrPublicNotModuleTopLevel, e.Label, field.Name)
				return 0, shared.AtPosition(err, field.Position)
			}
		}
		return c.defineRecord(b, e)
	case EnumDefinition:
		if e.Public {
			return 0, fmt.Errorf("%w: %s", shared.ErrPublicNotModuleTopLevel, e.Label)
		}
		return 0, b.defineEnum(e)
	case MethodDefinition:
		if e.Public {
			return 0, fmt.Errorf("%w: %s", shared.ErrPublicNotModuleTopLevel, e.Label)
		}
		return c.compileMethodDefinition(b, e, false)
	case UseModule:
		return 0, fmt.Errorf("%w: %s", shared.ErrUseNotTopOfFile, e.Label)
	case RecordLiteral:
		return 0, shared.ErrRecordLiteralNoType
	case FieldAccess:
		return c.compileFieldAccess(b, e)
	case RecordWith:
		return c.compileRecordWith(b, e)
	case BlockDefer:
		return 0, shared.ErrFunctionLiteralNoType
	case Lambda:
		return c.compileLambda(b, e)
	case Call:
		return c.compileCall(b, e, ir.KindInfo{})
	case MethodCall:
		return c.compileMethodCall(b, e, ir.KindInfo{})
	case DestructureAssign:
		return c.compileDestructureAssign(b, e)
	case ErrorPropagate:
		return c.compileErrorPropagate(b, e)
	case When:
		return c.compileWhen(b, e)
	case Break:
		return b.compileBreak()
	case Spawn:
		return c.compileSpawn(b, e)
	default:
		return 0, fmt.Errorf("%w: %T", shared.ErrExprNotSupported, expr)
	}
}

func (c *Compiler) compileDestructureAssign(b *blockBuilder, destructure DestructureAssign) (int, error) {
	tupleReg, err := c.compileExpr(b, destructure.Value)
	if err != nil {
		return 0, err
	}

	if b.isNever(tupleReg) {
		tupleKind := b.getRegisterKind(tupleReg)
		for i, target := range destructure.Targets {
			if target.Label == "_" {
				continue
			}

			if target.Field != nil {
				if _, err := assignableKind(b, *target.Field); err != nil {
					return 0, err
				}
				continue
			}

			kind := ir.MakeKindNone()
			if tupleKind.KindType == ir.Kind_Tuple && len(tupleKind.Params) == len(destructure.Targets) {
				kind = tupleKind.Params[i]
			}
			if target.Annotation != nil {
				annotatedKind, err := b.resolveType(*target.Annotation)
				if err != nil {
					return 0, err
				}
				kind = annotatedKind
			}

			varInfo, ok := b.lookupVariable(target.Label)
			if ok {
				if !varInfo.mutable {
					return 0, fmt.Errorf("%w: %s", shared.ErrVariableNotMutable, target.Label)
				}
				if err := checkAnnotation(b, VariableAssign{Label: target.Label, Annotation: target.Annotation}, b.variableKind(varInfo)); err != nil {
					return 0, err
				}
				continue
			}

			register := b.declareNever(kind)
			if err := b.declareVariable(target.Label, variableInfo{
				register: register,
				mutable:  target.Mutable,
			}); err != nil {
				return 0, err
			}
		}

		return tupleReg, nil
	}

	tupleKind := b.getRegisterKind(tupleReg)
	if isLinearKind(tupleKind) {
		return 0, fmt.Errorf("%w: destructure", shared.ErrRoutineOperation)
	}

	if tupleKind.KindType != ir.Kind_Tuple {
		return 0, shared.ErrDestructureNotTuple
	}

	if len(tupleKind.Params) != len(destructure.Targets) {
		return 0, fmt.Errorf("%w: expected %d, got %d", shared.ErrDestructureCount, len(tupleKind.Params), len(destructure.Targets))
	}

	for i, target := range destructure.Targets {
		if target.Label == "_" {
			continue
		}

		indexReg := b.declareRegister(ir.MakeValueNumber(float64(i)))
		elementReg := b.declareRegister(ir.Value{Kind: tupleKind.Params[i]})
		b.addInstruction(ir.MakeInstructionTupleGet(tupleReg, elementReg, indexReg))
		if err := c.compileDestructureTarget(b, target, elementReg); err != nil {
			return 0, err
		}
	}

	return tupleReg, nil
}

func (c *Compiler) compileDestructureTarget(b *blockBuilder, target DestructureTarget, elementReg int) error {
	if target.Field != nil {
		return c.compileDestructureFieldTarget(b, *target.Field, elementReg)
	}

	varInfo, ok := b.lookupVariable(target.Label)
	if !ok {
		kind := b.getRegisterKind(elementReg)
		if target.Annotation != nil {
			annotatedKind, err := b.resolveType(*target.Annotation)
			if err != nil {
				return err
			}
			kind = annotatedKind
		}

		converted, err := b.convertToKind(kind, elementReg)
		if err != nil {
			return fmt.Errorf("%w: %s", err, target.Label)
		}

		register := b.declareRegister(ir.Value{Kind: kind})
		if err := b.declareVariable(target.Label, variableInfo{
			register: register,
			mutable:  target.Mutable,
		}); err != nil {
			return err
		}
		b.addInstruction(ir.MakeInstructionCopy(register, converted))
		return nil
	}

	if !varInfo.mutable {
		return fmt.Errorf("%w: %s", shared.ErrVariableNotMutable, target.Label)
	}

	variableKind := b.variableKind(varInfo)
	if err := checkAnnotation(b, VariableAssign{Label: target.Label, Annotation: target.Annotation}, variableKind); err != nil {
		return err
	}

	converted, err := b.convertToKind(variableKind, elementReg)
	if err != nil {
		return fmt.Errorf("%w: %s", err, target.Label)
	}

	b.writeVariable(varInfo, converted)
	return nil
}

func (c *Compiler) compileDestructureFieldTarget(b *blockBuilder, field FieldAccess, elementReg int) error {
	fieldKind, err := assignableKind(b, field)
	if err != nil {
		return err
	}

	if isLinearKind(fieldKind) {
		return fmt.Errorf("%w: element set", shared.ErrRoutineOperation)
	}

	converted, err := b.convertToKind(fieldKind, elementReg)
	if err != nil {
		return fmt.Errorf("%w: %s", err, field.Field)
	}

	_, err = c.compileSet(b, field, converted)
	return err
}

func (c *Compiler) compileDeclaration(b *blockBuilder, declaration VariableAssign) (int, error) {
	if _, ok := b.lookupVariable(declaration.Label); ok {
		return 0, fmt.Errorf("%w: %s is already declared", shared.ErrInvalidAssignment, declaration.Label)
	}

	kind, err := b.resolveType(*declaration.Annotation)
	if err != nil {
		return 0, err
	}

	if kind.KindType == ir.Kind_Function {
		return 0, fmt.Errorf("%w: %s", shared.ErrFunctionNoBody, declaration.Label)
	}

	if kind.KindType == ir.Kind_Error {
		return 0, fmt.Errorf("%w: %s", shared.ErrErrorNoMessage, declaration.Label)
	}

	isLinear := isLinearKind(kind)
	if isLinear && kind.KindType != ir.Kind_List && kind.KindType != ir.Kind_Map {
		return 0, fmt.Errorf("%w: declaration without a value %s", shared.ErrRoutineOperation, declaration.Label)
	}

	initialReg, ok := b.lookupRecordDefault(kind)
	if !ok {
		initialReg = b.declareRegister(ir.Value{Kind: kind, Value: ir.ZeroValue(kind)})
	}

	register := b.declareRegister(ir.Value{Kind: kind})
	if err := b.declareVariable(declaration.Label, variableInfo{
		register: register,
		mutable:  declaration.Mutable,
	}); err != nil {
		return 0, err
	}
	b.addInstruction(ir.MakeInstructionCopy(register, initialReg))
	if isLinear {
		b.markRoutineLive(register)
		return b.declareRegister(ir.MakeValueNone()), nil
	}
	return register, nil
}

func (c *Compiler) compileFunctionAssign(b *blockBuilder, assign VariableAssign) (int, error) {
	if assign.Annotation == nil || len(assign.Annotation.Outputs) == 0 {
		return 0, fmt.Errorf("%w: %s", shared.ErrFunctionLiteralNoType, assign.Label)
	}

	if typeVarNames := b.unboundTypeVars(*assign.Annotation, nil); len(typeVarNames) != 0 {
		return c.compileGenericFunctionAssign(b, assign, typeVarNames)
	}

	kind, err := b.resolveType(*assign.Annotation)
	if err != nil {
		return 0, err
	}

	varInfo, ok := b.lookupVariable(assign.Label)
	if ok {
		if !varInfo.mutable {
			return 0, fmt.Errorf("%w: %s", shared.ErrVariableNotMutable, assign.Label)
		}

		if err := checkAnnotation(b, assign, b.variableKind(varInfo)); err != nil {
			return 0, err
		}
	} else {
		varInfo = variableInfo{
			register: b.declareRegister(ir.Value{Kind: kind}),
			mutable:  assign.Mutable,
		}
		if err := b.declareVariable(assign.Label, varInfo); err != nil {
			return 0, err
		}
	}

	var blockID int
	switch value := assign.Value.(type) {
	case BlockDefer:
		blockID, err = c.compileFunctionBlock(b, *assign.Annotation, kind, value, nil)
		if err != nil {
			return 0, fmt.Errorf("%w: function %s", err, assign.Label)
		}
	case ExternFunction:
		if slices.ContainsFunc(kind.Params, isLinearKind) {
			return 0, fmt.Errorf("%w: %s", shared.ErrRoutineExtern, assign.Label)
		}
		blockID = c.compileExternBlock(*assign.Annotation, kind, value)
	}

	functionReg := b.declareRegister(ir.Value{Kind: kind})
	b.addInstruction(ir.MakeInstructionFunctionNew(functionReg, blockID))
	b.writeVariable(varInfo, functionReg)
	if varInfo.depth == 0 {
		return varInfo.register, nil
	}
	return functionReg, nil
}

func (c *Compiler) compileLambda(b *blockBuilder, lambda Lambda) (int, error) {
	if len(b.unboundTypeVars(lambda.Annotation, nil)) != 0 {
		return 0, shared.ErrGenericFunctionValue
	}

	kind, err := b.resolveType(lambda.Annotation)
	if err != nil {
		return 0, err
	}

	blockID, err := c.compileFunctionBlock(b, lambda.Annotation, kind, lambda.Body, nil)
	if err != nil {
		return 0, err
	}

	functionReg := b.declareRegister(ir.Value{Kind: kind})
	b.addInstruction(ir.MakeInstructionFunctionNew(functionReg, blockID))
	return functionReg, nil
}

func (c *Compiler) compileFunctionBlock(parent *blockBuilder, annotation TypeAnnotation, kind ir.KindInfo, body BlockDefer, typeVars map[string]ir.KindInfo) (int, error) {
	blockID := len(c.program.Blocks)
	c.program.Blocks = append(c.program.Blocks, ir.BlockInfo{})

	b := &blockBuilder{
		block: ir.BlockInfo{
			BlockID:   blockID,
			HasParent: true,
			ParentID:  parent.block.BlockID,
		},
		parent:   parent,
		typeVars: typeVars,
	}
	b.pushScope()

	if len(annotation.Inputs) != 0 {
		b.block.HasParam = true
		b.block.ParamKind = kind.Params[0]
		paramReg := b.declareRegister(ir.Value{Kind: b.block.ParamKind})
		if err := b.declareParams(annotation.Inputs, paramReg); err != nil {
			return 0, err
		}
	}

	b.block.ResultKind = kind.Params[len(kind.Params)-1]
	_, resultReg, err := c.compileTailExprs(b, body.Expressions)
	if err != nil {
		return 0, err
	}

	if err := b.checkScopeRoutines(); err != nil {
		return 0, err
	}

	if resultReg != -1 {
		if b.isNever(resultReg) {
			last := len(b.block.Instructions) - 1
			if last < 0 || b.block.Instructions[last].Type != ir.Opcode_Unreachable {
				b.addInstruction(ir.MakeInstructionUnreachable())
			}
		} else {
			b.addInstruction(ir.MakeInstructionExit(resultReg))
		}
	}

	c.program.Blocks[blockID] = b.block
	return blockID, nil
}

func (c *Compiler) compileExternBlock(annotation TypeAnnotation, kind ir.KindInfo, extern ExternFunction) int {
	block := ir.BlockInfo{
		BlockID:    len(c.program.Blocks),
		ResultKind: kind.Params[len(kind.Params)-1],
		IsExtern:   true,
		ExternName: extern.Name,
	}

	if len(annotation.Inputs) != 0 {
		block.HasParam = true
		block.ParamKind = kind.Params[0]
		block.Declarations = []ir.Value{{Kind: block.ParamKind}}
	}

	c.program.Blocks = append(c.program.Blocks, block)
	return block.BlockID
}

func (b *blockBuilder) declareParams(inputs []FunctionInput, paramReg int) error {
	if len(inputs) == 1 {
		if isLinearKind(b.getRegisterKind(paramReg)) {
			b.markRoutineLive(paramReg)
		}
		return b.declareVariable(inputs[0].Name, variableInfo{register: paramReg, mutable: inputs[0].Mutable})
	}

	paramKind := b.getRegisterKind(paramReg)
	for i, input := range inputs {
		indexReg := b.declareRegister(ir.MakeValueNumber(float64(i)))
		inputReg := b.declareRegister(ir.Value{Kind: paramKind.Params[i]})
		b.addInstruction(ir.MakeInstructionTupleGet(paramReg, inputReg, indexReg))
		if isLinearKind(paramKind.Params[i]) {
			b.markRoutineLive(inputReg)
		}
		if err := b.declareVariable(input.Name, variableInfo{register: inputReg, mutable: input.Mutable}); err != nil {
			return err
		}
	}

	return nil
}

func isTypeDefinition(expr Expr) bool {
	switch expr.(type) {
	case RecordDefinition, EnumDefinition, MethodDefinition:
		return true
	}
	return false
}

func (c *Compiler) compileTailExprs(b *blockBuilder, exprs []Expr) (ir.KindInfo, int, error) {
	if len(exprs) == 0 {
		return ir.KindInfo{}, 0, shared.ErrEmptyBlock
	}

	last := exprs[len(exprs)-1]
	if isTypeDefinition(last) {
		return ir.KindInfo{}, 0, shared.ErrBlockEndsWithType
	}

	if err := b.hoistTypeKinds(exprs); err != nil {
		return ir.KindInfo{}, 0, err
	}

	unreachable := false
	for _, e := range exprs[:len(exprs)-1] {
		var reg int
		var err error
		if unreachable {
			reg, err = c.compileDeadExpr(b, e)
		} else {
			reg, err = c.compileExpr(b, e)
		}
		if err != nil {
			return ir.KindInfo{}, 0, err
		}

		if !unreachable {
			if !isTypeDefinition(e) && !b.isNever(reg) && isLinearKind(b.getRegisterKind(reg)) {
				return ir.KindInfo{}, 0, shared.ErrRoutineNotWaited
			}

			if b.isNever(reg) {
				unreachable = true
			}
		}
	}

	if unreachable {
		contextKind := b.block.ResultKind
		if expected, ok := successContextKind(contextKind); ok {
			contextKind = expected
		}
		valueReg, err := c.compileDeadExprFor(b, last, contextKind)
		if err != nil {
			return ir.KindInfo{}, 0, err
		}

		valueKind := b.getRegisterKind(valueReg)
		return valueKind, b.declareNever(valueKind), nil
	}

	return c.compileTailExpr(b, last)
}

func (c *Compiler) compileTailExpr(b *blockBuilder, expr Expr) (kind ir.KindInfo, register int, err error) {
	defer func() { err = shared.AtPosition(err, expr.SourcePosition()) }()

	switch e := expr.(type) {
	case Call:
		if !isBuiltinCall(e) {
			return c.compileTailCall(b, e)
		}
	case BlockEval:
		b.pushScope()
		kind, resultReg, err := c.compileTailExprs(b, e.Expressions)
		if err == nil {
			err = b.checkScopeRoutines()
		}
		b.popScope()
		return kind, resultReg, err
	case Match:
		return c.compileTailMatch(b, e)
	}

	valueReg, err := c.compileExprFor(b, expr, b.block.ResultKind)
	if err != nil {
		return ir.KindInfo{}, 0, err
	}

	valueKind := b.getRegisterKind(valueReg)
	resultReg, err := b.convertToKind(b.block.ResultKind, valueReg)
	if err != nil {
		return ir.KindInfo{}, 0, err
	}

	return valueKind, resultReg, nil
}

func (c *Compiler) compileTailCall(b *blockBuilder, call Call) (ir.KindInfo, int, error) {
	functionReg, argReg, functionKind, err := c.compileCallParts(b, call, b.block.ResultKind)
	if err != nil {
		return ir.KindInfo{}, 0, err
	}

	calleeResultKind := functionKind.Params[len(functionKind.Params)-1]
	if b.isNever(functionReg) || (argReg != -1 && b.isNever(argReg)) {
		b.consumeInFlight(argReg)
		return calleeResultKind, b.declareNever(calleeResultKind), nil
	}

	b.consumeInFlight(argReg)
	if ir.IsSameKind(calleeResultKind, b.block.ResultKind) {
		b.addInstruction(ir.MakeInstructionTailCall(functionReg, argReg))
		return calleeResultKind, -1, nil
	}

	callResultReg := b.declareRegister(ir.Value{Kind: calleeResultKind})
	b.addInstruction(ir.MakeInstructionCall(callResultReg, functionReg, argReg))
	resultReg, err := b.convertToKind(b.block.ResultKind, callResultReg)
	if err != nil {
		return ir.KindInfo{}, 0, err
	}

	return calleeResultKind, resultReg, nil
}

func (c *Compiler) compileCallParts(b *blockBuilder, call Call, expectedKind ir.KindInfo) (int, int, ir.KindInfo, error) {
	if generic, ok := b.lookupGeneric(call.Target); ok {
		return c.compileGenericCallParts(b, generic, call.Args, expectedKind)
	}

	functionReg, err := c.compileExpr(b, call.Target)
	if err != nil {
		return 0, 0, ir.KindInfo{}, err
	}

	if b.isNever(functionReg) {
		if err := c.compileDeadCallArgs(b, call.Args); err != nil {
			return 0, 0, ir.KindInfo{}, err
		}
		return functionReg, -1, ir.MakeKindFunction([]ir.KindInfo{ir.MakeKindNone()}), nil
	}

	functionKind := b.getRegisterKind(functionReg)
	if functionKind.KindType != ir.Kind_Function {
		return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: %T", shared.ErrNotFunction, call.Target)
	}

	argReg, err := c.compileCallArg(b, call.Args, functionKind)
	if err != nil {
		return 0, 0, ir.KindInfo{}, err
	}

	return functionReg, argReg, functionKind, nil
}

func isBuiltinCall(call Call) bool {
	target, ok := call.Target.(VariableReturn)
	return ok && slices.Contains(builtinFunctionNames, target.Label)
}

func (c *Compiler) compileBuiltinCall(b *blockBuilder, call Call) (int, error) {
	if len(call.Args) != 1 {
		return 0, fmt.Errorf("%w: expected 1, got %d", shared.ErrCallArgCount, len(call.Args))
	}

	argReg, err := c.compileBuiltinArg(b, call)
	if err != nil {
		return 0, err
	}

	label := call.Target.(VariableReturn).Label
	if b.isNever(argReg) {
		return b.declareNever(builtinResultKind(b, argReg, label)), nil
	}

	if isLinearKind(b.getRegisterKind(argReg)) && label != "length" && label != "wait" {
		return 0, fmt.Errorf("%w: %s", shared.ErrRoutineOperation, label)
	}

	switch label {
	case "wait":
		return c.compileWait(b, argReg)
	case "tostring":
		resultReg := b.declareRegister(ir.MakeValueString(""))
		b.addInstruction(ir.MakeInstructionToString(resultReg, argReg))
		return resultReg, nil
	case "tonumber":
		if b.getRegisterKind(argReg).KindType != ir.Kind_String {
			return 0, shared.ErrToNumberNotString
		}

		numberOrError := TypeAnnotation{Members: []TypeAnnotation{{Name: "number"}, {Name: "error"}}}
		resultKind, err := b.resolveType(numberOrError)
		if err != nil {
			return 0, err
		}

		resultReg := b.declareRegister(ir.Value{Kind: resultKind})
		b.addInstruction(ir.MakeInstructionToNumber(resultReg, argReg, shared.InvalidNumberErrorID))
		return resultReg, nil
	case "length":
		if isKindTypeVar(b.getRegisterKind(argReg)) {
			return 0, fmt.Errorf("%w: length", shared.ErrTypeVarOperation)
		}

		switch b.getRegisterKind(argReg).KindType {
		case ir.Kind_String, ir.Kind_List, ir.Kind_Tuple, ir.Kind_Record, ir.Kind_Error, ir.Kind_Map:
		default:
			return 0, shared.ErrLenUnsupportedKind
		}

		resultReg := b.declareRegister(ir.MakeValueNumber(0))
		b.addInstruction(ir.MakeInstructionLen(resultReg, argReg))
		return resultReg, nil
	case "panic":
		return b.compilePanic(argReg), nil
	}

	return 0, fmt.Errorf("%w: %T", shared.ErrExprNotSupported, call)
}

func builtinResultKind(b *blockBuilder, argReg int, label string) ir.KindInfo {
	switch label {
	case "wait":
		if isLinearKind(b.getRegisterKind(argReg)) {
			return waitedKind(b.getRegisterKind(argReg))
		}
		return ir.MakeKindNone()
	case "tostring":
		return ir.MakeKindString()
	case "tonumber":
		numberOrError := TypeAnnotation{Members: []TypeAnnotation{{Name: "number"}, {Name: "error"}}}
		kind, err := b.resolveType(numberOrError)
		if err != nil {
			return ir.MakeKindNone()
		}
		return kind
	case "length":
		return ir.MakeKindNumber()
	case "panic":
		return ir.MakeKindString()
	}
	return ir.MakeKindNone()
}

func (b *blockBuilder) compilePanic(valueReg int) int {
	messageReg := b.declareRegister(ir.MakeValueString(""))
	b.addInstruction(ir.MakeInstructionToString(messageReg, valueReg))
	b.addInstruction(ir.MakeInstructionPanic(messageReg))
	b.markNever(messageReg)
	return messageReg
}

func (c *Compiler) compileBuiltinArg(b *blockBuilder, call Call) (int, error) {
	if variable, ok := call.Args[0].(VariableReturn); ok && call.Target.(VariableReturn).Label == "length" {
		if varInfo, found := b.lookupVariable(variable.Label); found && varInfo.generic == nil && isLinearKind(b.variableKind(varInfo)) {
			return varInfo.register, b.checkRoutineUse(variable.Label, varInfo)
		}
	}

	return c.compileExpr(b, call.Args[0])
}

func (c *Compiler) compileMethodCall(b *blockBuilder, call MethodCall, expectedKind ir.KindInfo) (int, error) {
	receiverReg, err := c.compileExpr(b, call.Receiver)
	if err != nil {
		return 0, err
	}

	if b.isNever(receiverReg) {
		for _, arg := range call.Args {
			if _, err := c.compileDeadExpr(b, arg); err != nil {
				return 0, err
			}
		}
		return b.declareNever(ir.MakeKindNone()), nil
	}

	method, err := b.lookupMethod(b.getRegisterKind(receiverReg), call.Method)
	if err != nil {
		return 0, err
	}

	var functionReg, argReg int
	var functionKind ir.KindInfo
	if method.generic != nil {
		functionReg, argReg, functionKind, err = c.compileGenericMethodCallParts(b, method.generic, receiverReg, call.Args, expectedKind)
		if err != nil {
			return 0, err
		}
	} else {
		functionReg = b.readMethodFunction(method)
		argReg, err = c.compileMethodCallArg(b, receiverReg, call.Args, method.kind)
		if err != nil {
			return 0, err
		}
		functionKind = method.kind
	}

	resultKind := functionKind.Params[len(functionKind.Params)-1]
	if b.isNever(functionReg) || (argReg != -1 && b.isNever(argReg)) {
		b.consumeInFlight(argReg)
		return b.declareNever(resultKind), nil
	}

	b.consumeInFlight(argReg)
	resultReg := b.declareRegister(ir.Value{Kind: resultKind})
	b.addInstruction(ir.MakeInstructionCall(resultReg, functionReg, argReg))
	b.markInFlight(resultReg)
	return resultReg, nil
}

func (c *Compiler) compileMethodDefinition(b *blockBuilder, method MethodDefinition, moduleTop bool) (int, error) {
	if method.Public && !moduleTop {
		return 0, fmt.Errorf("%w: %s", shared.ErrPublicNotModuleTopLevel, method.Label)
	}
	if len(b.typeVars) != 0 {
		return 0, fmt.Errorf("%w: %s", shared.ErrGenericMethod, method.Label)
	}

	if len(method.Annotation.Inputs) == 0 {
		return 0, fmt.Errorf("%w: %s", shared.ErrMethodReceiverNotRecord, method.Label)
	}

	var receiverHasTypeVar bool
	collectTypeVars(method.Annotation.Inputs[0].Type, func(string) { receiverHasTypeVar = true })
	if receiverHasTypeVar {
		return 0, fmt.Errorf("%w: %s", shared.ErrGenericMethod, method.Label)
	}

	receiverKind, err := b.resolveType(method.Annotation.Inputs[0].Type)
	if err != nil {
		return 0, err
	}
	if receiverKind.KindType != ir.Kind_Record {
		return 0, fmt.Errorf("%w: %s", shared.ErrMethodReceiverNotRecord, method.Label)
	}

	info, ok := b.typeScopes[len(b.typeScopes)-1][receiverKind.KindName]
	if !ok || !ir.IsSameKind(info.kind, receiverKind) {
		return 0, fmt.Errorf("%w: %s", shared.ErrMethodReceiverNotRecord, method.Label)
	}
	if ir.RecordFieldIndex(receiverKind, method.Label) != -1 {
		return 0, fmt.Errorf("%w: %s.%s", shared.ErrMethodFieldConflict, receiverKind.KindName, method.Label)
	}
	if info.methods == nil {
		info.methods = map[string]methodInfo{}
	}
	if _, exists := info.methods[method.Label]; exists {
		return 0, fmt.Errorf("%w: %s.%s", shared.ErrMethodDuplicate, receiverKind.KindName, method.Label)
	}

	typeVarNames := b.unboundTypeVars(method.Annotation, nil)
	if len(typeVarNames) != 0 {
		generic := &genericFunction{
			label:        method.Label,
			annotation:   method.Annotation,
			body:         method.Body,
			declaring:    b,
			imports:      c.imports,
			module:       c.currentModule,
			typeVarNames: typeVarNames,
			firstErrorID: c.nextErrorID,
		}
		info.methods[method.Label] = methodInfo{
			declaring: b,
			public:    method.Public,
			generic:   generic,
		}
		b.typeScopes[len(b.typeScopes)-1][receiverKind.KindName] = info
		generic.view = b.snapshot()

		if err := c.checkGenericFunction(generic); err != nil {
			return 0, fmt.Errorf("%w: method %s", err, method.Label)
		}
		return b.declareRegister(ir.MakeValueNone()), nil
	}

	kind, err := b.resolveType(method.Annotation)
	if err != nil {
		return 0, err
	}

	functionReg := b.declareRegister(ir.Value{Kind: kind})
	info.methods[method.Label] = methodInfo{
		kind:      kind,
		register:  functionReg,
		declaring: b,
		public:    method.Public,
	}
	b.typeScopes[len(b.typeScopes)-1][receiverKind.KindName] = info

	blockID, err := c.compileFunctionBlock(b, method.Annotation, kind, method.Body, nil)
	if err != nil {
		return 0, fmt.Errorf("%w: method %s", err, method.Label)
	}
	b.addInstruction(ir.MakeInstructionFunctionNew(functionReg, blockID))
	return functionReg, nil
}

func (c *Compiler) compileMethodCallArg(b *blockBuilder, receiverReg int, args []Expr, functionKind ir.KindInfo) (int, error) {
	total := len(args) + 1
	if len(functionKind.Params) == 1 {
		return 0, fmt.Errorf("%w: expected 0, got %d", shared.ErrCallArgCount, total)
	}

	paramKind := functionKind.Params[0]
	if total == 1 {
		argReg, err := b.convertToKind(paramKind, receiverReg)
		if err != nil {
			return 0, fmt.Errorf("%w: call arg", err)
		}
		return argReg, nil
	}

	if paramKind.KindType != ir.Kind_Tuple || len(paramKind.Params) != total {
		return 0, fmt.Errorf("%w: got %d", shared.ErrCallArgCount, total)
	}

	tupleReg := b.declareRegister(ir.Value{Kind: paramKind})
	b.addInstruction(ir.MakeInstructionTupleNew(tupleReg))
	argRegs := make([]int, total)
	receiverArg, err := b.convertToKind(paramKind.Params[0], receiverReg)
	if err != nil {
		return 0, fmt.Errorf("%w: call arg", err)
	}
	argRegs[0] = receiverArg
	indexReg := b.declareRegister(ir.MakeValueNumber(0))
	b.addInstruction(ir.MakeInstructionTupleSet(tupleReg, indexReg, receiverArg))
	unreachable := b.isNever(receiverArg)
	for i, arg := range args {
		var valueReg int
		var err error
		if unreachable {
			valueReg, err = c.compileDeadValueAs(b, arg, paramKind.Params[i+1])
		} else {
			valueReg, err = c.compileValueAs(b, arg, paramKind.Params[i+1])
		}
		if err != nil {
			return 0, fmt.Errorf("%w: call arg %d", err, i+1)
		}
		argRegs[i+1] = valueReg
		if !unreachable && b.isNever(valueReg) {
			unreachable = true
		}

		indexReg := b.declareRegister(ir.MakeValueNumber(float64(i + 1)))
		b.addInstruction(ir.MakeInstructionTupleSet(tupleReg, indexReg, valueReg))
	}
	if unreachable {
		b.markNever(tupleReg)
		for _, argReg := range argRegs {
			b.consumeInFlight(argReg)
		}
		return tupleReg, nil
	}
	b.transferInFlight(argRegs, tupleReg)

	return tupleReg, nil
}

func (c *Compiler) compileCall(b *blockBuilder, call Call, expectedKind ir.KindInfo) (int, error) {
	if isBuiltinCall(call) {
		return c.compileBuiltinCall(b, call)
	}

	functionReg, argReg, functionKind, err := c.compileCallParts(b, call, expectedKind)
	if err != nil {
		return 0, err
	}

	resultKind := functionKind.Params[len(functionKind.Params)-1]
	if b.isNever(functionReg) || (argReg != -1 && b.isNever(argReg)) {
		b.consumeInFlight(argReg)
		return b.declareNever(resultKind), nil
	}

	b.consumeInFlight(argReg)
	resultReg := b.declareRegister(ir.Value{Kind: resultKind})
	b.addInstruction(ir.MakeInstructionCall(resultReg, functionReg, argReg))
	b.markInFlight(resultReg)
	return resultReg, nil
}

func (c *Compiler) compileDeadCallArgs(b *blockBuilder, args []Expr) error {
	for _, arg := range args {
		if _, err := c.compileDeadExpr(b, arg); err != nil {
			return err
		}
	}
	return nil
}

func (c *Compiler) compileCallArg(b *blockBuilder, args []Expr, functionKind ir.KindInfo) (int, error) {
	if len(functionKind.Params) == 1 {
		if len(args) != 0 {
			return 0, fmt.Errorf("%w: expected 0, got %d", shared.ErrCallArgCount, len(args))
		}
		return -1, nil
	}

	paramKind := functionKind.Params[0]
	if len(args) == 0 {
		return 0, fmt.Errorf("%w: expected at least 1, got 0", shared.ErrCallArgCount)
	}

	if len(args) == 1 {
		argReg, err := c.compileValueAs(b, args[0], paramKind)
		if err != nil {
			return 0, fmt.Errorf("%w: call arg", err)
		}
		return argReg, nil
	}

	if paramKind.KindType != ir.Kind_Tuple || len(paramKind.Params) != len(args) {
		return 0, fmt.Errorf("%w: got %d", shared.ErrCallArgCount, len(args))
	}

	tupleReg := b.declareRegister(ir.Value{Kind: paramKind})
	b.addInstruction(ir.MakeInstructionTupleNew(tupleReg))
	argRegs := make([]int, len(args))
	unreachable := false
	for i, arg := range args {
		var valueReg int
		var err error
		if unreachable {
			valueReg, err = c.compileDeadValueAs(b, arg, paramKind.Params[i])
		} else {
			valueReg, err = c.compileValueAs(b, arg, paramKind.Params[i])
		}
		if err != nil {
			return 0, fmt.Errorf("%w: call arg %d", err, i)
		}
		argRegs[i] = valueReg
		if !unreachable && b.isNever(valueReg) {
			unreachable = true
		}

		indexReg := b.declareRegister(ir.MakeValueNumber(float64(i)))
		b.addInstruction(ir.MakeInstructionTupleSet(tupleReg, indexReg, valueReg))
	}
	if unreachable {
		b.markNever(tupleReg)
		for _, argReg := range argRegs {
			b.consumeInFlight(argReg)
		}
		return tupleReg, nil
	}
	b.transferInFlight(argRegs, tupleReg)

	return tupleReg, nil
}

func (c *Compiler) compileNewVariableValue(b *blockBuilder, assign VariableAssign) (ir.KindInfo, int, error) {
	if assign.Annotation == nil {
		value, err := c.compileExpr(b, assign.Value)
		if err != nil {
			return ir.KindInfo{}, 0, err
		}

		return b.getRegisterKind(value), value, nil
	}

	kind, err := b.resolveType(*assign.Annotation)
	if err != nil {
		return ir.KindInfo{}, 0, err
	}

	if message, ok := assign.Value.(StringLiteral); ok && kind.KindType == ir.Kind_Error {
		errorReg := c.compileErrorNew(b, message.Value, c.nextErrorID)
		c.nextErrorID++
		return kind, errorReg, nil
	}

	if externError, ok := assign.Value.(ExternError); ok && kind.KindType == ir.Kind_Error {
		resolved, ok := c.externErrors[externError.Name]
		if !ok {
			return ir.KindInfo{}, 0, fmt.Errorf("%w: %s", shared.ErrExternErrorNotFound, externError.Name)
		}
		return kind, c.compileErrorNew(b, resolved.Message, resolved.ID), nil
	}

	value, err := c.compileValueAs(b, assign.Value, kind)
	if err != nil {
		return ir.KindInfo{}, 0, fmt.Errorf("%w: %s is declared as %s", err, assign.Label, assign.Annotation)
	}

	return kind, value, nil
}

func (c *Compiler) compileErrorNew(b *blockBuilder, message string, errorID int) int {
	messageReg := b.declareRegister(ir.MakeValueString(message))
	errorReg := b.declareRegister(ir.Value{Kind: ir.MakeKindError()})
	b.addInstruction(ir.MakeInstructionErrorNew(errorReg, messageReg, errorID))
	return errorReg
}

func (c *Compiler) compileErrorPropagate(b *blockBuilder, propagate ErrorPropagate) (int, error) {
	unionReg, err := c.compileExpr(b, propagate.Value)
	if err != nil {
		return 0, err
	}

	if b.dead > 0 {
		// The exit never happens, but the operand still has to be a value the operator could propagate.
		if !b.isNever(unionReg) && propagateKindInvalid(b.getRegisterKind(unionReg)) {
			return 0, shared.ErrPropagateNotErrorUnion
		}
		return b.declareNever(b.getRegisterKind(unionReg)), nil
	}

	if b.isNever(unionReg) {
		// The operand already left the function or loop, so this operator performs no exit of its own.
		return unionReg, nil
	}

	if err := b.checkNoPendingRoutines(unionReg); err != nil {
		return 0, err
	}

	errorKind := ir.MakeKindError()
	if !isUnionMember(b.getRegisterKind(unionReg), errorKind) {
		return 0, shared.ErrPropagateNotErrorUnion
	}

	resultKind := b.block.ResultKind
	if b.block.HasParent && !ir.IsSameKind(resultKind, errorKind) && !isUnionMember(resultKind, errorKind) {
		return 0, shared.ErrPropagateResultKind
	}

	errorLabel := b.newLabel()
	successLabel := b.newLabel()
	errorReg := b.declareRegister(ir.Value{Kind: errorKind})
	conditionReg := b.declareRegister(ir.MakeValueBool(false))
	b.addInstruction(ir.MakeInstructionUnionIs(conditionReg, unionReg, errorReg))
	b.addInstruction(ir.MakeInstructionJumpIf(conditionReg, errorLabel, successLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(errorLabel))
	b.addInstruction(ir.MakeInstructionUnionGet(unionReg, errorReg))
	if b.block.HasParent {
		exitReg, err := b.convertToKind(resultKind, errorReg)
		if err != nil {
			return 0, err
		}
		b.addInstruction(ir.MakeInstructionExit(exitReg))
	} else {
		b.compilePanic(errorReg)
	}
	b.addInstruction(ir.MakeInstructionLineLabel(successLabel))
	return b.narrowUnionWithout(unionReg, errorKind), nil
}

func (c *Compiler) compileWhen(b *blockBuilder, when When) (int, error) {
	conditionReg, err := c.compileExpr(b, when.Condition)
	if err != nil {
		return 0, err
	}

	if b.isNever(conditionReg) {
		if _, err := c.compileDeadExpr(b, when.Value); err != nil {
			return 0, err
		}
		return conditionReg, nil
	}

	if b.getRegisterKind(conditionReg).KindType != ir.Kind_Bool {
		return 0, shared.ErrWhenConditionNotBool
	}

	if b.dead > 0 || b.deadBody > 0 {
		if _, err := c.compileDeadExpr(b, when.Value); err != nil {
			return 0, err
		}
		return b.declareRegister(ir.MakeValueNone()), nil
	}

	exitLabel := b.newLabel()
	continueLabel := b.newLabel()
	b.addInstruction(ir.MakeInstructionJumpIf(conditionReg, exitLabel, continueLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(exitLabel))

	routinesBefore := b.snapshotRoutines()
	inFlightBefore := b.snapshotInFlight()
	if err := c.compileWhenExit(b, when.Value); err != nil {
		return 0, err
	}
	b.restoreRoutines(routinesBefore)
	b.restoreInFlight(inFlightBefore)

	b.addInstruction(ir.MakeInstructionLineLabel(continueLabel))
	return b.declareRegister(ir.MakeValueNone()), nil
}

func (c *Compiler) compileWhenExit(b *blockBuilder, value Expr) error {
	if !b.block.HasParent {
		valueReg, err := c.compileExpr(b, value)
		if err != nil {
			return err
		}
		if !b.isNever(valueReg) {
			b.compilePanic(valueReg)
		}
		return nil
	}

	var valueReg int
	var err error
	if expected, ok := successContextKind(b.block.ResultKind); ok {
		valueReg, err = c.compileExprFor(b, value, expected)
	} else {
		valueReg, err = c.compileExpr(b, value)
	}
	if err != nil {
		return err
	}

	if b.isNever(valueReg) {
		return nil
	}

	if err := b.checkNoPendingRoutines(valueReg); err != nil {
		return err
	}

	exitReg, err := b.convertToKind(b.block.ResultKind, valueReg)
	if err != nil {
		return fmt.Errorf("%w: %w", shared.ErrWhenResultKind, err)
	}

	b.addInstruction(ir.MakeInstructionExit(exitReg))
	return nil
}

// successContextKind is the kind a value returned from a function is expected to produce.
// A result union with one non-error member has an unambiguous success kind.
func successContextKind(resultKind ir.KindInfo) (ir.KindInfo, bool) {
	if resultKind.KindType != ir.Kind_Union {
		if resultKind.KindType == ir.Kind_Error {
			return ir.KindInfo{}, false
		}
		return resultKind, true
	}

	var remaining []ir.KindInfo
	for _, member := range resultKind.Params {
		if !ir.IsSameKind(member, ir.MakeKindError()) {
			remaining = append(remaining, member)
		}
	}

	if len(remaining) == 1 {
		return remaining[0], true
	}

	return ir.KindInfo{}, false
}

// propagateKindInvalid reports whether a kind can never be an error union. A top-level type variable,
// or a union with a top-level type variable member, is left unchecked: some instantiation may include error.
func propagateKindInvalid(kind ir.KindInfo) bool {
	if isKindTypeVar(kind) || isUnionMember(kind, ir.MakeKindError()) {
		return false
	}

	if kind.KindType != ir.Kind_Union {
		return true
	}

	return !slices.ContainsFunc(kind.Params, isKindTypeVar)
}

func (b *blockBuilder) narrowUnionWithout(unionReg int, removedKind ir.KindInfo) int {
	var remainingKinds []ir.KindInfo
	for _, member := range b.getRegisterKind(unionReg).Params {
		if !ir.IsSameKind(member, removedKind) {
			remainingKinds = append(remainingKinds, member)
		}
	}

	if len(remainingKinds) == 1 {
		valueReg := b.declareRegister(ir.Value{Kind: remainingKinds[0]})
		b.addInstruction(ir.MakeInstructionUnionGet(unionReg, valueReg))
		b.transferInFlight([]int{unionReg}, valueReg)
		return valueReg
	}

	narrowedReg := b.declareRegister(ir.Value{Kind: ir.MakeKindUnion(remainingKinds)})
	endLabel := b.newLabel()
	for i, member := range remainingKinds {
		nextLabel := b.newLabel()
		memberReg := b.declareRegister(ir.Value{Kind: member})
		if i < len(remainingKinds)-1 {
			memberLabel := b.newLabel()
			conditionReg := b.declareRegister(ir.MakeValueBool(false))
			b.addInstruction(ir.MakeInstructionUnionIs(conditionReg, unionReg, memberReg))
			b.addInstruction(ir.MakeInstructionJumpIf(conditionReg, memberLabel, nextLabel))
			b.addInstruction(ir.MakeInstructionLineLabel(memberLabel))
		}

		b.addInstruction(ir.MakeInstructionUnionGet(unionReg, memberReg))
		b.addInstruction(ir.MakeInstructionUnionSet(narrowedReg, memberReg))
		b.addInstruction(ir.MakeInstructionJump(endLabel))
		b.addInstruction(ir.MakeInstructionLineLabel(nextLabel))
	}
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	b.transferInFlight([]int{unionReg}, narrowedReg)
	return narrowedReg
}

func (c *Compiler) compileValueAs(b *blockBuilder, expr Expr, kind ir.KindInfo) (register int, err error) {
	defer func() { err = shared.AtPosition(err, expr.SourcePosition()) }()

	value, err := c.compileExprFor(b, expr, kind)
	if err != nil {
		return 0, err
	}

	return b.convertToKind(kind, value)
}

func (c *Compiler) compileExprFor(b *blockBuilder, expr Expr, kind ir.KindInfo) (register int, err error) {
	defer func() { err = shared.AtPosition(err, expr.SourcePosition()) }()

	// Parentheses group an expression without changing the type its context expects.
	if block, ok := expr.(BlockEval); ok {
		b.pushScope()
		reg, err := c.compileExprsAs(b, block.Expressions, kind)
		if err == nil {
			err = b.checkScopeRoutines()
		}
		b.popScope()
		return reg, err
	}

	if literal, ok := expr.(ListLiteral); ok && len(literal.Values) == 0 {
		return c.compileEmptyLiteral(b, literal, kind)
	}

	if operation, ok := expr.(Operation); ok && isListLiteralConcat(operation) {
		return c.compileListLiteralConcat(b, operation, kind)
	}

	if literal, ok := expr.(RecordLiteral); ok {
		return c.compileRecordLiteral(b, literal, kind)
	}

	if literal, ok := expr.(MapLiteral); ok && kind.KindType == ir.Kind_Map {
		return c.compileTypedMapLiteral(b, literal, kind)
	}

	if literal, ok := expr.(ListLiteral); ok && kind.KindType == ir.Kind_List {
		return c.compileTypedListLiteral(b, literal, kind)
	}

	if literal, ok := expr.(TupleLiteral); ok && kind.KindType == ir.Kind_Tuple {
		return c.compileTypedTupleLiteral(b, literal, kind)
	}

	if call, ok := expr.(Call); ok {
		return c.compileCall(b, call, kind)
	}

	if call, ok := expr.(MethodCall); ok {
		return c.compileMethodCall(b, call, kind)
	}

	return c.compileExpr(b, expr)
}

func (c *Compiler) compileEmptyLiteral(b *blockBuilder, literal ListLiteral, kind ir.KindInfo) (int, error) {
	switch kind.KindType {
	case ir.Kind_List:
		return b.emitList(kind, nil), nil
	case ir.Kind_Map:
		return b.emitMap(kind, nil, nil), nil
	case ir.Kind_Record:
		return c.compileRecordLiteral(b, RecordLiteral{Position: literal.Position}, kind)
	}

	return 0, shared.ErrEmptyLiteralNoType
}

func (c *Compiler) compileRecordLiteral(b *blockBuilder, literal RecordLiteral, kind ir.KindInfo) (int, error) {
	if kind.KindType != ir.Kind_Record {
		return 0, shared.ErrRecordLiteralNoType
	}

	recordReg := b.declareRegister(ir.Value{Kind: kind})
	if defaultReg, ok := b.lookupRecordDefault(kind); ok {
		b.addInstruction(ir.MakeInstructionCopy(recordReg, defaultReg))
	} else {
		b.addInstruction(ir.MakeInstructionRecordNew(recordReg))
	}

	var setFields []string
	unreachable := false
	for _, field := range literal.Fields {
		if slices.Contains(setFields, field.Name) {
			return 0, fmt.Errorf("%w: %s", shared.ErrRecordDuplicateField, field.Name)
		}
		setFields = append(setFields, field.Name)

		fieldIndex, fieldKind, err := b.accessField(kind, field.Name)
		if err != nil {
			return 0, err
		}

		var valueReg int
		if unreachable {
			valueReg, err = c.compileDeadValueAs(b, field.Value, fieldKind)
		} else {
			valueReg, err = c.compileValueAs(b, field.Value, fieldKind)
		}
		if err != nil {
			return 0, fmt.Errorf("%w: field %s", err, field.Name)
		}
		if !unreachable && b.isNever(valueReg) {
			unreachable = true
		}

		b.addInstruction(ir.MakeInstructionRecordSet(recordReg, fieldIndex, valueReg))
	}
	if unreachable {
		b.markNever(recordReg)
	}

	return recordReg, nil
}

func recordField(recordKind ir.KindInfo, fieldName string) (int, ir.KindInfo, error) {
	if recordKind.KindType != ir.Kind_Record {
		return 0, ir.KindInfo{}, fmt.Errorf("%w: accessing field %s", shared.ErrNotRecord, fieldName)
	}

	fieldIndex := ir.RecordFieldIndex(recordKind, fieldName)
	if fieldIndex == -1 {
		return 0, ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrRecordNoField, fieldName)
	}

	fieldKind := recordKind.Params[fieldIndex]
	fieldKind.FieldName, fieldKind.FieldOwner, fieldKind.Public = "", "", false
	return fieldIndex, fieldKind, nil
}

// accessField is recordField for code that names a field, which may only use a
// field that is public or owned by the current module.
func (b *blockBuilder) accessField(recordKind ir.KindInfo, fieldName string) (int, ir.KindInfo, error) {
	fieldIndex, fieldKind, err := recordField(recordKind, fieldName)
	if err != nil {
		return 0, ir.KindInfo{}, err
	}

	field := recordKind.Params[fieldIndex]
	if !field.Public && field.FieldOwner != b.currentModule() {
		return 0, ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrRecordFieldNotPublic, fieldName)
	}

	return fieldIndex, fieldKind, nil
}

func (b *blockBuilder) resolveEnumCase(access FieldAccess) (ir.KindInfo, int, bool, error) {
	var enumKind ir.KindInfo
	switch target := access.Target.(type) {
	case VariableReturn:
		kind, ok := b.lookupType(target.Label)
		if !ok || kind.KindType != ir.Kind_Enum {
			return ir.KindInfo{}, 0, false, nil
		}
		enumKind = kind
	case FieldAccess:
		moduleLabel, ok := target.Target.(VariableReturn)
		if !ok {
			return ir.KindInfo{}, 0, false, nil
		}

		module, ok := b.importedModule(moduleLabel.Label)
		if !ok {
			return ir.KindInfo{}, 0, false, nil
		}

		info, ok := module.types[target.Field]
		if !ok || info.kind.KindType != ir.Kind_Enum {
			return ir.KindInfo{}, 0, false, nil
		}

		if !module.public[target.Field] {
			return ir.KindInfo{}, 0, false, fmt.Errorf("%w: %s", shared.ErrModuleMemberNotPublic, target.Field)
		}
		enumKind = info.kind
	default:
		return ir.KindInfo{}, 0, false, nil
	}

	caseIndex := ir.EnumCaseIndex(enumKind, access.Field)
	if caseIndex == -1 {
		return ir.KindInfo{}, 0, false, fmt.Errorf("%w: %s.%s", shared.ErrEnumNoCase, enumKind.KindName, access.Field)
	}

	return enumKind, caseIndex, true, nil
}

func (c *Compiler) compileFieldAccess(b *blockBuilder, access FieldAccess) (int, error) {
	if variable, ok := access.Target.(VariableReturn); ok {
		if module, ok := b.importedModule(variable.Label); ok {
			return b.readModuleMember(module, access.Field)
		}
	}

	enumKind, caseIndex, isEnumCase, err := b.resolveEnumCase(access)
	if err != nil {
		return 0, err
	}
	if isEnumCase {
		return b.declareRegister(ir.MakeValueEnum(enumKind, caseIndex)), nil
	}

	targetReg, err := c.compileExpr(b, access.Target)
	if err != nil {
		return 0, err
	}

	if b.isNever(targetReg) {
		fieldKind := ir.MakeKindNone()
		if _, kind, err := b.accessField(b.getRegisterKind(targetReg), access.Field); err == nil {
			fieldKind = kind
		}
		return b.declareNever(fieldKind), nil
	}

	fieldIndex, fieldKind, err := b.accessField(b.getRegisterKind(targetReg), access.Field)
	if err != nil {
		return 0, err
	}

	resultReg := b.declareRegister(ir.Value{Kind: fieldKind})
	b.addInstruction(ir.MakeInstructionRecordGet(targetReg, resultReg, fieldIndex))
	return resultReg, nil
}

func (c *Compiler) compileRecordWith(b *blockBuilder, with RecordWith) (int, error) {
	if path, ok := overlappingWithPath(with.Fields); ok {
		return 0, fmt.Errorf("%w: %s", shared.ErrRecordDuplicateField, path)
	}

	targetReg, err := c.compileExpr(b, with.Target)
	if err != nil {
		return 0, err
	}

	if b.isNever(targetReg) {
		for _, field := range with.Fields {
			if _, err := c.compileDeadExpr(b, field.Value); err != nil {
				return 0, err
			}
		}
		return b.declareNever(ir.MakeKindNone()), nil
	}

	kind := b.getRegisterKind(targetReg)
	if kind.KindType != ir.Kind_Record {
		return 0, fmt.Errorf("%w: with target", shared.ErrNotRecord)
	}

	resultReg := b.declareRegister(ir.Value{Kind: kind})
	b.addInstruction(ir.MakeInstructionCopy(resultReg, targetReg))
	unreachable := false
	for _, field := range with.Fields {
		if unreachable {
			b.dead++
		}
		fieldUnreachable, err := c.compileFieldPathStore(b, resultReg, field.Path, field.Value)
		if unreachable {
			b.dead--
		}
		if err != nil {
			return 0, err
		}
		if fieldUnreachable {
			unreachable = true
		}
	}
	if unreachable {
		b.markNever(resultReg)
	}

	return resultReg, nil
}

func overlappingWithPath(fields []RecordWithField) (string, bool) {
	for i, field := range fields {
		for _, other := range fields[i+1:] {
			sharedLength := min(len(field.Path), len(other.Path))
			if slices.Equal(field.Path[:sharedLength], other.Path[:sharedLength]) {
				return strings.Join(other.Path, "."), true
			}
		}
	}

	return "", false
}

func (c *Compiler) compileFieldPathStore(b *blockBuilder, containerReg int, path []string, value Expr) (bool, error) {
	fieldIndex, fieldKind, err := b.accessField(b.getRegisterKind(containerReg), path[0])
	if err != nil {
		return false, err
	}

	if len(path) > 1 {
		innerReg := b.declareRegister(ir.Value{Kind: fieldKind})
		innerUnreachable := b.isNever(containerReg)
		if !innerUnreachable {
			b.addInstruction(ir.MakeInstructionRecordGet(containerReg, innerReg, fieldIndex))
		} else {
			b.markNever(innerReg)
		}
		valueUnreachable, err := c.compileFieldPathStore(b, innerReg, path[1:], value)
		if err != nil {
			return false, err
		}

		b.addInstruction(ir.MakeInstructionRecordSet(containerReg, fieldIndex, innerReg))
		return innerUnreachable || valueUnreachable, nil
	}

	valueReg, err := c.compileValueAs(b, value, fieldKind)
	if err != nil {
		return false, fmt.Errorf("%w: field %s", err, path[0])
	}

	b.addInstruction(ir.MakeInstructionRecordSet(containerReg, fieldIndex, valueReg))
	return b.isNever(containerReg) || b.isNever(valueReg), nil
}

func checkAnnotation(b *blockBuilder, assign VariableAssign, variableKind ir.KindInfo) error {
	if assign.Annotation == nil {
		return nil
	}

	kind, err := b.resolveType(*assign.Annotation)
	if err != nil {
		return err
	}

	if !ir.IsSameKind(kind, variableKind) {
		return fmt.Errorf("%w: %s is declared as %s", shared.ErrTypeMismatch, assign.Label, assign.Annotation)
	}

	return nil
}

func (b *blockBuilder) resolveType(t TypeAnnotation) (ir.KindInfo, error) {
	if len(t.Members) != 0 {
		return b.resolveUnionType(t)
	}

	if t.Module != "" {
		return b.resolveModuleType(t)
	}

	if isTypeVar(t.Name) {
		kind, ok := b.lookupTypeVar(t.Name)
		if !ok {
			return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnknownTypeVar, t.Name)
		}
		return kind, nil
	}

	if t.Name == "function" {
		return b.resolveFunctionType(t)
	}

	params := make([]ir.KindInfo, len(t.Params))
	for i, p := range t.Params {
		kind, err := b.resolveType(p)
		if err != nil {
			return ir.KindInfo{}, err
		}
		params[i] = kind
	}

	switch t.Name {
	case "number", "string", "bool", "error":
		if len(params) != 0 {
			return ir.KindInfo{}, fmt.Errorf("%w: %s takes no type parameters", shared.ErrInvalidTypeParams, t)
		}
	case "list", "routine":
		if len(params) != 1 {
			return ir.KindInfo{}, fmt.Errorf("%w: %s takes exactly 1 type parameter", shared.ErrInvalidTypeParams, t)
		}
	case "tuple":
		if len(params) == 0 {
			return ir.KindInfo{}, fmt.Errorf("%w: %s takes at least 1 type parameter", shared.ErrInvalidTypeParams, t)
		}
	case "map":
		if len(params) != 2 {
			return ir.KindInfo{}, fmt.Errorf("%w: %s takes exactly 2 type parameters", shared.ErrInvalidTypeParams, t)
		}
		if !ir.IsValidMapKeyKind(params[0]) {
			return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrMapKeyKind, t)
		}
	}

	switch t.Name {
	case "number":
		return ir.MakeKindNumber(), nil
	case "string":
		return ir.MakeKindString(), nil
	case "bool":
		return ir.MakeKindBool(), nil
	case "error":
		return ir.MakeKindError(), nil
	case "none":
		return ir.MakeKindNone(), nil
	case "list":
		return ir.MakeKindList(params[0]), nil
	case "routine":
		return ir.MakeKindRoutine(params[0]), nil
	case "tuple":
		return ir.MakeKindTuple(params), nil
	case "map":
		return ir.MakeKindMap(params[0], params[1]), nil
	}

	kind, ok := b.lookupType(t.Name)
	if !ok {
		return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnknownType, t.Name)
	}

	if len(params) != 0 {
		return ir.KindInfo{}, fmt.Errorf("%w: %s takes no type parameters", shared.ErrInvalidTypeParams, t)
	}

	return kind, nil
}

var builtinTypeNames = []string{"number", "string", "bool", "error", "list", "tuple", "map", "record", "enum", "function", "none", "routine"}

var builtinFunctionNames = []string{"tostring", "tonumber", "length", "panic", "wait"}

var builtinErrorNames = []string{"errInvalidNumber"}

func isBuiltinName(label string) bool {
	return label == "none" || slices.Contains(builtinFunctionNames, label) || slices.Contains(builtinErrorNames, label)
}

func (b *blockBuilder) resolveFunctionType(t TypeAnnotation) (ir.KindInfo, error) {
	inputKinds := make([]ir.KindInfo, len(t.Inputs))
	for i, input := range t.Inputs {
		kind, err := b.resolveType(input.Type)
		if err != nil {
			return ir.KindInfo{}, err
		}
		inputKinds[i] = kind
	}

	outputKinds := make([]ir.KindInfo, len(t.Outputs))
	for i, output := range t.Outputs {
		kind, err := b.resolveType(output)
		if err != nil {
			return ir.KindInfo{}, err
		}
		outputKinds[i] = kind
	}

	if slices.ContainsFunc(outputKinds, isLinearKind) {
		return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrRoutineResult, t)
	}

	var functionKinds []ir.KindInfo
	if len(inputKinds) != 0 {
		functionKinds = append(functionKinds, packKinds(inputKinds))
	}

	return ir.MakeKindFunction(append(functionKinds, packKinds(outputKinds))), nil
}

func packKinds(kinds []ir.KindInfo) ir.KindInfo {
	if len(kinds) == 1 {
		return kinds[0]
	}

	return ir.MakeKindTuple(kinds)
}

func (b *blockBuilder) checkTypeLabel(label string) error {
	if isBuiltinName(label) {
		return fmt.Errorf("%w: %s", shared.ErrBuiltinReserved, label)
	}

	if _, ok := b.importedModule(label); ok {
		return fmt.Errorf("%w: %s", shared.ErrLabelAlreadyDeclared, label)
	}

	if _, ok := b.lookupVariable(label); ok {
		return fmt.Errorf("%w: %s", shared.ErrLabelAlreadyDeclared, label)
	}

	if _, ok := b.lookupType(label); ok || slices.Contains(builtinTypeNames, label) {
		return fmt.Errorf("%w: %s", shared.ErrTypeAlreadyDefined, label)
	}

	return nil
}

func (b *blockBuilder) resolveRecordFields(definition RecordDefinition) ([]ir.KindInfo, error) {
	var fields []ir.KindInfo
	for _, field := range definition.Fields {
		fieldKinds, err := b.resolveRecordFieldKinds(field)
		if err != nil {
			return nil, err
		}

		for _, kind := range fieldKinds {
			if slices.ContainsFunc(fields, func(existing ir.KindInfo) bool { return existing.FieldName == kind.FieldName }) {
				return nil, fmt.Errorf("%w: %s", shared.ErrRecordDuplicateField, kind.FieldName)
			}
			fields = append(fields, kind)
		}
	}

	return fields, nil
}

func (b *blockBuilder) hoistTypeKinds(exprs []Expr) error {
	var records []RecordDefinition
	var labels []string
	pendingTypes := b.typeScopes[len(b.typeScopes)-1]
	defer func() {
		for _, label := range labels {
			delete(pendingTypes, label)
		}
	}()

	for _, expr := range exprs {
		var label string
		var kind ir.KindInfo
		switch definition := expr.(type) {
		case RecordDefinition:
			label, kind = definition.Label, b.makeRecordKind(definition.Label, nil)
			records = append(records, definition)
		case EnumDefinition:
			label, kind = definition.Label, ir.MakeKindEnum(definition.Label, definition.Cases)
		default:
			continue
		}

		if slices.Contains(labels, label) {
			return shared.AtPosition(fmt.Errorf("%w: %s", shared.ErrTypeAlreadyDefined, label), expr.SourcePosition())
		}

		if err := b.checkTypeLabel(label); err != nil {
			return shared.AtPosition(err, expr.SourcePosition())
		}

		labels = append(labels, label)
		b.declareType(label, typeInfo{kind: kind, methods: map[string]methodInfo{}})
	}

	recordFields := make([][]ir.KindInfo, len(records))
	for i, definition := range records {
		fields, err := b.resolveRecordFields(definition)
		if err != nil {
			return err
		}
		recordFields[i] = fields
		methods := map[string]methodInfo{}
		if existing, ok := pendingTypes[definition.Label]; ok && existing.methods != nil {
			methods = existing.methods
		}
		b.declareType(definition.Label, typeInfo{kind: b.makeRecordKind(definition.Label, fields), methods: methods})
	}

	for i, definition := range records {
		for _, fields := range recordFields {
			ir.LinkRecordReferences(fields, b.makeRecordKind(definition.Label, recordFields[i]), make(map[*ir.KindInfo]bool))
		}
	}

	for i, definition := range records {
		recordKind := b.makeRecordKind(definition.Label, recordFields[i])
		if !ir.IsInhabited(recordKind) {
			return shared.AtPosition(fmt.Errorf("%w: %s", shared.ErrRecordNoBaseCase, definition.Label), definition.Position)
		}
		b.hoistedRecords[len(b.hoistedRecords)-1][definition.Label] = recordKind
	}

	return nil
}

func (c *Compiler) defineRecord(b *blockBuilder, definition RecordDefinition) (int, error) {
	if err := b.checkTypeLabel(definition.Label); err != nil {
		return 0, err
	}

	recordKind, ok := b.hoistedRecords[len(b.hoistedRecords)-1][definition.Label]
	if ok {
		delete(b.hoistedRecords[len(b.hoistedRecords)-1], definition.Label)
	} else {
		fields, err := b.resolveRecordFields(definition)
		if err != nil {
			return 0, err
		}
		recordKind = b.makeRecordKind(definition.Label, fields)
	}

	defaultReg := b.declareRegister(ir.Value{Kind: recordKind})
	b.addInstruction(ir.MakeInstructionRecordNew(defaultReg))
	unreachable := false
	for _, field := range definition.Fields {
		if field.Embedded {
			if err := b.copyEmbeddedDefaults(field, recordKind, defaultReg); err != nil {
				return 0, err
			}
			continue
		}

		fieldIndex, fieldKind, err := recordField(recordKind, field.Name)
		if err != nil {
			return 0, err
		}

		if field.Default == nil {
			if nestedDefaultReg, ok := b.lookupRecordDefault(fieldKind); ok {
				b.addInstruction(ir.MakeInstructionRecordSet(defaultReg, fieldIndex, nestedDefaultReg))
			}
			continue
		}

		valueReg, err := c.compileValueAs(b, field.Default, fieldKind)
		if err != nil {
			return 0, fmt.Errorf("%w: field %s", err, field.Name)
		}
		if b.isNever(valueReg) {
			unreachable = true
		}

		b.addInstruction(ir.MakeInstructionRecordSet(defaultReg, fieldIndex, valueReg))
	}

	methods := map[string]methodInfo{}
	if existing, ok := b.typeScopes[len(b.typeScopes)-1][definition.Label]; ok && existing.methods != nil {
		methods = existing.methods
	}
	b.declareType(definition.Label, typeInfo{
		kind:            recordKind,
		defaultRegister: defaultReg,
		methods:         methods,
	})
	if unreachable {
		return b.declareNever(recordKind), nil
	}
	return defaultReg, nil
}

func (b *blockBuilder) defineEnum(definition EnumDefinition) error {
	if err := b.checkTypeLabel(definition.Label); err != nil {
		return err
	}

	b.declareType(definition.Label, typeInfo{kind: ir.MakeKindEnum(definition.Label, definition.Cases)})
	return nil
}

func (b *blockBuilder) copyEmbeddedDefaults(field RecordField, recordKind ir.KindInfo, defaultReg int) error {
	embeddedKind, err := b.resolveType(field.Type)
	if err != nil {
		return err
	}

	embeddedDefaultReg, ok := b.lookupRecordDefault(embeddedKind)
	if !ok {
		return nil
	}

	for embeddedIndex, embeddedField := range embeddedKind.Params {
		fieldIndex, fieldKind, err := recordField(recordKind, embeddedField.FieldName)
		if err != nil {
			return err
		}

		valueReg := b.declareRegister(ir.Value{Kind: fieldKind})
		b.addInstruction(ir.MakeInstructionRecordGet(embeddedDefaultReg, valueReg, embeddedIndex))
		b.addInstruction(ir.MakeInstructionRecordSet(defaultReg, fieldIndex, valueReg))
	}

	return nil
}

func (b *blockBuilder) resolveRecordFieldKinds(field RecordField) (kinds []ir.KindInfo, err error) {
	defer func() { err = shared.AtPosition(err, field.Position) }()

	kind, err := b.resolveType(field.Type)
	if err != nil {
		return nil, err
	}

	if isLinearKind(kind) {
		return nil, fmt.Errorf("%w: %s", shared.ErrRoutineInRecord, field.Name)
	}

	if !field.Embedded {
		kind.FieldName = field.Name
		kind.FieldOwner = b.currentModule()
		kind.Public = field.Public
		return []ir.KindInfo{kind}, nil
	}

	if kind.KindType != ir.Kind_Record {
		return nil, fmt.Errorf("%w: embed %s", shared.ErrNotRecord, field.Type)
	}

	if len(kind.Params) == 0 {
		return nil, fmt.Errorf("%w: embed %s", shared.ErrRecordEmbedNotDefined, field.Type)
	}

	return kind.Params, nil
}

func (b *blockBuilder) resolveUnionType(t TypeAnnotation) (ir.KindInfo, error) {
	var members []ir.KindInfo
	var typeVarMembers []ir.KindInfo
	for _, m := range t.Members {
		kind, err := b.resolveType(m)
		if err != nil {
			return ir.KindInfo{}, err
		}

		if !isTypeVar(m.Name) {
			members = append(members, kind)
			continue
		}

		if kind.KindType == ir.Kind_Union {
			typeVarMembers = append(typeVarMembers, kind.Params...)
		} else {
			typeVarMembers = append(typeVarMembers, kind)
		}
	}

	sortUnionMembers(members)

	for i := 1; i < len(members); i++ {
		if ir.IsSameKind(members[i-1], members[i]) {
			return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrUnionDuplicateKind, t)
		}
	}

	for _, member := range typeVarMembers {
		if !slices.ContainsFunc(members, func(existing ir.KindInfo) bool { return ir.IsSameKind(existing, member) }) {
			members = append(members, member)
		}
	}

	if len(members) == 1 {
		return members[0], nil
	}

	sortUnionMembers(members)
	return ir.MakeKindUnion(members), nil
}

func (b *blockBuilder) unifyKinds(regNums []int, mixedErr error) (ir.KindInfo, error) {
	kind := b.getRegisterKind(regNums[0])
	for _, reg := range regNums {
		if !b.isNever(reg) {
			kind = b.getRegisterKind(reg)
			break
		}
	}

	for i, reg := range regNums {
		if b.isNever(reg) {
			regNums[i] = b.declareNever(kind)
			continue
		}

		if !ir.IsSameKind(kind, b.getRegisterKind(reg)) {
			return ir.KindInfo{}, mixedErr
		}
	}

	return kind, nil
}

func checkMapLiteralKeys(literal MapLiteral) error {
	seen := map[any]bool{}
	for _, entry := range literal.Entries {
		var value any
		switch key := entry.Key.(type) {
		case StringLiteral:
			value = key.Value
		case NumberLiteral:
			value = key.Value
		case BoolLiteralTrue:
			value = true
		case BoolLiteralFalse:
			value = false
		default:
			continue
		}

		if seen[value] {
			return fmt.Errorf("%w: %v", shared.ErrMapDuplicateKey, value)
		}
		seen[value] = true
	}

	return nil
}

func (c *Compiler) compileMapLiteral(b *blockBuilder, literal MapLiteral) (int, error) {
	if err := checkMapLiteralKeys(literal); err != nil {
		return 0, err
	}

	keyRegs := make([]int, len(literal.Entries))
	valueRegs := make([]int, len(literal.Entries))
	unreachable := false
	for i, entry := range literal.Entries {
		var keyReg, valueReg int
		var err error
		if unreachable {
			keyReg, err = c.compileDeadExpr(b, entry.Key)
		} else {
			keyReg, err = c.compileExpr(b, entry.Key)
		}
		if err != nil {
			return 0, err
		}

		if unreachable || b.isNever(keyReg) {
			valueReg, err = c.compileDeadExpr(b, entry.Value)
		} else {
			valueReg, err = c.compileExpr(b, entry.Value)
		}
		if err != nil {
			return 0, err
		}

		if b.isNever(keyReg) || b.isNever(valueReg) {
			unreachable = true
		}
		keyRegs[i], valueRegs[i] = keyReg, valueReg
	}

	keyKind, err := b.unifyKinds(keyRegs, shared.ErrMapMixedKinds)
	if err != nil {
		return 0, err
	}

	valueKind, err := b.unifyKinds(valueRegs, shared.ErrMapMixedKinds)
	if err != nil {
		return 0, err
	}

	if containsTypeVarKind(keyKind) {
		return 0, fmt.Errorf("%w: map key", shared.ErrTypeVarOperation)
	}

	if !ir.IsValidMapKeyKind(keyKind) {
		return 0, shared.ErrMapKeyKind
	}

	return b.emitMap(ir.MakeKindMap(keyKind, valueKind), keyRegs, valueRegs), nil
}

func (c *Compiler) compileTypedMapLiteral(b *blockBuilder, literal MapLiteral, kind ir.KindInfo) (int, error) {
	if err := checkMapLiteralKeys(literal); err != nil {
		return 0, err
	}

	keyRegs := make([]int, len(literal.Entries))
	valueRegs := make([]int, len(literal.Entries))
	unreachable := false
	for i, entry := range literal.Entries {
		var keyReg, valueReg int
		var err error
		if unreachable {
			keyReg, err = c.compileDeadValueAs(b, entry.Key, kind.Params[0])
		} else {
			keyReg, err = c.compileValueAs(b, entry.Key, kind.Params[0])
		}
		if err != nil {
			return 0, fmt.Errorf("%w: map key", err)
		}

		if unreachable || b.isNever(keyReg) {
			valueReg, err = c.compileDeadValueAs(b, entry.Value, kind.Params[1])
		} else {
			valueReg, err = c.compileValueAs(b, entry.Value, kind.Params[1])
		}
		if err != nil {
			return 0, fmt.Errorf("%w: map value", err)
		}

		if b.isNever(keyReg) || b.isNever(valueReg) {
			unreachable = true
		}
		keyRegs[i], valueRegs[i] = keyReg, valueReg
	}

	return b.emitMap(kind, keyRegs, valueRegs), nil
}

func (b *blockBuilder) emitMap(kind ir.KindInfo, keyRegs []int, valueRegs []int) int {
	mapReg := b.declareRegister(ir.Value{Kind: kind})
	b.addInstruction(ir.MakeInstructionMapNew(mapReg))
	unreachable := false
	for i := range keyRegs {
		if b.isNever(keyRegs[i]) || b.isNever(valueRegs[i]) {
			unreachable = true
		}
		b.addInstruction(ir.MakeInstructionMapSet(mapReg, keyRegs[i], valueRegs[i]))
	}
	if unreachable {
		b.markNever(mapReg)
		for _, reg := range keyRegs {
			b.consumeInFlight(reg)
		}
		for _, reg := range valueRegs {
			b.consumeInFlight(reg)
		}
	} else {
		b.transferInFlight(append(keyRegs, valueRegs...), mapReg)
	}

	return mapReg
}

func sortUnionMembers(members []ir.KindInfo) {
	slices.SortStableFunc(members, func(a, b ir.KindInfo) int {
		return strings.Compare(kindSortKey(a), kindSortKey(b))
	})
}

func kindSortKey(kind ir.KindInfo) string {
	if kind.KindType == ir.Kind_Record {
		return fmt.Sprintf("{%d %s %s}", kind.KindType, kind.KindName, kind.Module)
	}

	paramKeys := make([]string, len(kind.Params))
	for i, param := range kind.Params {
		paramKeys[i] = kindSortKey(param)
	}

	return fmt.Sprintf("{%d %s %s [%s]}", kind.KindType, kind.KindName, kind.FieldName, strings.Join(paramKeys, " "))
}

func withUnionMember(kind ir.KindInfo, memberKind ir.KindInfo) ir.KindInfo {
	if ir.IsSameKind(kind, memberKind) || isUnionMember(kind, memberKind) {
		return kind
	}

	members := []ir.KindInfo{kind, memberKind}
	if kind.KindType == ir.Kind_Union {
		members = append(slices.Clone(kind.Params), memberKind)
	}

	sortUnionMembers(members)
	return ir.MakeKindUnion(members)
}

func mergeKinds(kind ir.KindInfo, otherKind ir.KindInfo) ir.KindInfo {
	if otherKind.KindType != ir.Kind_Union {
		return withUnionMember(kind, otherKind)
	}

	for _, member := range otherKind.Params {
		kind = withUnionMember(kind, member)
	}
	return kind
}

func (c *Compiler) compileMapGet(b *blockBuilder, mapReg int, keyExpr Expr) (int, error) {
	mapKind := b.getRegisterKind(mapReg)
	keyReg, err := c.compileValueAs(b, keyExpr, mapKind.Params[0])
	if err != nil {
		return 0, fmt.Errorf("%w: map key", err)
	}
	unreachable := b.isNever(mapReg) || b.isNever(keyReg)

	valueKind := mapKind.Params[1]
	resultKind := withUnionMember(valueKind, ir.MakeKindNone())
	resultReg := b.declareRegister(ir.Value{Kind: resultKind})
	hasReg := b.declareRegister(ir.MakeValueBool(false))
	valueReg := b.declareRegister(ir.Value{Kind: valueKind})
	foundLabel := b.newLabel()
	missingLabel := b.newLabel()
	endLabel := b.newLabel()

	b.addInstruction(ir.MakeInstructionMapHas(hasReg, mapReg, keyReg))
	b.addInstruction(ir.MakeInstructionJumpIf(hasReg, foundLabel, missingLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(foundLabel))
	b.addInstruction(ir.MakeInstructionMapGet(mapReg, valueReg, keyReg))
	foundReg, err := b.convertToKind(resultKind, valueReg)
	if err != nil {
		return 0, err
	}
	b.addInstruction(ir.MakeInstructionCopy(resultReg, foundReg))
	b.addInstruction(ir.MakeInstructionJump(endLabel))

	b.addInstruction(ir.MakeInstructionLineLabel(missingLabel))
	noneReg := b.declareRegister(ir.MakeValueNone())
	missingReg, err := b.convertToKind(resultKind, noneReg)
	if err != nil {
		return 0, err
	}
	b.addInstruction(ir.MakeInstructionCopy(resultReg, missingReg))
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	if unreachable {
		b.markNever(resultReg)
	}
	return resultReg, nil
}

func (b *blockBuilder) widenUnion(kind ir.KindInfo, valueReg int) int {
	valueKind := b.getRegisterKind(valueReg)
	widenedReg := b.declareRegister(ir.Value{Kind: kind})
	endLabel := b.newLabel()
	for i, member := range valueKind.Params {
		nextLabel := b.newLabel()
		memberReg := b.declareRegister(ir.Value{Kind: member})
		if i < len(valueKind.Params)-1 {
			memberLabel := b.newLabel()
			conditionReg := b.declareRegister(ir.MakeValueBool(false))
			b.addInstruction(ir.MakeInstructionUnionIs(conditionReg, valueReg, memberReg))
			b.addInstruction(ir.MakeInstructionJumpIf(conditionReg, memberLabel, nextLabel))
			b.addInstruction(ir.MakeInstructionLineLabel(memberLabel))
		}

		b.addInstruction(ir.MakeInstructionUnionGet(valueReg, memberReg))
		b.addInstruction(ir.MakeInstructionUnionSet(widenedReg, memberReg))
		b.addInstruction(ir.MakeInstructionJump(endLabel))
		b.addInstruction(ir.MakeInstructionLineLabel(nextLabel))
	}
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	return widenedReg
}

func (c *Compiler) compileListLiteral(b *blockBuilder, literal ListLiteral) (int, error) {
	if len(literal.Values) == 0 {
		return 0, shared.ErrEmptyLiteralNoType
	}

	regNums, err := c.compileListLiteralValues(b, literal, ir.KindInfo{})
	if err != nil {
		return 0, err
	}

	subKind, err := b.unifyKinds(regNums, shared.ErrListMixedKinds)
	if err != nil {
		return 0, err
	}

	return b.emitList(ir.MakeKindList(subKind), regNums), nil
}

func (c *Compiler) compileTypedListLiteral(b *blockBuilder, literal ListLiteral, kind ir.KindInfo) (int, error) {
	regNums := make([]int, len(literal.Values))
	unreachable := false
	for i, value := range literal.Values {
		var reg int
		var err error
		if unreachable {
			reg, err = c.compileDeadValueAs(b, value, kind.Params[0])
		} else {
			reg, err = c.compileValueAs(b, value, kind.Params[0])
		}
		if err != nil {
			return 0, err
		}
		regNums[i] = reg
		if !unreachable && b.isNever(reg) {
			unreachable = true
		}
	}

	return b.emitList(kind, regNums), nil
}

func (b *blockBuilder) emitList(kind ir.KindInfo, regNums []int) int {
	listReg := b.declareRegister(ir.Value{Kind: kind})
	b.addInstruction(ir.MakeInstructionListNew(listReg))
	unreachable := false
	for _, reg := range regNums {
		if b.isNever(reg) {
			unreachable = true
		}
		b.addInstruction(ir.MakeInstructionListAdd(listReg, reg))
	}
	if unreachable {
		b.markNever(listReg)
		for _, reg := range regNums {
			b.consumeInFlight(reg)
		}
	} else {
		b.transferInFlight(regNums, listReg)
	}

	return listReg
}

func (c *Compiler) compileTupleLiteral(b *blockBuilder, tuple TupleLiteral) (int, error) {
	if len(tuple.Values) == 0 {
		return 0, shared.ErrEmptyTupleLiteral
	}

	regNums := make([]int, len(tuple.Values))
	subKinds := make([]ir.KindInfo, len(tuple.Values))
	unreachable := false
	for i, value := range tuple.Values {
		var reg int
		var err error
		if unreachable {
			reg, err = c.compileDeadExpr(b, value)
		} else {
			reg, err = c.compileExpr(b, value)
		}
		if err != nil {
			return 0, err
		}
		regNums[i] = reg
		subKinds[i] = b.getRegisterKind(reg)
		if !unreachable && b.isNever(reg) {
			unreachable = true
		}
	}

	return b.emitTuple(ir.MakeKindTuple(subKinds), regNums), nil
}

func (c *Compiler) compileTypedTupleLiteral(b *blockBuilder, tuple TupleLiteral, kind ir.KindInfo) (int, error) {
	if len(tuple.Values) != len(kind.Params) {
		return 0, shared.ErrTypeMismatch
	}

	regNums := make([]int, len(tuple.Values))
	unreachable := false
	for i, value := range tuple.Values {
		var reg int
		var err error
		if unreachable {
			reg, err = c.compileDeadValueAs(b, value, kind.Params[i])
		} else {
			reg, err = c.compileValueAs(b, value, kind.Params[i])
		}
		if err != nil {
			return 0, err
		}
		regNums[i] = reg
		if !unreachable && b.isNever(reg) {
			unreachable = true
		}
	}

	return b.emitTuple(kind, regNums), nil
}

func (b *blockBuilder) emitTuple(kind ir.KindInfo, regNums []int) int {
	tupleReg := b.declareRegister(ir.Value{Kind: kind})
	b.addInstruction(ir.MakeInstructionTupleNew(tupleReg))
	unreachable := false
	for i, reg := range regNums {
		if b.isNever(reg) {
			unreachable = true
		}
		indexReg := b.declareRegister(ir.MakeValueNumber(float64(i)))
		b.addInstruction(ir.MakeInstructionTupleSet(tupleReg, indexReg, reg))
	}
	if unreachable {
		b.markNever(tupleReg)
		for _, reg := range regNums {
			b.consumeInFlight(reg)
		}
	} else {
		b.transferInFlight(regNums, tupleReg)
	}

	return tupleReg
}

func (c *Compiler) compileIndex(b *blockBuilder, index Index) (int, error) {
	targetReg, err := c.compileExpr(b, index.Target)
	if err != nil {
		return 0, err
	}

	// A target that never completes has no usable operand kind; reachability checks
	// must not reject the operation, but the index expression is still checked.
	if b.isNever(targetReg) {
		if _, err := c.compileDeadExpr(b, index.Index); err != nil {
			return 0, err
		}
		return b.declareNever(ir.MakeKindNone()), nil
	}

	targetKind := b.getRegisterKind(targetReg)
	if isLinearKind(targetKind) {
		return 0, fmt.Errorf("%w: index", shared.ErrRoutineOperation)
	}

	switch targetKind.KindType {
	case ir.Kind_List, ir.Kind_Error:
		indexReg, err := c.compileExpr(b, index.Index)
		if err != nil {
			return 0, err
		}

		resultKind := elementKind(targetKind)
		if b.isNever(indexReg) {
			return b.declareNever(resultKind), nil
		}
		resultReg := b.declareRegister(ir.Value{Kind: resultKind})
		b.addInstruction(ir.MakeInstructionListGet(targetReg, resultReg, indexReg))
		return resultReg, nil
	case ir.Kind_String:
		indexReg, err := c.compileExpr(b, index.Index)
		if err != nil {
			return 0, err
		}

		if b.isNever(indexReg) {
			return b.declareNever(ir.MakeKindString()), nil
		}
		resultReg := b.declareRegister(ir.MakeValueString(""))
		b.addInstruction(ir.MakeInstructionStrGet(targetReg, resultReg, indexReg))
		return resultReg, nil
	case ir.Kind_Tuple:
		indexReg, err := c.compileExpr(b, index.Index)
		if err != nil {
			return 0, err
		}

		if b.isNever(indexReg) {
			return b.declareNever(ir.MakeKindNone()), nil
		}

		i, err := tupleIndex(targetKind, index.Index)
		if err != nil {
			return 0, err
		}
		indexReg = b.declareRegister(ir.MakeValueNumber(float64(i)))
		resultReg := b.declareRegister(ir.Value{Kind: targetKind.Params[i]})
		b.addInstruction(ir.MakeInstructionTupleGet(targetReg, resultReg, indexReg))
		return resultReg, nil
	case ir.Kind_Map:
		return c.compileMapGet(b, targetReg, index.Index)
	}

	return 0, fmt.Errorf("%w: %T", shared.ErrNotIndexable, index.Target)
}

func (c *Compiler) compileSlice(b *blockBuilder, slice Slice) (int, error) {
	targetReg, err := c.compileExpr(b, slice.Target)
	if err != nil {
		return 0, err
	}

	targetKind := b.getRegisterKind(targetReg)
	targetNever := b.isNever(targetReg)
	if !targetNever {
		if isLinearKind(targetKind) {
			return 0, fmt.Errorf("%w: slice", shared.ErrRoutineOperation)
		}

		if targetKind.KindType != ir.Kind_List && targetKind.KindType != ir.Kind_String {
			return 0, fmt.Errorf("%w: %T", shared.ErrNotSliceable, slice.Target)
		}
	}

	var fromReg int
	if targetNever {
		fromReg, err = c.compileDeadExpr(b, slice.From)
	} else {
		fromReg, err = c.compileExpr(b, slice.From)
	}
	if err != nil {
		return 0, err
	}

	var toReg int
	if targetNever || b.isNever(fromReg) {
		toReg, err = c.compileDeadExpr(b, slice.To)
	} else {
		toReg, err = c.compileExpr(b, slice.To)
	}
	if err != nil {
		return 0, err
	}

	if targetNever {
		if targetKind.KindType == ir.Kind_List || targetKind.KindType == ir.Kind_String {
			return b.declareNever(targetKind), nil
		}
		return b.declareNever(ir.MakeKindNone()), nil
	}

	if !b.isNever(fromReg) && b.getRegisterKind(fromReg).KindType != ir.Kind_Number ||
		!b.isNever(toReg) && b.getRegisterKind(toReg).KindType != ir.Kind_Number {
		return 0, shared.ErrSliceBoundNotNumber
	}

	if b.isNever(fromReg) || b.isNever(toReg) {
		return b.declareNever(targetKind), nil
	}

	resultReg := b.declareRegister(ir.Value{Kind: targetKind})
	b.addInstruction(ir.MakeInstructionCopy(resultReg, targetReg))
	if targetKind.KindType == ir.Kind_String {
		b.addInstruction(ir.MakeInstructionStrSlice(resultReg, fromReg, toReg))
	} else {
		b.addInstruction(ir.MakeInstructionListSlice(resultReg, fromReg, toReg))
	}
	return resultReg, nil
}

func elementKind(kind ir.KindInfo) ir.KindInfo {
	if kind.KindType == ir.Kind_Error || kind.KindType == ir.Kind_String {
		return kind
	}
	return kind.Params[0]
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

func (c *Compiler) compileAssignSet(b *blockBuilder, slot Expr, value Expr) (int, error) {
	slotKind, err := assignableKind(b, slot)
	if err != nil {
		return 0, err
	}

	if isLinearKind(slotKind) {
		return 0, fmt.Errorf("%w: element set", shared.ErrRoutineOperation)
	}

	valueReg, err := c.compileExprFor(b, value, slotKind)
	if err != nil {
		return 0, err
	}

	resultReg, err := c.compileSet(b, slot, valueReg)
	if err != nil {
		return 0, err
	}

	if b.isNever(valueReg) || b.isNever(resultReg) {
		return b.declareNever(b.getRegisterKind(resultReg)), nil
	}

	return resultReg, nil
}

func assignableKind(b *blockBuilder, target Expr) (ir.KindInfo, error) {
	switch t := target.(type) {
	case VariableReturn:
		varInfo, ok := b.lookupVariable(t.Label)
		if _, isModule := b.importedModule(t.Label); !ok && isModule {
			return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrInvalidAssignment, t.Label)
		}
		if !ok {
			return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrVariableNotDefined, t.Label)
		}
		if !varInfo.mutable {
			return ir.KindInfo{}, fmt.Errorf("%w: %s", shared.ErrVariableNotMutable, t.Label)
		}
		return b.variableKind(varInfo), nil
	case Index:
		if isMapLookup(b, t.Target) {
			return ir.KindInfo{}, shared.ErrMapNestedAssignment
		}

		containerKind, err := assignableKind(b, t.Target)
		if err != nil {
			return ir.KindInfo{}, err
		}

		switch containerKind.KindType {
		case ir.Kind_Map:
			return containerKind.Params[1], nil
		case ir.Kind_List:
			return containerKind.Params[0], nil
		case ir.Kind_String:
			return containerKind, nil
		case ir.Kind_Tuple:
			i, err := tupleIndex(containerKind, t.Index)
			if err != nil {
				return ir.KindInfo{}, err
			}
			return containerKind.Params[i], nil
		}

		return ir.KindInfo{}, fmt.Errorf("%w: %T", shared.ErrNotIndexable, t.Target)
	case FieldAccess:
		if isMapLookup(b, t.Target) {
			return ir.KindInfo{}, shared.ErrMapNestedAssignment
		}

		containerKind, err := assignableKind(b, t.Target)
		if err != nil {
			return ir.KindInfo{}, err
		}

		_, fieldKind, err := b.accessField(containerKind, t.Field)
		return fieldKind, err
	}

	return ir.KindInfo{}, fmt.Errorf("%w: %T", shared.ErrInvalidAssignment, target)
}

func isMapLookup(b *blockBuilder, expr Expr) bool {
	index, ok := expr.(Index)
	if !ok {
		return false
	}

	containerKind, err := assignableKind(b, index.Target)
	return err == nil && containerKind.KindType == ir.Kind_Map
}

func (c *Compiler) compileSet(b *blockBuilder, slot Expr, valueReg int) (int, error) {
	var container Expr
	switch t := slot.(type) {
	case Index:
		container = t.Target
	case FieldAccess:
		container = t.Target
	default:
		return 0, fmt.Errorf("%w: %T", shared.ErrInvalidAssignment, slot)
	}

	var containerReg int
	var err error
	if b.isNever(valueReg) {
		containerReg, err = c.compileDeadExpr(b, container)
	} else {
		containerReg, err = c.compileExpr(b, container)
	}
	if err != nil {
		return 0, err
	}
	unreachable := b.isNever(containerReg)

	switch t := slot.(type) {
	case Index:
		var indexUnreachable bool
		indexUnreachable, err = c.compileIndexStore(b, t, containerReg, valueReg)
		unreachable = unreachable || indexUnreachable
	case FieldAccess:
		var fieldUnreachable bool
		fieldUnreachable, err = c.compileFieldStore(b, t, containerReg, valueReg)
		unreachable = unreachable || fieldUnreachable
	}
	if err != nil {
		return 0, err
	}

	if unreachable {
		return b.declareNever(b.getRegisterKind(containerReg)), nil
	}

	switch container.(type) {
	case Index, FieldAccess:
		return c.compileSet(b, container, containerReg)
	}

	if variable, ok := container.(VariableReturn); ok {
		if varInfo, _ := b.lookupVariable(variable.Label); varInfo.depth != 0 {
			b.writeVariable(varInfo, containerReg)
		}
	}

	return containerReg, nil
}

func (c *Compiler) compileIndexStore(b *blockBuilder, slot Index, containerReg int, valueReg int) (bool, error) {
	containerKind := b.getRegisterKind(containerReg)
	unreachable := b.isNever(containerReg) || b.isNever(valueReg)
	switch containerKind.KindType {
	case ir.Kind_Map:
		elementReg, err := b.convertToKind(containerKind.Params[1], valueReg)
		if err != nil {
			return false, shared.ErrRegisterNotMapValueKind
		}

		var keyReg int
		if unreachable {
			keyReg, err = c.compileDeadValueAs(b, slot.Index, containerKind.Params[0])
		} else {
			keyReg, err = c.compileValueAs(b, slot.Index, containerKind.Params[0])
		}
		if err != nil {
			return false, fmt.Errorf("%w: map key", err)
		}

		if unreachable || b.isNever(keyReg) {
			return true, nil
		}
		b.addInstruction(ir.MakeInstructionMapSet(containerReg, keyReg, elementReg))
		return false, nil
	case ir.Kind_List:
		elementReg, err := b.convertToKind(containerKind.Params[0], valueReg)
		if err != nil {
			return false, shared.ErrRegisterNotListKind
		}

		var indexReg int
		if unreachable {
			indexReg, err = c.compileDeadExpr(b, slot.Index)
		} else {
			indexReg, err = c.compileExpr(b, slot.Index)
		}
		if err != nil {
			return false, err
		}

		if unreachable || b.isNever(indexReg) {
			return true, nil
		}
		b.addInstruction(ir.MakeInstructionListSet(containerReg, indexReg, elementReg))
		return false, nil
	case ir.Kind_String:
		elementReg, err := b.convertToKind(containerKind, valueReg)
		if err != nil {
			return false, shared.ErrRegisterNotString
		}

		var indexReg int
		if unreachable {
			indexReg, err = c.compileDeadExpr(b, slot.Index)
		} else {
			indexReg, err = c.compileExpr(b, slot.Index)
		}
		if err != nil {
			return false, err
		}

		if unreachable || b.isNever(indexReg) {
			return true, nil
		}
		b.addInstruction(ir.MakeInstructionStrSet(containerReg, indexReg, elementReg))
		return false, nil
	case ir.Kind_Tuple:
		i, err := tupleIndex(containerKind, slot.Index)
		if err != nil {
			return false, err
		}

		elementReg, err := b.convertToKind(containerKind.Params[i], valueReg)
		if err != nil {
			return false, fmt.Errorf("%w: index %d", shared.ErrRegisterNotTupleKind, i)
		}

		if unreachable {
			return true, nil
		}
		indexReg := b.declareRegister(ir.MakeValueNumber(float64(i)))
		b.addInstruction(ir.MakeInstructionTupleSet(containerReg, indexReg, elementReg))
		return false, nil
	}

	return false, fmt.Errorf("%w: %T", shared.ErrNotIndexable, slot.Target)
}

func (c *Compiler) compileFieldStore(b *blockBuilder, slot FieldAccess, containerReg int, valueReg int) (bool, error) {
	fieldIndex, fieldKind, err := b.accessField(b.getRegisterKind(containerReg), slot.Field)
	if err != nil {
		return false, err
	}

	fieldReg, err := b.convertToKind(fieldKind, valueReg)
	if err != nil {
		return false, fmt.Errorf("%w: field %s", err, slot.Field)
	}

	if b.isNever(containerReg) || b.isNever(valueReg) {
		return true, nil
	}
	b.addInstruction(ir.MakeInstructionRecordSet(containerReg, fieldIndex, fieldReg))
	return false, nil
}

func (c *Compiler) compileMatchSubject(b *blockBuilder, match Match) (int, ir.KindInfo, error) {
	if match.Subject == nil {
		return -1, ir.KindInfo{}, nil
	}

	subjectReg, err := c.compileExpr(b, match.Subject)
	if err != nil {
		return 0, ir.KindInfo{}, err
	}

	if !b.isNever(subjectReg) && isLinearKind(b.getRegisterKind(subjectReg)) {
		return 0, ir.KindInfo{}, fmt.Errorf("%w: match", shared.ErrRoutineOperation)
	}

	return subjectReg, b.getRegisterKind(subjectReg), nil
}

func (c *Compiler) compileMatchArmEntry(b *blockBuilder, arm MatchArm, subjectReg int, nextLabel int) (never bool, err error) {
	defer func() { err = shared.AtPosition(err, arm.Position) }()

	if arm.Default {
		return false, nil
	}

	condReg, err := c.compileMatchCondition(b, arm, subjectReg)
	if err != nil {
		return false, err
	}

	if b.isNever(condReg) {
		return true, nil
	}

	bodyLabel := b.newLabel()
	b.addInstruction(ir.MakeInstructionJumpIf(condReg, bodyLabel, nextLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(bodyLabel))
	return false, nil
}

func (c *Compiler) compileDeadMatchArmCondition(b *blockBuilder, arm MatchArm) (err error) {
	defer func() { err = shared.AtPosition(err, arm.Position) }()
	b.dead++
	defer func() { b.dead-- }()

	if arm.Default {
		return nil
	}

	if arm.Type != nil {
		_, err := b.resolveType(*arm.Type)
		return err
	}

	if access, ok := arm.Pattern.(FieldAccess); ok {
		if _, _, isEnumCase, err := b.resolveEnumCase(access); err != nil || !isEnumCase {
			return errors.Join(shared.ErrMatchInvalidPattern, err)
		}
	}

	_, err = c.compileExpr(b, arm.Pattern)
	return err
}

func (c *Compiler) compileDeadMatchArmBody(b *blockBuilder, arm MatchArm) (err error) {
	defer func() { err = shared.AtPosition(err, arm.Position) }()
	b.dead++
	defer func() { b.dead-- }()

	if arm.Type == nil {
		_, err := c.compileExpr(b, arm.Body)
		return err
	}

	armKind, err := b.resolveType(*arm.Type)
	if err != nil {
		return err
	}

	bindingReg := b.declareNever(armKind)
	b.pushScope()
	if err := b.declareBinding(arm.Binding, bindingReg); err != nil {
		b.popScope()
		return err
	}
	_, err = c.compileExpr(b, arm.Body)
	if err == nil {
		err = b.checkScopeRoutines()
	}
	b.popScope()
	return err
}

func (c *Compiler) compileDeadMatch(b *blockBuilder, match Match, subjectKind ir.KindInfo) (int, error) {
	routinesBefore := b.snapshotRoutines()
	inFlightBefore := b.snapshotInFlight()
	for _, arm := range match.Arms {
		b.restoreRoutines(routinesBefore)
		b.restoreInFlight(inFlightBefore)
		if err := c.compileDeadMatchArmCondition(b, arm); err != nil {
			b.restoreRoutines(routinesBefore)
			b.restoreInFlight(inFlightBefore)
			return 0, err
		}
		if err := c.compileDeadMatchArmBody(b, arm); err != nil {
			b.restoreRoutines(routinesBefore)
			b.restoreInFlight(inFlightBefore)
			return 0, err
		}
	}
	b.restoreRoutines(routinesBefore)
	b.restoreInFlight(inFlightBefore)

	if err := checkRedundantArms(b, match, subjectKind); err != nil {
		return 0, err
	}
	if !isMatchExhaustive(b, match, subjectKind) {
		return 0, shared.ErrMatchNotExhaustive
	}

	return b.declareNever(subjectKind), nil
}

func (c *Compiler) compileMatch(b *blockBuilder, match Match) (int, error) {
	subjectReg, subjectKind, err := c.compileMatchSubject(b, match)
	if err != nil {
		return 0, err
	}
	if subjectReg != -1 && b.isNever(subjectReg) {
		return c.compileDeadMatch(b, match, subjectKind)
	}

	neverReg := -1
	var armRegs, armLabels []int
	var resultKind ir.KindInfo
	routinesBefore := b.snapshotRoutines()
	inFlightBefore := b.snapshotInFlight()
	routinesAfter := routinesBefore
	inFlightAfter := inFlightBefore
	deadArms := false
	for _, arm := range match.Arms {
		if deadArms {
			if err := c.compileDeadMatchArmCondition(b, arm); err != nil {
				return 0, err
			}
			if err := c.compileDeadMatchArmBody(b, arm); err != nil {
				return 0, err
			}
			continue
		}

		b.restoreRoutines(routinesBefore)
		b.restoreInFlight(inFlightBefore)
		nextLabel := b.newLabel()
		condNever, err := c.compileMatchArmEntry(b, arm, subjectReg, nextLabel)
		if err != nil {
			return 0, err
		}

		if condNever {
			// A guard that never completes stops fallthrough: its body and every later arm are unreachable.
			if err := c.compileDeadMatchArmBody(b, arm); err != nil {
				return 0, err
			}
			neverKind := ir.MakeKindNone()
			if subjectReg != -1 {
				neverKind = subjectKind
			}
			neverReg = b.declareNever(neverKind)
			deadArms = true
			continue
		}

		if b.dead == 0 && (!maps.Equal(b.liveRoutines, routinesBefore) || !maps.Equal(b.inFlightRoutines, inFlightBefore)) {
			return 0, shared.ErrRoutineMaybeWaited
		}

		bodyReg, err := c.compileMatchArmBody(b, arm, subjectReg)
		if err != nil {
			return 0, err
		}

		if b.isNever(bodyReg) {
			neverReg = bodyReg
			b.addInstruction(ir.MakeInstructionLineLabel(nextLabel))
			continue
		}

		if isLinearKind(b.getRegisterKind(bodyReg)) {
			b.consumeInFlight(bodyReg)
		}
		if len(armRegs) == 0 {
			routinesAfter = b.snapshotRoutines()
			inFlightAfter = b.snapshotInFlight()
		} else if b.dead == 0 && (!maps.Equal(b.liveRoutines, routinesAfter) || !maps.Equal(b.inFlightRoutines, inFlightAfter)) {
			return 0, shared.ErrRoutineMaybeWaited
		}

		if len(armRegs) == 0 {
			resultKind = b.getRegisterKind(bodyReg)
		} else {
			resultKind = mergeKinds(resultKind, b.getRegisterKind(bodyReg))
		}

		armLabel := b.newLabel()
		armRegs = append(armRegs, bodyReg)
		armLabels = append(armLabels, armLabel)
		b.addInstruction(ir.MakeInstructionJump(armLabel))
		b.addInstruction(ir.MakeInstructionLineLabel(nextLabel))
	}
	b.addInstruction(ir.MakeInstructionUnreachable())
	if !deadArms || len(armRegs) != 0 {
		b.restoreRoutines(routinesAfter)
		b.restoreInFlight(inFlightAfter)
	}

	resultReg := -1
	if len(armRegs) != 0 {
		resultReg = b.declareRegister(ir.Value{Kind: resultKind})
	}

	endLabel := b.newLabel()
	for i, armReg := range armRegs {
		b.addInstruction(ir.MakeInstructionLineLabel(armLabels[i]))
		convertedReg, err := b.convertToKind(resultKind, armReg)
		if err != nil {
			return 0, err
		}
		b.addInstruction(ir.MakeInstructionCopy(resultReg, convertedReg))
		b.consumeInFlight(convertedReg)
		b.addInstruction(ir.MakeInstructionJump(endLabel))
	}
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))

	if err := checkRedundantArms(b, match, subjectKind); err != nil {
		return 0, err
	}

	if !isMatchExhaustive(b, match, subjectKind) {
		return 0, shared.ErrMatchNotExhaustive
	}

	if resultReg == -1 {
		return neverReg, nil
	}

	b.markInFlight(resultReg)
	return resultReg, nil
}

func (c *Compiler) compileTailMatch(b *blockBuilder, match Match) (ir.KindInfo, int, error) {
	subjectReg, subjectKind, err := c.compileMatchSubject(b, match)
	if err != nil {
		return ir.KindInfo{}, 0, err
	}
	if subjectReg != -1 && b.isNever(subjectReg) {
		if _, err := c.compileDeadMatch(b, match, subjectKind); err != nil {
			return ir.KindInfo{}, 0, err
		}
		return b.block.ResultKind, b.declareNever(b.block.ResultKind), nil
	}

	hasResult := false
	neverReg := -1
	routinesBefore := b.snapshotRoutines()
	inFlightBefore := b.snapshotInFlight()
	deadArms := false
	for _, arm := range match.Arms {
		if deadArms {
			if err := c.compileDeadMatchArmCondition(b, arm); err != nil {
				return ir.KindInfo{}, 0, err
			}
			if err := c.compileDeadMatchArmBody(b, arm); err != nil {
				return ir.KindInfo{}, 0, err
			}
			continue
		}

		b.restoreRoutines(routinesBefore)
		b.restoreInFlight(inFlightBefore)
		nextLabel := b.newLabel()
		condNever, err := c.compileMatchArmEntry(b, arm, subjectReg, nextLabel)
		if err != nil {
			return ir.KindInfo{}, 0, err
		}

		if condNever {
			// A guard that never completes stops fallthrough: its body and every later arm are unreachable.
			if err := c.compileDeadMatchArmBody(b, arm); err != nil {
				return ir.KindInfo{}, 0, err
			}
			neverReg = b.declareNever(b.block.ResultKind)
			deadArms = true
			continue
		}

		if b.dead == 0 && (!maps.Equal(b.liveRoutines, routinesBefore) || !maps.Equal(b.inFlightRoutines, inFlightBefore)) {
			return ir.KindInfo{}, 0, shared.ErrRoutineMaybeWaited
		}

		_, armReg, err := c.compileTailMatchArmBody(b, arm, subjectReg)
		if err != nil {
			return ir.KindInfo{}, 0, err
		}

		if armReg != -1 && b.isNever(armReg) {
			neverReg = armReg
			b.addInstruction(ir.MakeInstructionLineLabel(nextLabel))
			continue
		}

		if err := b.checkNoPendingRoutines(); err != nil {
			return ir.KindInfo{}, 0, err
		}

		hasResult = true
		if armReg != -1 {
			b.addInstruction(ir.MakeInstructionExit(armReg))
		}
		b.addInstruction(ir.MakeInstructionLineLabel(nextLabel))
	}
	b.addInstruction(ir.MakeInstructionUnreachable())
	b.liveRoutines = nil
	b.inFlightRoutines = nil

	if err := checkRedundantArms(b, match, subjectKind); err != nil {
		return ir.KindInfo{}, 0, err
	}

	if !isMatchExhaustive(b, match, subjectKind) {
		return ir.KindInfo{}, 0, shared.ErrMatchNotExhaustive
	}

	if !hasResult {
		return b.block.ResultKind, neverReg, nil
	}

	return b.block.ResultKind, -1, nil
}

func (c *Compiler) compileMatchCondition(b *blockBuilder, arm MatchArm, subjectReg int) (int, error) {
	if arm.Type != nil {
		return c.compileMatchTypeCondition(b, arm, subjectReg)
	}

	if access, ok := arm.Pattern.(FieldAccess); ok && subjectReg != -1 {
		if _, _, isEnumCase, err := b.resolveEnumCase(access); err != nil || !isEnumCase {
			return 0, errors.Join(shared.ErrMatchInvalidPattern, err)
		}
	}

	patternReg, err := c.compileExpr(b, arm.Pattern)
	if err != nil {
		return 0, err
	}

	if subjectReg == -1 {
		if b.isNever(patternReg) {
			return b.declareNever(ir.MakeKindBool()), nil
		}
		if b.getRegisterKind(patternReg).KindType != ir.Kind_Bool {
			return 0, shared.ErrMatchGuardNotBool
		}
		return patternReg, nil
	}

	if b.isNever(patternReg) {
		return b.declareNever(ir.MakeKindBool()), nil
	}

	if !ir.IsSameKind(b.getRegisterKind(subjectReg), b.getRegisterKind(patternReg)) {
		return 0, shared.ErrMatchPatternKind
	}

	condReg := b.declareRegister(ir.MakeValueBool(false))
	b.addInstruction(ir.MakeInstructionEqual(condReg, subjectReg, patternReg))
	return condReg, nil
}

func (c *Compiler) compileMatchTypeCondition(b *blockBuilder, arm MatchArm, subjectReg int) (int, error) {
	armKind, err := b.resolveType(*arm.Type)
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

func (b *blockBuilder) compileMatchArmBinding(arm MatchArm, subjectReg int) (register int, err error) {
	defer func() { err = shared.AtPosition(err, arm.Position) }()

	armKind, err := b.resolveType(*arm.Type)
	if err != nil {
		return 0, err
	}

	bindingReg := subjectReg
	if isUnionMember(b.getRegisterKind(subjectReg), armKind) {
		bindingReg = b.declareRegister(ir.Value{Kind: armKind})
		b.addInstruction(ir.MakeInstructionUnionGet(subjectReg, bindingReg))
	}

	return bindingReg, nil
}

func (c *Compiler) compileMatchArmBody(b *blockBuilder, arm MatchArm, subjectReg int) (int, error) {
	if arm.Type == nil {
		return c.compileExpr(b, arm.Body)
	}

	bindingReg, err := b.compileMatchArmBinding(arm, subjectReg)
	if err != nil {
		return 0, err
	}

	b.pushScope()
	if err := b.declareBinding(arm.Binding, bindingReg); err != nil {
		return 0, err
	}
	bodyReg, err := c.compileExpr(b, arm.Body)
	if err == nil {
		err = b.checkScopeRoutines()
	}
	b.popScope()
	return bodyReg, err
}

func (c *Compiler) compileTailMatchArmBody(b *blockBuilder, arm MatchArm, subjectReg int) (ir.KindInfo, int, error) {
	if arm.Type == nil {
		return c.compileTailExpr(b, arm.Body)
	}

	bindingReg, err := b.compileMatchArmBinding(arm, subjectReg)
	if err != nil {
		return ir.KindInfo{}, 0, err
	}

	b.pushScope()
	if err := b.declareBinding(arm.Binding, bindingReg); err != nil {
		return ir.KindInfo{}, 0, err
	}
	armKind, armReg, err := c.compileTailExpr(b, arm.Body)
	if err == nil {
		err = b.checkScopeRoutines()
	}
	b.popScope()
	return armKind, armReg, err
}

func enumArmCases(b *blockBuilder, match Match) []int {
	var cases []int
	for _, arm := range match.Arms {
		if caseIndex, ok := enumArmCase(b, arm); ok {
			cases = append(cases, caseIndex)
		}
	}
	return cases
}

func enumArmCase(b *blockBuilder, arm MatchArm) (int, bool) {
	access, ok := arm.Pattern.(FieldAccess)
	if !ok {
		return 0, false
	}

	_, caseIndex, isEnumCase, _ := b.resolveEnumCase(access)
	return caseIndex, isEnumCase
}

func checkRedundantArms(b *blockBuilder, match Match, subjectKind ir.KindInfo) error {
	if match.Subject == nil || subjectKind.KindType != ir.Kind_Enum {
		return nil
	}

	var covered []int
	for _, arm := range match.Arms {
		caseIndex, ok := enumArmCase(b, arm)
		if !ok {
			continue
		}

		if slices.Contains(covered, caseIndex) {
			err := fmt.Errorf("%w: %s.%s", shared.ErrMatchRedundantArm, subjectKind.KindName, subjectKind.Params[caseIndex].FieldName)
			return shared.AtPosition(err, arm.Position)
		}
		covered = append(covered, caseIndex)
	}

	lastArm := match.Arms[len(match.Arms)-1]
	if lastArm.Default && len(covered) == len(subjectKind.Params) {
		return shared.AtPosition(fmt.Errorf("%w: _", shared.ErrMatchRedundantArm), lastArm.Position)
	}

	return nil
}

func isMatchExhaustive(b *blockBuilder, match Match, subjectKind ir.KindInfo) bool {
	if match.Subject != nil && subjectKind.KindType == ir.Kind_Enum && len(enumArmCases(b, match)) == len(subjectKind.Params) {
		return true
	}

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
			armKind, _ := b.resolveType(*arm.Type)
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
	listNever := b.isNever(listReg)
	if !listNever {
		if isLinearKind(listKind) {
			return 0, fmt.Errorf("%w: each", shared.ErrRoutineOperation)
		}

		switch listKind.KindType {
		case ir.Kind_List, ir.Kind_Error, ir.Kind_String, ir.Kind_Map:
		default:
			return 0, shared.ErrEachNotIterable
		}
	}

	if listNever {
		indexValue, elementValue := ir.MakeValueNumber(0), ir.MakeValueNone()
		switch listKind.KindType {
		case ir.Kind_List, ir.Kind_Error, ir.Kind_String:
			elementValue = ir.Value{Kind: elementKind(listKind)}
		case ir.Kind_Map:
			indexValue, elementValue = ir.Value{Kind: listKind.Params[0]}, ir.Value{Kind: listKind.Params[1]}
		}
		indexReg := b.declareNever(indexValue.Kind)
		valueReg := b.declareNever(elementValue.Kind)
		ranReg, trueReg := b.declareEachRan()
		lastReg := b.recordEachIteration(ranReg, trueReg, valueReg)
		endLabel := b.newLabel()
		routinesBefore := b.snapshotRoutines()
		inFlightBefore := b.snapshotInFlight()
		b.pushScope()
		if err := b.declareBinding(each.Index, indexReg); err != nil {
			return 0, err
		}
		if err := b.declareBinding(each.Value, valueReg); err != nil {
			return 0, err
		}
		b.deadBody++
		_, err := c.compileEachBody(b, each.Body, endLabel, false)
		b.deadBody--
		if err != nil {
			b.restoreRoutines(routinesBefore)
			b.restoreInFlight(inFlightBefore)
			return 0, err
		}
		b.restoreRoutines(routinesBefore)
		b.restoreInFlight(inFlightBefore)
		b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
		return b.declareNever(b.getRegisterKind(lastReg)), nil
	}

	counterReg := b.declareRegister(ir.MakeValueNumber(0))
	zeroReg := b.declareRegister(ir.MakeValueNumber(0))
	oneReg := b.declareRegister(ir.MakeValueNumber(1))
	lengthReg := b.declareRegister(ir.MakeValueNumber(0))
	conditionReg := b.declareRegister(ir.MakeValueBool(false))
	indexValue, elementValue := ir.MakeValueNumber(0), ir.Value{Kind: elementKind(listKind)}
	if listKind.KindType == ir.Kind_Map {
		indexValue, elementValue = ir.Value{Kind: listKind.Params[0]}, ir.Value{Kind: listKind.Params[1]}
	}
	indexReg := b.declareRegister(indexValue)
	valueReg := b.declareRegister(elementValue)
	ranReg, trueReg := b.declareEachRan()
	loopLabel := b.newLabel()
	bodyLabel := b.newLabel()
	endLabel := b.newLabel()

	b.addInstruction(ir.MakeInstructionCopy(counterReg, zeroReg))
	b.addInstruction(ir.MakeInstructionLineLabel(loopLabel))
	b.addInstruction(ir.MakeInstructionLen(lengthReg, listReg))
	b.addInstruction(ir.MakeInstructionLessThan(conditionReg, counterReg, lengthReg))
	b.addInstruction(ir.MakeInstructionJumpIf(conditionReg, bodyLabel, endLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(bodyLabel))
	switch listKind.KindType {
	case ir.Kind_Map:
		b.addInstruction(ir.MakeInstructionMapKeyAt(listReg, indexReg, counterReg))
		b.addInstruction(ir.MakeInstructionMapValueAt(listReg, valueReg, counterReg))
	case ir.Kind_String:
		b.addInstruction(ir.MakeInstructionCopy(indexReg, counterReg))
		b.addInstruction(ir.MakeInstructionStrGet(listReg, valueReg, counterReg))
	default:
		b.addInstruction(ir.MakeInstructionCopy(indexReg, counterReg))
		b.addInstruction(ir.MakeInstructionListGet(listReg, valueReg, counterReg))
	}

	b.pushScope()
	if err := b.declareBinding(each.Index, indexReg); err != nil {
		return 0, err
	}
	if err := b.declareBinding(each.Value, valueReg); err != nil {
		return 0, err
	}
	bodyReg, err := c.compileEachBody(b, each.Body, endLabel, true)
	if err != nil {
		return 0, err
	}

	lastReg := b.recordEachIteration(ranReg, trueReg, bodyReg)
	b.addInstruction(ir.MakeInstructionAdd(counterReg, counterReg, oneReg))
	b.addInstruction(ir.MakeInstructionJump(loopLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	return b.compileEachResult(ranReg, lastReg)
}

func (b *blockBuilder) declareEachRan() (int, int) {
	ranReg := b.declareRegister(ir.MakeValueBool(false))
	falseReg := b.declareRegister(ir.MakeValueBool(false))
	trueReg := b.declareRegister(ir.MakeValueBool(true))
	b.addInstruction(ir.MakeInstructionCopy(ranReg, falseReg))
	return ranReg, trueReg
}

func (b *blockBuilder) compileBreak() (int, error) {
	if len(b.loopEndLabels) == 0 {
		return 0, shared.ErrBreakOutsideEach
	}

	if err := b.checkBreakRoutines(); err != nil {
		return 0, err
	}

	b.addInstruction(ir.MakeInstructionJump(b.loopEndLabels[len(b.loopEndLabels)-1]))
	return b.declareNever(ir.MakeKindNone()), nil
}

func (b *blockBuilder) recordEachIteration(ranReg int, trueReg int, bodyReg int) int {
	if b.isNever(bodyReg) {
		return bodyReg
	}

	lastReg := b.declareRegister(ir.Value{Kind: b.getRegisterKind(bodyReg)})
	b.addInstruction(ir.MakeInstructionCopy(lastReg, bodyReg))
	b.addInstruction(ir.MakeInstructionCopy(ranReg, trueReg))
	return lastReg
}

func (b *blockBuilder) compileEachResult(ranReg int, lastReg int) (int, error) {
	noneKind := ir.MakeKindNone()
	lastKind := b.getRegisterKind(lastReg)
	if b.isNever(lastReg) || ir.IsSameKind(lastKind, noneKind) {
		return b.declareRegister(ir.MakeValueNone()), nil
	}

	resultKind := withUnionMember(lastKind, noneKind)
	resultReg := b.declareRegister(ir.Value{Kind: resultKind})
	ranLabel := b.newLabel()
	emptyLabel := b.newLabel()
	endLabel := b.newLabel()

	b.addInstruction(ir.MakeInstructionJumpIf(ranReg, ranLabel, emptyLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(ranLabel))
	convertedReg, err := b.convertToKind(resultKind, lastReg)
	if err != nil {
		return 0, err
	}
	b.addInstruction(ir.MakeInstructionCopy(resultReg, convertedReg))
	b.addInstruction(ir.MakeInstructionJump(endLabel))

	b.addInstruction(ir.MakeInstructionLineLabel(emptyLabel))
	noneReg, err := b.convertToKind(resultKind, b.declareRegister(ir.MakeValueNone()))
	if err != nil {
		return 0, err
	}
	b.addInstruction(ir.MakeInstructionCopy(resultReg, noneReg))
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	return resultReg, nil
}

func (c *Compiler) compileEachRange(b *blockBuilder, each EachRange) (int, error) {
	fromReg, err := c.compileExpr(b, each.From)
	if err != nil {
		return 0, err
	}

	// A range that never starts never evaluates its end or its body.
	var toReg int
	if b.isNever(fromReg) {
		toReg, err = c.compileDeadExpr(b, each.To)
	} else {
		toReg, err = c.compileExpr(b, each.To)
	}
	if err != nil {
		return 0, err
	}

	if !b.isNever(fromReg) && b.getRegisterKind(fromReg).KindType != ir.Kind_Number ||
		!b.isNever(toReg) && b.getRegisterKind(toReg).KindType != ir.Kind_Number {
		return 0, shared.ErrEachRangeNotNumber
	}

	if b.isNever(fromReg) || b.isNever(toReg) {
		valueReg := b.declareNever(ir.MakeKindNumber())
		endLabel := b.newLabel()
		routinesBefore := b.snapshotRoutines()
		inFlightBefore := b.snapshotInFlight()
		b.pushScope()
		if err := b.declareBinding(each.Value, valueReg); err != nil {
			return 0, err
		}
		b.deadBody++
		_, err := c.compileEachBody(b, each.Body, endLabel, false)
		b.deadBody--
		if err != nil {
			b.restoreRoutines(routinesBefore)
			b.restoreInFlight(inFlightBefore)
			return 0, err
		}
		b.restoreRoutines(routinesBefore)
		b.restoreInFlight(inFlightBefore)
		b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
		return b.declareNever(ir.MakeKindNone()), nil
	}

	counterReg := b.declareRegister(ir.MakeValueNumber(0))
	oneReg := b.declareRegister(ir.MakeValueNumber(1))
	conditionReg := b.declareRegister(ir.MakeValueBool(false))
	valueReg := b.declareRegister(ir.MakeValueNumber(0))
	ranReg, trueReg := b.declareEachRan()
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
	if err := b.declareBinding(each.Value, valueReg); err != nil {
		return 0, err
	}
	bodyReg, err := c.compileEachBody(b, each.Body, endLabel, true)
	if err != nil {
		return 0, err
	}

	lastReg := b.recordEachIteration(ranReg, trueReg, bodyReg)
	b.addInstruction(ir.MakeInstructionAdd(counterReg, counterReg, oneReg))
	b.addInstruction(ir.MakeInstructionJump(loopLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	return b.compileEachResult(ranReg, lastReg)
}

func (c *Compiler) compileWhile(b *blockBuilder, while While) (int, error) {
	ranReg, trueReg := b.declareEachRan()
	loopLabel := b.newLabel()
	bodyLabel := b.newLabel()
	endLabel := b.newLabel()

	b.addInstruction(ir.MakeInstructionLineLabel(loopLabel))
	conditionReg, err := c.compileWhileCondition(b, while.Condition)
	if err != nil {
		return 0, err
	}

	// A condition that cannot complete makes the whole loop unable to complete, so nothing repeats.
	// The body is still compiled for scope and routine validation, but it has no backedge to preserve routines for,
	// and it never runs, so it must not change the routine ownership seen by surrounding code or owe routines of its own.
	if b.isNever(conditionReg) {
		deadBodyRoutines := b.snapshotRoutines()
		deadBodyInFlight := b.snapshotInFlight()
		b.pushScope()
		b.deadBody++
		_, err := c.compileEachBody(b, while.Body, endLabel, false)
		b.deadBody--
		b.restoreRoutines(deadBodyRoutines)
		b.restoreInFlight(deadBodyInFlight)
		if err != nil {
			return 0, err
		}
		b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
		return b.declareNever(ir.MakeKindNone()), nil
	}

	b.addInstruction(ir.MakeInstructionJumpIf(conditionReg, bodyLabel, endLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(bodyLabel))

	b.pushScope()
	bodyReg, err := c.compileEachBody(b, while.Body, endLabel, true)
	if err != nil {
		return 0, err
	}

	lastReg := b.recordEachIteration(ranReg, trueReg, bodyReg)
	b.addInstruction(ir.MakeInstructionJump(loopLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	return b.compileEachResult(ranReg, lastReg)
}

// compileWhileCondition compiles a condition which runs before every iteration, so it must leave routines as it found them.
// A condition that cannot complete is returned as a never register; it never runs again, so it need not restore routines.
func (c *Compiler) compileWhileCondition(b *blockBuilder, condition Expr) (int, error) {
	liveBefore := b.snapshotRoutines()
	inFlightBefore := b.snapshotInFlight()
	conditionReg, err := c.compileExpr(b, condition)
	if err != nil {
		return 0, err
	}

	if b.isNever(conditionReg) {
		return conditionReg, nil
	}

	conditionKind := b.getRegisterKind(conditionReg)
	if isLinearKind(conditionKind) {
		return 0, fmt.Errorf("%w: while", shared.ErrRoutineOperation)
	}

	if err := b.checkConditionRoutines(liveBefore, inFlightBefore); err != nil {
		return 0, err
	}

	if conditionKind.KindType != ir.Kind_Bool {
		return 0, shared.ErrWhileConditionNotBool
	}

	return conditionReg, nil
}

var operatorSymbols = map[tokenType]string{
	TokenType_Plus:               "+",
	TokenType_Hyphen:             "-",
	TokenType_Asterisk:           "*",
	TokenType_ForwardSlash:       "/",
	TokenType_DoubleForwardSlash: "//",
	TokenType_Percent:            "%",
	TokenType_DoublePercent:      "%%",
	TokenType_Caret:              "^",
	TokenType_DoubleEqual:        "==",
	TokenType_NotEqual:           "!=",
	TokenType_GreaterThan:        ">",
	TokenType_GreaterThanEqual:   ">=",
	TokenType_LessThan:           "<",
	TokenType_LessThanEqual:      "<=",
	TokenType_Concat:             "..",
	TokenType_And:                "and",
	TokenType_Or:                 "or",
	TokenType_Not:                "not",
}

func kindTypeName(kind ir.KindInfo) string {
	switch kind.KindType {
	case ir.Kind_String:
		return "string"
	case ir.Kind_Number:
		return "number"
	case ir.Kind_Bool:
		return "bool"
	case ir.Kind_List:
		return "list"
	case ir.Kind_Tuple:
		return "tuple"
	case ir.Kind_Union:
		return "union"
	case ir.Kind_Record:
		if kind.Module != "" {
			return fmt.Sprintf("record %s (%s)", kind.KindName, kind.Module)
		}
		return "record " + kind.KindName
	case ir.Kind_Function:
		return "function"
	case ir.Kind_Error:
		return "error"
	case ir.Kind_Map:
		return "map"
	case ir.Kind_Enum:
		return "enum"
	case ir.Kind_None:
		return "none"
	case ir.Kind_Routine:
		return "routine"
	default:
		if isKindTypeVar(kind) {
			return kind.KindName
		}
		return "unknown"
	}
}

func operatorKindError(operator tokenType, expected string, kinds ...ir.KindInfo) error {
	kindNames := make([]string, len(kinds))
	for i, kind := range kinds {
		kindNames[i] = kindTypeName(kind)
	}
	return fmt.Errorf("%w: %s got %s, expects %s", shared.ErrOperatorKindMismatch, operatorSymbols[operator], strings.Join(kindNames, " and "), expected)
}

func checkOperatorKinds(operator tokenType, leftKind ir.KindInfo, rightKind ir.KindInfo) error {
	switch operator {
	case TokenType_DoubleEqual, TokenType_NotEqual:
		if !ir.IsSameKind(leftKind, rightKind) {
			return operatorKindError(operator, "matching kinds", leftKind, rightKind)
		}
	case TokenType_Concat:
		if leftKind.KindType != ir.Kind_String || rightKind.KindType != ir.Kind_String {
			return shared.ErrConcatKindMismatch
		}
	default:
		if leftKind.KindType != ir.Kind_Number || rightKind.KindType != ir.Kind_Number {
			return operatorKindError(operator, "number and number", leftKind, rightKind)
		}
	}
	return nil
}

func operationResultKind(operator tokenType, leftKind ir.KindInfo, rightKind ir.KindInfo) ir.KindInfo {
	switch operator {
	case TokenType_Plus, TokenType_Hyphen, TokenType_Asterisk, TokenType_ForwardSlash,
		TokenType_DoubleForwardSlash, TokenType_Percent, TokenType_Caret, TokenType_DoublePercent:
		return ir.MakeKindNumber()
	case TokenType_Concat:
		if leftKind.KindType == ir.Kind_Error || rightKind.KindType == ir.Kind_Error {
			return ir.MakeKindError()
		}
		if leftKind.KindType == ir.Kind_List {
			return leftKind
		}
		if rightKind.KindType == ir.Kind_List {
			return rightKind
		}
		return ir.MakeKindString()
	default:
		return ir.MakeKindBool()
	}
}

func (c *Compiler) compileOperation(b *blockBuilder, operation Operation) (int, error) {
	if operation.OperatorType == TokenType_And || operation.OperatorType == TokenType_Or {
		return c.compileLogicalOperation(b, operation)
	}

	if isListLiteralConcat(operation) {
		return c.compileListLiteralConcat(b, operation, ir.KindInfo{})
	}

	left, err := c.compileExpr(b, operation.Left)
	if err != nil {
		return 0, err
	}
	leftNever := b.isNever(left)

	var right int
	if leftNever {
		right, err = c.compileDeadExpr(b, operation.Right)
	} else {
		right, err = c.compileExpr(b, operation.Right)
	}
	if err != nil {
		return 0, err
	}
	rightNever := b.isNever(right)
	operandNever := leftNever || rightNever

	if leftNever && rightNever {
		return b.declareNever(operationResultKind(operation.OperatorType, b.getRegisterKind(left), b.getRegisterKind(right))), nil
	}

	if leftNever {
		left = b.declareNever(b.getRegisterKind(right))
	}

	if rightNever {
		right = b.declareNever(b.getRegisterKind(left))
	}

	if isLinearKind(b.getRegisterKind(left)) || isLinearKind(b.getRegisterKind(right)) {
		if operation.OperatorType == TokenType_DoubleEqual || operation.OperatorType == TokenType_NotEqual {
			return 0, fmt.Errorf("%w: comparison", shared.ErrRoutineOperation)
		}
	}

	isLeftError := b.getRegisterKind(left).KindType == ir.Kind_Error
	isRightError := b.getRegisterKind(right).KindType == ir.Kind_Error
	if operation.OperatorType == TokenType_Concat && (isLeftError || isRightError) {
		resultReg, err := c.compileErrorConcat(b, left, right)
		if err != nil {
			return 0, err
		}
		if operandNever {
			b.markNever(resultReg)
		}
		return resultReg, nil
	}

	if isLeftError && isRightError {
		switch operation.OperatorType {
		case TokenType_DoubleEqual:
			resultReg := c.compileErrorIs(b, left, right)
			if operandNever {
				b.markNever(resultReg)
			}
			return resultReg, nil
		case TokenType_NotEqual:
			isReg := c.compileErrorIs(b, left, right)
			notReg := b.declareRegister(ir.MakeValueBool(false))
			b.addInstruction(ir.MakeInstructionNot(notReg, isReg))
			if operandNever {
				b.markNever(notReg)
			}
			return notReg, nil
		}
	}

	isListOperand := b.getRegisterKind(left).KindType == ir.Kind_List || b.getRegisterKind(right).KindType == ir.Kind_List
	if operation.OperatorType == TokenType_Concat && isListOperand {
		return c.compileListConcat(b, left, right)
	}

	if err := checkOperatorKinds(operation.OperatorType, b.getRegisterKind(left), b.getRegisterKind(right)); err != nil {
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
	case TokenType_DoubleForwardSlash:
		param1 := b.declareRegister(ir.MakeValueNumber(0))
		instr = ir.MakeInstructionIntegerDivide(param1, left, right)
	case TokenType_Percent:
		param1 := b.declareRegister(ir.MakeValueNumber(0))
		instr = ir.MakeInstructionRemainder(param1, left, right)
	case TokenType_Caret:
		param1 := b.declareRegister(ir.MakeValueNumber(0))
		instr = ir.MakeInstructionPower(param1, left, right)
	case TokenType_DoublePercent:
		param1 := b.declareRegister(ir.MakeValueNumber(0))
		instr = ir.MakeInstructionModulo(param1, left, right)
	case TokenType_Concat:
		param1 := b.declareRegister(ir.MakeValueString(""))
		instr = ir.MakeInstructionConcat(param1, left, right)
	case TokenType_DoubleEqual:
		param1 := b.declareRegister(ir.MakeValueBool(false))
		instr = ir.MakeInstructionEqual(param1, left, right)
	case TokenType_NotEqual:
		param1 := b.declareRegister(ir.MakeValueBool(false))
		instr = ir.MakeInstructionNotEqual(param1, left, right)
	case TokenType_LessThan:
		param1 := b.declareRegister(ir.MakeValueBool(false))
		instr = ir.MakeInstructionLessThan(param1, left, right)
	case TokenType_LessThanEqual:
		param1 := b.declareRegister(ir.MakeValueBool(false))
		instr = ir.MakeInstructionLessThanEqual(param1, left, right)
	case TokenType_GreaterThan:
		param1 := b.declareRegister(ir.MakeValueBool(false))
		instr = ir.MakeInstructionGreaterThan(param1, left, right)
	case TokenType_GreaterThanEqual:
		param1 := b.declareRegister(ir.MakeValueBool(false))
		instr = ir.MakeInstructionGreaterThanEqual(param1, left, right)
	}

	b.addInstruction(instr)
	if operandNever {
		b.markNever(instr.Param1)
	}
	return instr.Param1, nil
}

func (c *Compiler) compileErrorConcat(b *blockBuilder, leftReg int, rightReg int) (int, error) {
	if b.getRegisterKind(leftReg).KindType != ir.Kind_Error {
		return 0, shared.ErrConcatKindMismatch
	}

	switch b.getRegisterKind(rightReg).KindType {
	case ir.Kind_Error, ir.Kind_String:
	default:
		return 0, shared.ErrConcatKindMismatch
	}

	resultReg := b.declareRegister(ir.Value{Kind: ir.MakeKindError()})
	b.addInstruction(ir.MakeInstructionErrorConcat(resultReg, leftReg, rightReg))
	return resultReg, nil
}

func (c *Compiler) compileErrorIs(b *blockBuilder, leftReg int, rightReg int) int {
	resultReg := b.declareRegister(ir.MakeValueBool(false))
	b.addInstruction(ir.MakeInstructionErrorIs(resultReg, leftReg, rightReg))
	return resultReg
}

func isListLiteralConcat(operation Operation) bool {
	_, isLeftListLiteral := operation.Left.(ListLiteral)
	_, isRightListLiteral := operation.Right.(ListLiteral)
	return operation.OperatorType == TokenType_Concat && isLeftListLiteral != isRightListLiteral
}

func listElementKind(kind ir.KindInfo) ir.KindInfo {
	if kind.KindType != ir.Kind_List {
		return ir.KindInfo{}
	}
	return kind.Params[0]
}

func (c *Compiler) compileListLiteralConcat(b *blockBuilder, operation Operation, contextKind ir.KindInfo) (int, error) {
	leftLiteral, isLeftListLiteral := operation.Left.(ListLiteral)
	var literalRegs []int
	var otherReg int
	var elementKind ir.KindInfo
	var err error
	if isLeftListLiteral {
		elementKind = listElementKind(contextKind)
		if literalRegs, err = c.compileListLiteralValues(b, leftLiteral, elementKind); err != nil {
			return 0, err
		}
		if slices.ContainsFunc(literalRegs, b.isNever) {
			otherReg, err = c.compileDeadExpr(b, operation.Right)
		} else {
			otherReg, err = c.compileExpr(b, operation.Right)
		}
		if err != nil {
			return 0, err
		}
	} else {
		if otherReg, err = c.compileExpr(b, operation.Left); err != nil {
			return 0, err
		}
		elementKind = listElementKind(b.getRegisterKind(otherReg))
		if b.isNever(otherReg) {
			var deadRegs []int
			b.dead++
			deadRegs, err = c.compileListLiteralValues(b, operation.Right.(ListLiteral), elementKind)
			b.dead--
			literalRegs = deadRegs
		} else {
			literalRegs, err = c.compileListLiteralValues(b, operation.Right.(ListLiteral), elementKind)
		}
		if err != nil {
			return 0, err
		}
	}

	if b.isNever(otherReg) && elementKind.KindType == ir.Kind_Undefined {
		if len(literalRegs) == 0 {
			return 0, shared.ErrEmptyLiteralNoType
		}
		elementKind, err = b.unifyKinds(literalRegs, shared.ErrListMixedKinds)
		if err != nil {
			return 0, err
		}
	}

	if b.isNever(otherReg) {
		otherReg = b.declareNever(ir.MakeKindList(elementKind))
	}

	listKind := b.getRegisterKind(otherReg)
	if listKind.KindType != ir.Kind_List {
		return 0, shared.ErrConcatKindMismatch
	}

	for i, reg := range literalRegs {
		converted, err := b.convertToKind(listKind.Params[0], reg)
		if err != nil {
			return 0, shared.ErrConcatKindMismatch
		}
		literalRegs[i] = converted
	}

	literalReg := b.emitList(listKind, literalRegs)
	if isLeftListLiteral {
		return c.compileListConcat(b, literalReg, otherReg)
	}
	return c.compileListConcat(b, otherReg, literalReg)
}

func (c *Compiler) compileListLiteralValues(b *blockBuilder, literal ListLiteral, elementKind ir.KindInfo) ([]int, error) {
	regNums := make([]int, len(literal.Values))
	unreachable := false
	for i, value := range literal.Values {
		var reg int
		var err error
		switch {
		case unreachable && elementKind.KindType == ir.Kind_Undefined:
			reg, err = c.compileDeadExpr(b, value)
		case unreachable:
			reg, err = c.compileDeadExprFor(b, value, elementKind)
		case elementKind.KindType == ir.Kind_Undefined:
			reg, err = c.compileExpr(b, value)
		default:
			reg, err = c.compileExprFor(b, value, elementKind)
		}
		if err != nil {
			return nil, err
		}
		regNums[i] = reg
		if !unreachable && b.isNever(reg) {
			unreachable = true
		}
	}

	return regNums, nil
}

func (c *Compiler) compileListConcat(b *blockBuilder, leftReg int, rightReg int) (int, error) {
	listKind := b.getRegisterKind(leftReg)
	if !ir.IsSameKind(listKind, b.getRegisterKind(rightReg)) {
		return 0, shared.ErrConcatKindMismatch
	}

	resultReg := b.declareRegister(ir.Value{Kind: listKind})
	rightCopyReg := b.declareRegister(ir.Value{Kind: listKind})
	counterReg := b.declareRegister(ir.MakeValueNumber(0))
	zeroReg := b.declareRegister(ir.MakeValueNumber(0))
	oneReg := b.declareRegister(ir.MakeValueNumber(1))
	lengthReg := b.declareRegister(ir.MakeValueNumber(0))
	conditionReg := b.declareRegister(ir.MakeValueBool(false))
	valueReg := b.declareRegister(ir.Value{Kind: listKind.Params[0]})
	loopLabel := b.newLabel()
	bodyLabel := b.newLabel()
	endLabel := b.newLabel()

	b.addInstruction(ir.MakeInstructionCopy(resultReg, leftReg))
	b.addInstruction(ir.MakeInstructionCopy(rightCopyReg, rightReg))
	b.addInstruction(ir.MakeInstructionCopy(counterReg, zeroReg))
	b.addInstruction(ir.MakeInstructionLineLabel(loopLabel))
	b.addInstruction(ir.MakeInstructionLen(lengthReg, rightCopyReg))
	b.addInstruction(ir.MakeInstructionLessThan(conditionReg, counterReg, lengthReg))
	b.addInstruction(ir.MakeInstructionJumpIf(conditionReg, bodyLabel, endLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(bodyLabel))
	b.addInstruction(ir.MakeInstructionListGet(rightCopyReg, valueReg, counterReg))
	b.addInstruction(ir.MakeInstructionListAdd(resultReg, valueReg))
	b.addInstruction(ir.MakeInstructionAdd(counterReg, counterReg, oneReg))
	b.addInstruction(ir.MakeInstructionJump(loopLabel))
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	if b.isNever(leftReg) || b.isNever(rightReg) {
		b.markNever(resultReg)
		b.consumeInFlight(leftReg)
		b.consumeInFlight(rightReg)
	} else {
		b.transferInFlight([]int{leftReg, rightReg}, resultReg)
	}
	return resultReg, nil
}

func (c *Compiler) compileLogicalOperation(b *blockBuilder, operation Operation) (int, error) {
	left, err := c.compileExpr(b, operation.Left)
	if err != nil {
		return 0, err
	}
	leftNever := b.isNever(left)

	if leftNever {
		left = b.declareNever(ir.MakeValueBool(false).Kind)
	}

	if b.getRegisterKind(left).KindType != ir.Kind_Bool {
		return 0, operatorKindError(operation.OperatorType, "bool and bool", b.getRegisterKind(left))
	}

	resultReg := b.declareRegister(ir.MakeValueBool(false))
	rightLabel := b.newLabel()
	endLabel := b.newLabel()
	b.addInstruction(ir.MakeInstructionCopy(resultReg, left))
	if operation.OperatorType == TokenType_And {
		b.addInstruction(ir.MakeInstructionJumpIf(left, rightLabel, endLabel))
	} else {
		b.addInstruction(ir.MakeInstructionJumpIf(left, endLabel, rightLabel))
	}
	b.addInstruction(ir.MakeInstructionLineLabel(rightLabel))

	routinesBefore := b.snapshotRoutines()
	inFlightBefore := b.snapshotInFlight()
	var right int
	if leftNever {
		right, err = c.compileDeadExpr(b, operation.Right)
	} else {
		right, err = c.compileExpr(b, operation.Right)
	}
	if err != nil {
		return 0, err
	}

	if b.isNever(right) {
		// The right side never falls through; only the short-circuited path reaches after the operation.
		b.restoreRoutines(routinesBefore)
		b.restoreInFlight(inFlightBefore)
		right = b.declareNever(ir.MakeValueBool(false).Kind)
	} else if b.dead == 0 && (!maps.Equal(b.liveRoutines, routinesBefore) || !maps.Equal(b.inFlightRoutines, inFlightBefore)) {
		return 0, shared.ErrRoutineMaybeWaited
	}

	if b.getRegisterKind(right).KindType != ir.Kind_Bool {
		return 0, operatorKindError(operation.OperatorType, "bool and bool", b.getRegisterKind(left), b.getRegisterKind(right))
	}

	b.addInstruction(ir.MakeInstructionCopy(resultReg, right))
	b.addInstruction(ir.MakeInstructionLineLabel(endLabel))
	if leftNever {
		b.markNever(resultReg)
	}
	return resultReg, nil
}

func (c *Compiler) compileNot(b *blockBuilder, not Not) (int, error) {
	valueReg, err := c.compileExpr(b, not.Value)
	if err != nil {
		return 0, err
	}
	valueNever := b.isNever(valueReg)

	if valueNever {
		valueReg = b.declareNever(ir.MakeValueBool(false).Kind)
	}

	if b.getRegisterKind(valueReg).KindType != ir.Kind_Bool {
		return 0, operatorKindError(TokenType_Not, "bool", b.getRegisterKind(valueReg))
	}

	resultReg := b.declareRegister(ir.MakeValueBool(false))
	b.addInstruction(ir.MakeInstructionNot(resultReg, valueReg))
	if valueNever {
		b.markNever(resultReg)
	}
	return resultReg, nil
}
