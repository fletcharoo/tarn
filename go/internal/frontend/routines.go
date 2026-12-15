package frontend

import (
	"fmt"
	"maps"
	"slices"

	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

type routineLoop struct {
	live       map[int]bool
	inFlight   map[int]bool
	scopeDepth int
}

func isLinearKind(kind ir.KindInfo) bool {
	switch kind.KindType {
	case ir.Kind_Routine:
		return true
	case ir.Kind_List, ir.Kind_Map, ir.Kind_Tuple, ir.Kind_Union:
		return slices.ContainsFunc(kind.Params, isLinearKind)
	}
	return false
}

func waitedKind(kind ir.KindInfo) ir.KindInfo {
	switch kind.KindType {
	case ir.Kind_Routine:
		return kind.Params[0]
	case ir.Kind_List, ir.Kind_Map, ir.Kind_Tuple:
		params := make([]ir.KindInfo, len(kind.Params))
		for i, param := range kind.Params {
			params[i] = waitedKind(param)
		}
		return ir.KindInfo{KindType: kind.KindType, Params: params}
	case ir.Kind_Union:
		result := waitedKind(kind.Params[0])
		for _, member := range kind.Params[1:] {
			result = mergeKinds(result, waitedKind(member))
		}
		return result
	}
	return kind
}

func (b *blockBuilder) markRoutineLive(register int) {
	if b.dead > 0 {
		return
	}
	if b.liveRoutines == nil {
		b.liveRoutines = map[int]bool{}
	}
	b.liveRoutines[register] = true
}

func (b *blockBuilder) snapshotRoutines() map[int]bool {
	return maps.Clone(b.liveRoutines)
}

func (b *blockBuilder) restoreRoutines(snapshot map[int]bool) {
	b.liveRoutines = maps.Clone(snapshot)
}

// inFlightRoutines tracks linear values that have left their variable or been freshly created,
// but have not yet reached the operation that consumes ownership (wait, call, spawn, or storage in a variable).
// Early exits and breaks must not drop them.
func (b *blockBuilder) markInFlight(register int) {
	if b.dead > 0 || register < 0 || b.isNever(register) || !isLinearKind(b.getRegisterKind(register)) {
		return
	}
	if b.inFlightRoutines == nil {
		b.inFlightRoutines = map[int]bool{}
	}
	b.inFlightRoutines[register] = true
}

func (b *blockBuilder) consumeInFlight(register int) {
	delete(b.inFlightRoutines, register)
}

func (b *blockBuilder) transferInFlight(from []int, to int) {
	for _, register := range from {
		b.consumeInFlight(register)
	}
	b.markInFlight(to)
}

func (b *blockBuilder) snapshotInFlight() map[int]bool {
	return maps.Clone(b.inFlightRoutines)
}

func (b *blockBuilder) restoreInFlight(snapshot map[int]bool) {
	b.inFlightRoutines = maps.Clone(snapshot)
}

func (b *blockBuilder) checkRoutineUse(label string, v variableInfo) error {
	if b.dead > 0 {
		return nil
	}
	if v.depth != 0 {
		return fmt.Errorf("%w: %s", shared.ErrRoutineCaptured, label)
	}

	if !b.liveRoutines[v.register] {
		return fmt.Errorf("%w: %s", shared.ErrRoutineMoved, label)
	}

	return nil
}

func (b *blockBuilder) moveRoutine(label string, v variableInfo) error {
	if b.dead == 0 {
		if err := b.checkRoutineUse(label, v); err != nil {
			return err
		}
	}

	delete(b.liveRoutines, v.register)
	return nil
}

func (b *blockBuilder) liveRoutineLabels(scope map[string]variableInfo) []string {
	var labels []string
	for label, v := range scope {
		if b.liveRoutines[v.register] {
			labels = append(labels, label)
		}
	}
	slices.Sort(labels)
	return labels
}

// liveRoutineLabelsCreated returns the labels in scope that hold a routine which is live now but was not live before.
func (b *blockBuilder) liveRoutineLabelsCreated(scope map[string]variableInfo, liveBefore map[int]bool) []string {
	var labels []string
	for label, v := range scope {
		if b.liveRoutines[v.register] && !liveBefore[v.register] {
			labels = append(labels, label)
		}
	}
	slices.Sort(labels)
	return labels
}

// checkScopeRoutines reports routines left unwaiting by a scope that completes normally.
// A scope inside a loop body that never runs completes nowhere, so it owes no routine.
func (b *blockBuilder) checkScopeRoutines() error {
	if b.dead > 0 || b.deadBody > 0 {
		return nil
	}
	labels := b.liveRoutineLabels(b.scopes[len(b.scopes)-1])
	if len(labels) != 0 {
		return fmt.Errorf("%w: %s", shared.ErrRoutineNotWaited, labels[0])
	}
	return nil
}

// checkNoPendingRoutines reports a live or in-flight routine at an exit.
// Operands exempted are consumed by the exit itself; a routine-or-error union
// holds no routine on its error branch, so narrowing it does not leak one.
func (b *blockBuilder) checkNoPendingRoutines(exempt ...int) error {
	if b.dead > 0 {
		return nil
	}
	for _, scope := range b.scopes {
		labels := b.liveRoutineLabels(scope)
		if len(labels) != 0 {
			return fmt.Errorf("%w: %s", shared.ErrRoutinePendingAtExit, labels[0])
		}
	}

	for register := range b.inFlightRoutines {
		if !slices.Contains(exempt, register) {
			return shared.ErrRoutinePendingAtExit
		}
	}

	return nil
}

// checkConditionRoutines checks that a loop condition, which runs again on every iteration, leaves routine ownership as it found it.
func (b *blockBuilder) checkConditionRoutines(liveBefore, inFlightBefore map[int]bool) error {
	if b.dead > 0 {
		return nil
	}
	for _, scope := range b.scopes {
		labels := b.liveRoutineLabelsCreated(scope, liveBefore)
		if len(labels) != 0 {
			return fmt.Errorf("%w: %s", shared.ErrRoutineNotWaited, labels[0])
		}
	}

	if !maps.Equal(b.liveRoutines, liveBefore) || !maps.Equal(b.inFlightRoutines, inFlightBefore) {
		return shared.ErrRoutineMovedInLoop
	}

	return nil
}

func (b *blockBuilder) checkBreakRoutines() error {
	if b.dead > 0 || len(b.loopRoutines) == 0 {
		return nil
	}

	loop := b.loopRoutines[len(b.loopRoutines)-1]
	live := b.snapshotRoutines()
	inFlight := b.snapshotInFlight()
	for _, scope := range b.scopes[loop.scopeDepth:] {
		labels := b.liveRoutineLabels(scope)
		if len(labels) != 0 {
			return fmt.Errorf("%w: %s", shared.ErrRoutineNotWaited, labels[0])
		}
	}

	if !maps.Equal(live, loop.live) {
		return shared.ErrRoutineMovedInLoop
	}

	for register := range loop.inFlight {
		if !inFlight[register] {
			return shared.ErrRoutineMovedInLoop
		}
	}
	if !maps.Equal(inFlight, loop.inFlight) {
		return shared.ErrRoutineNotWaited
	}
	return nil
}

func (c *Compiler) compileSpawn(b *blockBuilder, spawn Spawn) (int, error) {
	functionReg, argReg, functionKind, err := c.compileCallParts(b, spawn.Call, ir.KindInfo{})
	if err != nil {
		return 0, err
	}

	resultKind := functionKind.Params[len(functionKind.Params)-1]
	routineKind := ir.MakeKindRoutine(resultKind)
	if b.isNever(functionReg) || (argReg != -1 && b.isNever(argReg)) {
		b.consumeInFlight(argReg)
		return b.declareNever(routineKind), nil
	}
	b.consumeInFlight(argReg)
	routineReg := b.declareRegister(ir.Value{Kind: routineKind})
	b.addInstruction(ir.MakeInstructionSpawn(routineReg, functionReg, argReg))
	b.markInFlight(routineReg)
	return routineReg, nil
}

func (c *Compiler) compileWait(b *blockBuilder, argReg int) (int, error) {
	sourceKind := b.getRegisterKind(argReg)
	if !isLinearKind(sourceKind) {
		return 0, fmt.Errorf("%w: %s", shared.ErrWaitNoRoutine, kindTypeName(sourceKind))
	}

	resultReg := b.declareRegister(ir.Value{Kind: waitedKind(sourceKind)})
	b.addInstruction(ir.MakeInstructionWait(resultReg, argReg))
	b.transferInFlight([]int{argReg}, resultReg)
	return resultReg, nil
}

// compileEachBody compiles a loop body; a body that can return to the condition must leave outer routines as it found them.
func (c *Compiler) compileEachBody(b *blockBuilder, body []Expr, endLabel int, repeats bool) (int, error) {
	loop := routineLoop{live: b.snapshotRoutines(), inFlight: b.snapshotInFlight(), scopeDepth: len(b.scopes) - 1}
	b.loopEndLabels = append(b.loopEndLabels, endLabel)
	b.loopRoutines = append(b.loopRoutines, loop)
	bodyReg, err := c.compileExprs(b, body)
	b.loopEndLabels = b.loopEndLabels[:len(b.loopEndLabels)-1]
	b.loopRoutines = b.loopRoutines[:len(b.loopRoutines)-1]
	if err == nil {
		err = b.checkScopeRoutines()
	}
	if err == nil && b.dead == 0 && !b.isNever(bodyReg) && isLinearKind(b.getRegisterKind(bodyReg)) {
		err = shared.ErrRoutineNotWaited
	}
	b.popScope()
	if err == nil {
		if b.isNever(bodyReg) {
			// The body never returns to the condition; only the condition-false path reaches after the loop.
			b.restoreRoutines(loop.live)
			b.restoreInFlight(loop.inFlight)
		} else if b.dead == 0 && repeats && (!maps.Equal(b.liveRoutines, loop.live) || !maps.Equal(b.inFlightRoutines, loop.inFlight)) {
			err = shared.ErrRoutineMovedInLoop
		}
	}
	return bodyReg, err
}
