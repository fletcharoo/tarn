package frontend

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

type genericFunction struct {
	label        string
	annotation   TypeAnnotation
	body         BlockDefer
	declaring    *blockBuilder
	view         *blockBuilder
	imports      map[string]*moduleInfo
	module       string
	typeVarNames []string
	instances    []genericInstance
	firstErrorID int
	compiling    int
}

type genericInstance struct {
	bindings []ir.KindInfo
	kind     ir.KindInfo
	blockID  int
}

func (b *blockBuilder) unboundTypeVars(t TypeAnnotation, bindings map[string]ir.KindInfo) []string {
	var names []string
	collectTypeVars(t, func(name string) {
		if _, ok := bindings[name]; ok {
			return
		}
		if _, ok := b.lookupTypeVar(name); ok {
			return
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	})
	return names
}

func collectTypeVars(t TypeAnnotation, found func(string)) {
	if isTypeVar(t.Name) {
		found(t.Name)
	}

	for _, param := range t.Params {
		collectTypeVars(param, found)
	}
	for _, member := range t.Members {
		collectTypeVars(member, found)
	}
	for _, input := range t.Inputs {
		collectTypeVars(input.Type, found)
	}
	for _, output := range t.Outputs {
		collectTypeVars(output, found)
	}
}

func (b *blockBuilder) resolveTypeWith(t TypeAnnotation, typeVars map[string]ir.KindInfo) (ir.KindInfo, error) {
	resolver := &blockBuilder{parent: b, typeVars: typeVars}
	resolver.pushScope()
	return resolver.resolveType(t)
}

func (b *blockBuilder) snapshot() *blockBuilder {
	view := *b
	view.origin = b
	view.scopes = make([]map[string]variableInfo, len(b.scopes))
	for i, scope := range b.scopes {
		view.scopes[i] = maps.Clone(scope)
	}
	view.typeScopes = make([]map[string]typeInfo, len(b.typeScopes))
	for i, scope := range b.typeScopes {
		view.typeScopes[i] = maps.Clone(scope)
	}
	view.hoistedRecords = make([]map[string]ir.KindInfo, len(b.hoistedRecords))
	for i, records := range b.hoistedRecords {
		view.hoistedRecords[i] = maps.Clone(records)
	}
	return &view
}

func (c *Compiler) compileGenericFunctionAssign(b *blockBuilder, assign VariableAssign, typeVarNames []string) (int, error) {
	if _, ok := assign.Value.(ExternFunction); ok {
		return 0, fmt.Errorf("%w: %s", shared.ErrGenericExtern, assign.Label)
	}

	if _, ok := b.lookupVariable(assign.Label); ok || assign.Mutable {
		return 0, fmt.Errorf("%w: %s", shared.ErrGenericFunctionMutable, assign.Label)
	}

	generic := &genericFunction{
		label:        assign.Label,
		annotation:   *assign.Annotation,
		body:         assign.Value.(BlockDefer),
		declaring:    b,
		imports:      c.imports,
		module:       c.currentModule,
		typeVarNames: typeVarNames,
		firstErrorID: c.nextErrorID,
	}

	register := b.declareRegister(ir.MakeValueNone())
	if err := b.declareVariable(assign.Label, variableInfo{register: register, generic: generic}); err != nil {
		return 0, err
	}
	generic.view = b.snapshot()

	if err := c.checkGenericFunction(generic); err != nil {
		return 0, fmt.Errorf("%w: function %s", err, assign.Label)
	}

	return register, nil
}

func (c *Compiler) checkGenericFunction(generic *genericFunction) error {
	opaqueKinds := map[string]ir.KindInfo{}
	for _, name := range generic.typeVarNames {
		opaqueKinds[name] = makeKindTypeVar(name)
	}

	kind, err := generic.view.resolveTypeWith(generic.annotation, opaqueKinds)
	if err != nil {
		return err
	}

	blockCount := len(c.program.Blocks)
	c.checking++
	_, err = c.compileFunctionBlock(generic.view, generic.annotation, kind, generic.body, opaqueKinds)
	c.checking--
	c.program.Blocks = c.program.Blocks[:blockCount]
	return err
}

func (b *blockBuilder) lookupGeneric(target Expr) (*genericFunction, bool) {
	switch t := target.(type) {
	case VariableReturn:
		v, ok := b.lookupVariable(t.Label)
		return v.generic, ok && v.generic != nil
	case FieldAccess:
		moduleLabel, ok := t.Target.(VariableReturn)
		if !ok {
			return nil, false
		}
		if _, isVariable := b.lookupVariable(moduleLabel.Label); isVariable {
			return nil, false
		}
		module, ok := b.importedModule(moduleLabel.Label)
		if !ok || !module.public[t.Field] {
			return nil, false
		}
		v, ok := module.variables[t.Field]
		return v.generic, ok && v.generic != nil
	}
	return nil, false
}

func (c *Compiler) compileGenericCallParts(b *blockBuilder, generic *genericFunction, args []Expr, expectedKind ir.KindInfo) (int, int, ir.KindInfo, error) {
	bindings := map[string]ir.KindInfo{}
	inputs := generic.annotation.Inputs

	var argReg int
	switch {
	case len(inputs) == 0:
		if len(args) != 0 {
			return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: expected 0, got %d", shared.ErrCallArgCount, len(args))
		}
		argReg = -1
	case len(args) == 0:
		return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: expected at least 1, got 0", shared.ErrCallArgCount)
	case len(args) == 1:
		paramAnnotation := inputs[0].Type
		if len(inputs) > 1 {
			paramAnnotation = TypeAnnotation{Name: "tuple", Params: inputTypes(inputs)}
		}

		reg, err := c.compileGenericArg(b, generic, args[0], paramAnnotation, bindings)
		if err != nil {
			return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: call arg", err)
		}
		argReg = reg
	case len(args) == len(inputs):
		argRegs := make([]int, len(args))
		unreachable := false
		for i, arg := range args {
			var reg int
			var err error
			if unreachable {
				b.dead++
				reg, err = c.compileGenericArg(b, generic, arg, inputs[i].Type, bindings)
				b.dead--
			} else {
				reg, err = c.compileGenericArg(b, generic, arg, inputs[i].Type, bindings)
			}
			if err != nil {
				return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: call arg %d", err, i)
			}
			argRegs[i] = reg
			if !unreachable && b.isNever(reg) {
				unreachable = true
			}
		}

		if unreachable {
			for _, reg := range argRegs {
				b.consumeInFlight(reg)
			}
			argReg = b.declareNever(ir.MakeKindNone())
			break
		}

		paramKind, err := generic.view.resolveTypeWith(TypeAnnotation{Name: "tuple", Params: inputTypes(inputs)}, bindings)
		if err != nil {
			return 0, 0, ir.KindInfo{}, err
		}
		argReg = b.emitTuple(paramKind, argRegs)
	default:
		return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: got %d", shared.ErrCallArgCount, len(args))
	}

	// A call with a never argument never runs: nothing to instantiate, and type variables
	// left free by the dead arguments need no binding.
	if argReg != -1 && b.isNever(argReg) {
		functionKind := ir.MakeKindFunction([]ir.KindInfo{deadGenericResultKind(generic, bindings, expectedKind)})
		return b.declareNever(functionKind), argReg, functionKind, nil
	}

	if len(generic.view.unboundTypeVars(generic.annotation, bindings)) != 0 && (expectedKind.KindType != ir.Kind_Undefined || isKindTypeVar(expectedKind)) {
		outputAnnotation := generic.annotation.Outputs[0]
		if len(generic.annotation.Outputs) > 1 {
			outputAnnotation = TypeAnnotation{Name: "tuple", Params: generic.annotation.Outputs}
		}
		if err := unifyTypeVars(outputAnnotation, expectedKind, bindings); err != nil {
			return 0, 0, ir.KindInfo{}, err
		}
	}

	if unbound := generic.view.unboundTypeVars(generic.annotation, bindings); len(unbound) != 0 {
		return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: %s in %s", shared.ErrCannotInferTypeVar, strings.Join(unbound, ", "), generic.label)
	}

	functionKind, err := generic.view.resolveTypeWith(generic.annotation, bindings)
	if err != nil {
		return 0, 0, ir.KindInfo{}, err
	}

	if c.checking > 0 {
		return b.declareRegister(ir.Value{Kind: functionKind}), argReg, functionKind, nil
	}

	instance, err := c.instantiateGeneric(generic, bindings, functionKind)
	if err != nil {
		return 0, 0, ir.KindInfo{}, err
	}

	return b.readGenericInstance(generic, instance), argReg, functionKind, nil
}

func (c *Compiler) bindGenericValue(b *blockBuilder, generic *genericFunction, valueReg int, paramAnnotation TypeAnnotation, bindings map[string]ir.KindInfo) (int, error) {
	if len(generic.view.unboundTypeVars(paramAnnotation, bindings)) == 0 {
		kind, err := generic.view.resolveTypeWith(paramAnnotation, bindings)
		if err != nil {
			return 0, err
		}
		return b.convertToKind(kind, valueReg)
	}

	if b.isNever(valueReg) {
		return valueReg, nil
	}

	if err := unifyTypeVars(paramAnnotation, b.getRegisterKind(valueReg), bindings); err != nil {
		return 0, err
	}

	if unbound := generic.view.unboundTypeVars(paramAnnotation, bindings); len(unbound) != 0 {
		return 0, fmt.Errorf("%w: %s", shared.ErrCannotInferTypeVar, strings.Join(unbound, ", "))
	}

	kind, err := generic.view.resolveTypeWith(paramAnnotation, bindings)
	if err != nil {
		return 0, err
	}
	return b.convertToKind(kind, valueReg)
}

func (c *Compiler) compileGenericMethodCallParts(b *blockBuilder, generic *genericFunction, receiverReg int, args []Expr, expectedKind ir.KindInfo) (int, int, ir.KindInfo, error) {
	bindings := map[string]ir.KindInfo{}
	inputs := generic.annotation.Inputs
	total := len(args) + 1

	var argReg int
	switch {
	case total == 1:
		paramAnnotation := inputs[0].Type
		if len(inputs) > 1 {
			paramAnnotation = TypeAnnotation{Name: "tuple", Params: inputTypes(inputs)}
		}

		reg, err := c.bindGenericValue(b, generic, receiverReg, paramAnnotation, bindings)
		if err != nil {
			return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: call arg", err)
		}
		argReg = reg
	case total == len(inputs):
		argRegs := make([]int, total)
		receiverArg, err := c.bindGenericValue(b, generic, receiverReg, inputs[0].Type, bindings)
		if err != nil {
			return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: call arg", err)
		}
		argRegs[0] = receiverArg
		unreachable := b.isNever(receiverArg)
		for i, arg := range args {
			var reg int
			var err error
			if unreachable {
				b.dead++
				reg, err = c.compileGenericArg(b, generic, arg, inputs[i+1].Type, bindings)
				b.dead--
			} else {
				reg, err = c.compileGenericArg(b, generic, arg, inputs[i+1].Type, bindings)
			}
			if err != nil {
				return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: call arg %d", err, i+1)
			}
			argRegs[i+1] = reg
			if !unreachable && b.isNever(reg) {
				unreachable = true
			}
		}

		if unreachable {
			for _, reg := range argRegs {
				b.consumeInFlight(reg)
			}
			argReg = b.declareNever(ir.MakeKindNone())
			break
		}

		paramKind, err := generic.view.resolveTypeWith(TypeAnnotation{Name: "tuple", Params: inputTypes(inputs)}, bindings)
		if err != nil {
			return 0, 0, ir.KindInfo{}, err
		}
		argReg = b.emitTuple(paramKind, argRegs)
	default:
		return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: got %d", shared.ErrCallArgCount, total)
	}

	if argReg != -1 && b.isNever(argReg) {
		functionKind := ir.MakeKindFunction([]ir.KindInfo{deadGenericResultKind(generic, bindings, expectedKind)})
		return b.declareNever(functionKind), argReg, functionKind, nil
	}

	if len(generic.view.unboundTypeVars(generic.annotation, bindings)) != 0 && (expectedKind.KindType != ir.Kind_Undefined || isKindTypeVar(expectedKind)) {
		outputAnnotation := generic.annotation.Outputs[0]
		if len(generic.annotation.Outputs) > 1 {
			outputAnnotation = TypeAnnotation{Name: "tuple", Params: generic.annotation.Outputs}
		}
		if err := unifyTypeVars(outputAnnotation, expectedKind, bindings); err != nil {
			return 0, 0, ir.KindInfo{}, err
		}
	}

	if unbound := generic.view.unboundTypeVars(generic.annotation, bindings); len(unbound) != 0 {
		return 0, 0, ir.KindInfo{}, fmt.Errorf("%w: %s in %s", shared.ErrCannotInferTypeVar, strings.Join(unbound, ", "), generic.label)
	}

	functionKind, err := generic.view.resolveTypeWith(generic.annotation, bindings)
	if err != nil {
		return 0, 0, ir.KindInfo{}, err
	}

	if c.checking > 0 {
		return b.declareRegister(ir.Value{Kind: functionKind}), argReg, functionKind, nil
	}

	instance, err := c.instantiateGeneric(generic, bindings, functionKind)
	if err != nil {
		return 0, 0, ir.KindInfo{}, err
	}

	return b.readGenericInstance(generic, instance), argReg, functionKind, nil
}

// deadGenericResultKind is the result kind of a generic call that never runs: whatever the
// argument bindings or the expected result kind already settle, else none.
func deadGenericResultKind(generic *genericFunction, bindings map[string]ir.KindInfo, expectedKind ir.KindInfo) ir.KindInfo {
	outputAnnotation := generic.annotation.Outputs[0]
	if len(generic.annotation.Outputs) > 1 {
		outputAnnotation = TypeAnnotation{Name: "tuple", Params: generic.annotation.Outputs}
	}
	if len(generic.view.unboundTypeVars(outputAnnotation, bindings)) == 0 {
		if kind, err := generic.view.resolveTypeWith(outputAnnotation, bindings); err == nil {
			return kind
		}
	}

	if expectedKind.KindType != ir.Kind_Undefined && !isKindTypeVar(expectedKind) {
		return expectedKind
	}

	return ir.MakeKindNone()
}

func inputTypes(inputs []FunctionInput) []TypeAnnotation {
	types := make([]TypeAnnotation, len(inputs))
	for i, input := range inputs {
		types[i] = input.Type
	}
	return types
}

func (c *Compiler) compileGenericArg(b *blockBuilder, generic *genericFunction, arg Expr, paramAnnotation TypeAnnotation, bindings map[string]ir.KindInfo) (register int, err error) {
	defer func() { err = shared.AtPosition(err, arg.SourcePosition()) }()

	if len(generic.view.unboundTypeVars(paramAnnotation, bindings)) == 0 {
		kind, err := generic.view.resolveTypeWith(paramAnnotation, bindings)
		if err != nil {
			return 0, err
		}
		return c.compileValueAs(b, arg, kind)
	}

	argReg, err := c.compileExpr(b, arg)
	if err != nil {
		return 0, err
	}

	// A never argument is only a placeholder: it has no value, so leave its type
	// variables free to be inferred from other arguments or the call context.
	if b.isNever(argReg) {
		return argReg, nil
	}

	if err := unifyTypeVars(paramAnnotation, b.getRegisterKind(argReg), bindings); err != nil {
		return 0, err
	}

	if unbound := generic.view.unboundTypeVars(paramAnnotation, bindings); len(unbound) != 0 {
		return 0, fmt.Errorf("%w: %s", shared.ErrCannotInferTypeVar, strings.Join(unbound, ", "))
	}

	kind, err := generic.view.resolveTypeWith(paramAnnotation, bindings)
	if err != nil {
		return 0, err
	}
	return b.convertToKind(kind, argReg)
}

func unifyTypeVars(t TypeAnnotation, kind ir.KindInfo, bindings map[string]ir.KindInfo) error {
	if isTypeVar(t.Name) {
		bound, ok := bindings[t.Name]
		if !ok {
			if isLinearKind(kind) {
				return fmt.Errorf("%w: %s", shared.ErrRoutineTypeVar, t.Name)
			}
			bindings[t.Name] = kind
			return nil
		}
		if !ir.IsSameKind(bound, kind) {
			return fmt.Errorf("%w: %s is %s, got %s", shared.ErrTypeMismatch, t.Name, kindTypeName(bound), kindTypeName(kind))
		}
		return nil
	}

	if len(t.Members) != 0 || t.Module != "" {
		return nil
	}

	mismatch := fmt.Errorf("%w: expected %s, got %s", shared.ErrTypeMismatch, t, kindTypeName(kind))
	switch t.Name {
	case "list":
		if kind.KindType != ir.Kind_List || len(t.Params) != 1 {
			return mismatch
		}
		return unifyTypeVars(t.Params[0], kind.Params[0], bindings)
	case "map":
		if kind.KindType != ir.Kind_Map || len(t.Params) != 2 {
			return mismatch
		}
		if err := unifyTypeVars(t.Params[0], kind.Params[0], bindings); err != nil {
			return err
		}
		return unifyTypeVars(t.Params[1], kind.Params[1], bindings)
	case "tuple":
		if kind.KindType != ir.Kind_Tuple || len(t.Params) != len(kind.Params) {
			return mismatch
		}
		for i, param := range t.Params {
			if err := unifyTypeVars(param, kind.Params[i], bindings); err != nil {
				return err
			}
		}
		return nil
	case "function":
		if kind.KindType != ir.Kind_Function || (len(t.Inputs) != 0) != (len(kind.Params) == 2) {
			return mismatch
		}
		if len(t.Inputs) != 0 {
			if err := unifyPacked(inputTypes(t.Inputs), kind.Params[0], bindings, mismatch); err != nil {
				return err
			}
		}
		return unifyPacked(t.Outputs, kind.Params[len(kind.Params)-1], bindings, mismatch)
	}

	return nil
}

func unifyPacked(annotations []TypeAnnotation, kind ir.KindInfo, bindings map[string]ir.KindInfo, mismatch error) error {
	if len(annotations) == 1 {
		return unifyTypeVars(annotations[0], kind, bindings)
	}

	if kind.KindType != ir.Kind_Tuple || len(kind.Params) != len(annotations) {
		return mismatch
	}

	for i, annotation := range annotations {
		if err := unifyTypeVars(annotation, kind.Params[i], bindings); err != nil {
			return err
		}
	}
	return nil
}

func (c *Compiler) instantiateGeneric(generic *genericFunction, bindings map[string]ir.KindInfo, functionKind ir.KindInfo) (genericInstance, error) {
	bindingKinds := make([]ir.KindInfo, len(generic.typeVarNames))
	for i, name := range generic.typeVarNames {
		bindingKinds[i] = bindings[name]
	}

	for _, instance := range generic.instances {
		if slices.EqualFunc(instance.bindings, bindingKinds, ir.IsSameKind) {
			return instance, nil
		}
	}

	if generic.compiling > 0 {
		return genericInstance{}, fmt.Errorf("%w: %s", shared.ErrPolymorphicRecursion, generic.label)
	}

	instance := genericInstance{
		bindings: bindingKinds,
		kind:     functionKind,
		blockID:  len(c.program.Blocks),
	}
	generic.instances = append(generic.instances, instance)

	imports, module, nextErrorID := c.imports, c.currentModule, c.nextErrorID
	c.imports, c.currentModule, c.nextErrorID = generic.imports, generic.module, generic.firstErrorID
	generic.compiling++
	_, err := c.compileFunctionBlock(generic.view, generic.annotation, functionKind, generic.body, bindings)
	generic.compiling--
	c.imports, c.currentModule, c.nextErrorID = imports, module, nextErrorID
	if err != nil {
		return genericInstance{}, fmt.Errorf("%w: instantiating %s with %s", err, generic.label, describeBindings(generic.typeVarNames, bindingKinds))
	}

	return instance, nil
}

func describeBindings(names []string, kinds []ir.KindInfo) string {
	parts := make([]string, len(names))
	for i, name := range names {
		parts[i] = name + " = " + kindTypeName(kinds[i])
	}
	return strings.Join(parts, ", ")
}

func (b *blockBuilder) readGenericInstance(generic *genericFunction, instance genericInstance) int {
	declaring := generic.declaring
	functionReg := declaring.declareRegister(ir.Value{Kind: instance.kind})
	declaring.addInstruction(ir.MakeInstructionFunctionNew(functionReg, instance.blockID))

	depth := 0
	for builder := b; builder != declaring && builder.origin != declaring; builder = builder.parent {
		depth++
	}

	if depth == 0 {
		return functionReg
	}

	localReg := b.declareRegister(ir.Value{Kind: instance.kind})
	b.addInstruction(ir.MakeInstructionOuterGet(localReg, depth, functionReg))
	return localReg
}
