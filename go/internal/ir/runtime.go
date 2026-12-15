package ir

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/fletcharoo/tarn/go/internal/shared"
)

var numberFormat = regexp.MustCompile(`^(-?[0-9]+(\.[0-9]+)?|nan|inf|-inf)$`)

type frame struct {
	registers []Value
	parent    *frame
	mu        sync.Mutex
}

func (f *frame) ancestor(depth int) *frame {
	ancestor := f
	for range depth {
		ancestor = ancestor.parent
	}
	return ancestor
}

func (p *Program) Run() any {
	p.concurrent = &atomic.Bool{}
	return p.runBlock(p.Blocks[0], nil, nil)
}

func (p *Program) lockFrame(f *frame) *frame {
	if p.concurrent == nil || !p.concurrent.Load() {
		return nil
	}
	f.mu.Lock()
	return f
}

func unlockFrame(held *frame) *frame {
	if held != nil {
		held.mu.Unlock()
	}
	return nil
}

func isSelfLockingOpcode(op opcode) bool {
	switch op {
	case Opcode_Call, Opcode_Wait, Opcode_OuterGet, Opcode_OuterSet:
		return true
	}
	return false
}

func (p *Program) runBlock(b BlockInfo, arg any, parent *frame) any {
	var held *frame
	defer func() {
		unlockFrame(held)
	}()

blockLoop:
	for {
		if b.IsExtern {
			if b.ExternCall == nil {
				panic(shared.ErrExternNotLinked)
			}
			return b.ExternCall(shared.DeepCopy(arg))
		}

		b.Registers = make([]Value, len(b.Declarations))
		for i := range len(b.Declarations) {
			b.Registers[i] = Value{Kind: b.Declarations[i].Kind, Value: shared.DeepCopy(b.Declarations[i].Value)}
		}

		if b.HasParam {
			b.Registers[0].Value = shared.DeepCopy(arg)
		}

		current := &frame{registers: b.Registers, parent: parent}

		for pc := 0; pc < len(b.Instructions); pc++ {
			instr := b.Instructions[pc]
			if !isSelfLockingOpcode(instr.Type) {
				held = p.lockFrame(current)
			}

			switch instr.Type {
			case Opcode_Exit:
				return b.Registers[instr.Param1].Value
			case Opcode_Add:
				num1 := b.Registers[instr.Param2].Value.(float64)
				num2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = num1 + num2
			case Opcode_Subtract:
				num1 := b.Registers[instr.Param2].Value.(float64)
				num2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = num1 - num2
			case Opcode_Multiply:
				num1 := b.Registers[instr.Param2].Value.(float64)
				num2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = num1 * num2
			case Opcode_Divide:
				num1 := b.Registers[instr.Param2].Value.(float64)
				num2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = num1 / num2
			case Opcode_Remainder:
				num1 := b.Registers[instr.Param2].Value.(float64)
				num2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = math.Mod(num1, num2)
			case Opcode_Modulo:
				num1 := b.Registers[instr.Param2].Value.(float64)
				num2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = flooredModulo(num1, num2)
			case Opcode_IntegerDivide:
				num1 := b.Registers[instr.Param2].Value.(float64)
				num2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = math.Floor(num1 / num2)
			case Opcode_Power:
				num1 := b.Registers[instr.Param2].Value.(float64)
				num2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = power(num1, num2)
			case Opcode_Concat:
				str1 := b.Registers[instr.Param2].Value.(string)
				str2 := b.Registers[instr.Param3].Value.(string)
				b.Registers[instr.Param1].Value = str1 + str2
			case Opcode_Copy:
				value := b.Registers[instr.Param2].Value
				b.Registers[instr.Param1].Value = shared.DeepCopy(value)
			case Opcode_ListNew:
				b.Registers[instr.Param1].Value = ZeroValue(b.Registers[instr.Param1].Kind)
			case Opcode_ListAdd:
				value := b.Registers[instr.Param2].Value
				target := b.Registers[instr.Param1].Value.([]any)
				target = append(target, value)
				b.Registers[instr.Param1].Value = target
			case Opcode_ListSet:
				index := int(b.Registers[instr.Param2].Value.(float64))
				value := b.Registers[instr.Param3].Value
				target := b.Registers[instr.Param1].Value.([]any)
				target[index] = value
				b.Registers[instr.Param1].Value = target
			case Opcode_ListGet:
				index := int(b.Registers[instr.Param3].Value.(float64))
				value := b.Registers[instr.Param1].Value.([]any)[index]
				if b.Registers[instr.Param1].Kind.KindType == Kind_Error {
					value = []any{shared.DeepCopy(value)}
				}
				b.Registers[instr.Param2].Value = value
			case Opcode_StrGet:
				index := int(b.Registers[instr.Param3].Value.(float64))
				source := []rune(b.Registers[instr.Param1].Value.(string))
				b.Registers[instr.Param2].Value = string(source[index])
			case Opcode_StrSet:
				index := int(b.Registers[instr.Param2].Value.(float64))
				value := b.Registers[instr.Param3].Value.(string)
				if utf8.RuneCountInString(value) != 1 {
					panic(shared.ProgramPanic{Message: shared.StrSetNotOneCodePoint})
				}
				target := []rune(b.Registers[instr.Param1].Value.(string))
				target[index] = []rune(value)[0]
				b.Registers[instr.Param1].Value = string(target)
			case Opcode_StrSlice:
				from := int(b.Registers[instr.Param2].Value.(float64))
				to := int(b.Registers[instr.Param3].Value.(float64))
				target := []rune(b.Registers[instr.Param1].Value.(string))
				checkSliceBounds(from, to, len(target))
				b.Registers[instr.Param1].Value = string(target[from : to+1])
			case Opcode_ListDel:
				index := int(b.Registers[instr.Param2].Value.(float64))
				target := b.Registers[instr.Param1].Value.([]any)
				target = slices.Delete(target, index, index+1)
				b.Registers[instr.Param1].Value = target
			case Opcode_ListSlice:
				from := int(b.Registers[instr.Param2].Value.(float64))
				to := int(b.Registers[instr.Param3].Value.(float64))
				target := b.Registers[instr.Param1].Value.([]any)
				checkSliceBounds(from, to, len(target))
				b.Registers[instr.Param1].Value = slices.Clone(target[from : to+1])
			case Opcode_TupleNew:
				b.Registers[instr.Param1].Value = ZeroValue(b.Registers[instr.Param1].Kind)
			case Opcode_TupleSet:
				index := int(b.Registers[instr.Param2].Value.(float64))
				value := b.Registers[instr.Param3].Value
				target := b.Registers[instr.Param1].Value.([]any)
				target[index] = value
				b.Registers[instr.Param1].Value = target
			case Opcode_TupleGet:
				index := int(b.Registers[instr.Param3].Value.(float64))
				value := b.Registers[instr.Param1].Value.([]any)[index]
				b.Registers[instr.Param2].Value = value
			case Opcode_UnionSet:
				union := b.Registers[instr.Param1]
				value := b.Registers[instr.Param2]
				tag := UnionMemberIndex(union.Kind, value.Kind)
				b.Registers[instr.Param1].Value = shared.UnionValue{Tag: tag, Value: shared.DeepCopy(value.Value)}
			case Opcode_UnionGet:
				union := b.Registers[instr.Param1]
				to := b.Registers[instr.Param2]
				unionValue := union.Value.(shared.UnionValue)
				if unionValue.Tag != UnionMemberIndex(union.Kind, to.Kind) {
					panic(shared.ErrUnionWrongMember)
				}
				b.Registers[instr.Param2].Value = shared.DeepCopy(unionValue.Value)
			case Opcode_UnionIs:
				union := b.Registers[instr.Param2]
				witness := b.Registers[instr.Param3]
				unionValue := union.Value.(shared.UnionValue)
				b.Registers[instr.Param1].Value = unionValue.Tag == UnionMemberIndex(union.Kind, witness.Kind)
			case Opcode_RecordNew:
				b.Registers[instr.Param1].Value = ZeroValue(b.Registers[instr.Param1].Kind)
			case Opcode_RecordSet:
				value := b.Registers[instr.Param3].Value
				target := b.Registers[instr.Param1].Value.([]any)
				target[instr.Param2] = shared.DeepCopy(value)
			case Opcode_RecordGet:
				value := b.Registers[instr.Param1].Value.([]any)[instr.Param3]
				b.Registers[instr.Param2].Value = shared.DeepCopy(value)
			case Opcode_Equal:
				v1 := b.Registers[instr.Param2].Value
				v2 := b.Registers[instr.Param3].Value
				b.Registers[instr.Param1].Value = shared.DeepEqual(v1, v2)
			case Opcode_NotEqual:
				v1 := b.Registers[instr.Param2].Value
				v2 := b.Registers[instr.Param3].Value
				b.Registers[instr.Param1].Value = !shared.DeepEqual(v1, v2)
			case Opcode_LessThan:
				v1 := b.Registers[instr.Param2].Value.(float64)
				v2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = v1 < v2
			case Opcode_LessThanEqual:
				v1 := b.Registers[instr.Param2].Value.(float64)
				v2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = v1 <= v2
			case Opcode_GreaterThan:
				v1 := b.Registers[instr.Param2].Value.(float64)
				v2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = v1 > v2
			case Opcode_GreaterThanEqual:
				v1 := b.Registers[instr.Param2].Value.(float64)
				v2 := b.Registers[instr.Param3].Value.(float64)
				b.Registers[instr.Param1].Value = v1 >= v2
			case Opcode_Not:
				v1 := b.Registers[instr.Param2].Value.(bool)
				b.Registers[instr.Param1].Value = !v1
			case Opcode_FunctionNew:
				b.Registers[instr.Param1].Value = FunctionValue{BlockID: instr.Param2, Env: current}
			case Opcode_Call:
				held = p.lockFrame(current)
				function, ok := b.Registers[instr.Param2].Value.(FunctionValue)
				if !ok {
					panic(shared.ErrFunctionNotSet)
				}

				var arg any
				if instr.Param3 != -1 {
					arg = b.Registers[instr.Param3].Value
				}
				held = unlockFrame(held)
				result := p.runBlock(p.Blocks[function.BlockID], arg, function.Env)
				held = p.lockFrame(current)
				b.Registers[instr.Param1].Value = shared.DeepCopy(result)
			case Opcode_TailCall:
				function, ok := b.Registers[instr.Param1].Value.(FunctionValue)
				if !ok {
					panic(shared.ErrFunctionNotSet)
				}

				var nextArg any
				if instr.Param2 != -1 {
					nextArg = b.Registers[instr.Param2].Value
				}
				b = p.Blocks[function.BlockID]
				arg = nextArg
				parent = function.Env
				held = unlockFrame(held)
				continue blockLoop
			case Opcode_Spawn:
				function, ok := b.Registers[instr.Param2].Value.(FunctionValue)
				if !ok {
					panic(shared.ErrFunctionNotSet)
				}

				var arg any
				if instr.Param3 != -1 {
					arg = shared.DeepCopy(b.Registers[instr.Param3].Value)
				}
				routine := &RoutineValue{done: make(chan struct{})}
				b.Registers[instr.Param1].Value = routine
				held = unlockFrame(held)
				p.startRoutine(routine, function, arg)
			case Opcode_Wait:
				held = p.lockFrame(current)
				source := b.Registers[instr.Param2]
				held = unlockFrame(held)
				waited := waitAll(b.Registers[instr.Param1].Kind, source.Kind, source.Value)
				held = p.lockFrame(current)
				b.Registers[instr.Param1].Value = waited
			case Opcode_Unreachable:
				panic(shared.ErrUnreachable)
			case Opcode_ToString:
				source := b.Registers[instr.Param2]
				b.Registers[instr.Param1].Value = formatValue(source.Kind, source.Value, false)
			case Opcode_ToNumber:
				destination := b.Registers[instr.Param1]
				source := b.Registers[instr.Param2].Value.(string)
				b.Registers[instr.Param1].Value = parseNumber(destination.Kind, source, instr.Param3)
			case Opcode_Len:
				switch source := b.Registers[instr.Param2].Value.(type) {
				case string:
					b.Registers[instr.Param1].Value = float64(utf8.RuneCountInString(source))
				case []any:
					b.Registers[instr.Param1].Value = float64(len(source))
				case shared.MapValue:
					b.Registers[instr.Param1].Value = float64(len(source.Keys))
				}
			case Opcode_Panic:
				message := b.Registers[instr.Param1].Value.(string)
				panic(shared.ProgramPanic{Message: message})
			case Opcode_ErrorNew:
				message := b.Registers[instr.Param2].Value.(string)
				b.Registers[instr.Param1].Value = []any{[]any{instr.Param3, message, []any{}}}
			case Opcode_ErrorConcat:
				entries := shared.DeepCopy(b.Registers[instr.Param2].Value).([]any)
				switch right := b.Registers[instr.Param3].Value.(type) {
				case string:
					lastEntry := entries[len(entries)-1].([]any)
					lastEntry[2] = append(lastEntry[2].([]any), right)
				case []any:
					entries = append(entries, shared.DeepCopy(right).([]any)...)
				}
				b.Registers[instr.Param1].Value = entries
			case Opcode_ErrorIs:
				leftEntries := b.Registers[instr.Param2].Value.([]any)
				rightEntries := b.Registers[instr.Param3].Value.([]any)
				b.Registers[instr.Param1].Value = errorsShareID(leftEntries, rightEntries)
			case Opcode_MapNew:
				b.Registers[instr.Param1].Value = shared.NewMapValue()
			case Opcode_MapSet:
				key := b.Registers[instr.Param2].Value
				value := b.Registers[instr.Param3].Value
				target := b.Registers[instr.Param1].Value.(shared.MapValue)
				b.Registers[instr.Param1].Value = shared.MapSet(target, key, value)
			case Opcode_MapHas:
				key := b.Registers[instr.Param3].Value
				_, found := shared.MapFind(b.Registers[instr.Param2].Value.(shared.MapValue), key)
				b.Registers[instr.Param1].Value = found
			case Opcode_MapGet:
				source := b.Registers[instr.Param1].Value.(shared.MapValue)
				index, found := shared.MapFind(source, b.Registers[instr.Param3].Value)
				if !found {
					panic(shared.ProgramPanic{Message: shared.MapKeyNotFound})
				}
				b.Registers[instr.Param2].Value = source.Values[index]
			case Opcode_MapKeyAt:
				index := int(b.Registers[instr.Param3].Value.(float64))
				b.Registers[instr.Param2].Value = b.Registers[instr.Param1].Value.(shared.MapValue).Keys[index]
			case Opcode_MapValueAt:
				index := int(b.Registers[instr.Param3].Value.(float64))
				b.Registers[instr.Param2].Value = b.Registers[instr.Param1].Value.(shared.MapValue).Values[index]
			case Opcode_OuterGet:
				ancestor := current.ancestor(instr.Param2)
				held = p.lockFrame(ancestor)
				value := shared.DeepCopy(ancestor.registers[instr.Param3].Value)
				held = unlockFrame(held)
				held = p.lockFrame(current)
				b.Registers[instr.Param1].Value = value
			case Opcode_OuterSet:
				held = p.lockFrame(current)
				value := shared.DeepCopy(b.Registers[instr.Param3].Value)
				held = unlockFrame(held)
				ancestor := current.ancestor(instr.Param1)
				held = p.lockFrame(ancestor)
				ancestor.registers[instr.Param2].Value = value
			case Opcode_LineLabel:
			case Opcode_Jump:
				pc = b.LineLabels[instr.Param1]
			case Opcode_JumpIf:
				v1 := b.Registers[instr.Param1].Value.(bool)
				if v1 {
					pc = b.LineLabels[instr.Param2]
				} else {
					pc = b.LineLabels[instr.Param3]
				}
			}
			held = unlockFrame(held)
		}

		return nil
	}
}

func (p *Program) startRoutine(routine *RoutineValue, function FunctionValue, arg any) {
	p.concurrent.Store(true)
	go func() {
		defer close(routine.done)
		defer func() {
			routine.panicValue = recover()
		}()
		routine.result = p.runBlock(p.Blocks[function.BlockID], arg, function.Env)
	}()
}

func waitAll(waitedKind, kind KindInfo, value any) any {
	var panics []any
	result := waitValue(waitedKind, kind, value, &panics)
	if len(panics) != 0 {
		panic(panics[0])
	}
	return result
}

func waitValue(waitedKind, kind KindInfo, value any, panics *[]any) any {
	switch kind.KindType {
	case Kind_Routine:
		routine := value.(*RoutineValue)
		<-routine.done
		if routine.panicValue != nil {
			*panics = append(*panics, routine.panicValue)
		}
		return shared.DeepCopy(routine.result)
	case Kind_List:
		items := value.([]any)
		waitedItems := make([]any, len(items))
		for i, item := range items {
			waitedItems[i] = waitValue(waitedKind.Params[0], kind.Params[0], item, panics)
		}
		return waitedItems
	case Kind_Tuple:
		items := value.([]any)
		waitedItems := make([]any, len(items))
		for i, item := range items {
			waitedItems[i] = waitValue(waitedKind.Params[i], kind.Params[i], item, panics)
		}
		return waitedItems
	case Kind_Map:
		waitedMap := shared.DeepCopy(value).(shared.MapValue)
		for i, item := range value.(shared.MapValue).Values {
			waitedMap.Values[i] = waitValue(waitedKind.Params[1], kind.Params[1], item, panics)
		}
		return waitedMap
	case Kind_Union:
		unionValue := value.(shared.UnionValue)
		memberKind := kind.Params[unionValue.Tag]
		if waitedKind.KindType != Kind_Union {
			return waitValue(waitedKind, memberKind, unionValue.Value, panics)
		}

		waitedMemberKind := WaitedKind(memberKind)
		if waitedMemberKind.KindType != Kind_Union {
			tag := unorderedUnionMemberIndex(waitedKind, waitedMemberKind)
			return shared.UnionValue{Tag: tag, Value: waitValue(waitedKind.Params[tag], memberKind, unionValue.Value, panics)}
		}

		innerValue := waitValue(waitedMemberKind, memberKind, unionValue.Value, panics).(shared.UnionValue)
		tag := unorderedUnionMemberIndex(waitedKind, waitedMemberKind.Params[innerValue.Tag])
		return shared.UnionValue{Tag: tag, Value: innerValue.Value}
	}
	return value
}

func formatValue(kind KindInfo, value any, nested bool) string {
	switch kind.KindType {
	case Kind_String:
		if nested {
			return `"` + shared.EscapeString(value.(string)) + `"`
		}
		return value.(string)
	case Kind_Number:
		return formatNumber(value.(float64))
	case Kind_Bool:
		return strconv.FormatBool(value.(bool))
	case Kind_List:
		items := value.([]any)
		parts := make([]string, len(items))
		for i, item := range items {
			parts[i] = formatValue(kind.Params[0], item, true)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case Kind_Tuple:
		items := value.([]any)
		parts := make([]string, len(items))
		for i, item := range items {
			parts[i] = formatValue(kind.Params[i], item, true)
		}
		return "(" + strings.Join(parts, ", ") + ")"
	case Kind_Record:
		fields := value.([]any)
		parts := make([]string, len(fields))
		for i, field := range fields {
			parts[i] = kind.Params[i].FieldName + "=" + formatValue(kind.Params[i], field, true)
		}
		return kind.KindName + "{" + strings.Join(parts, ", ") + "}"
	case Kind_Union:
		union := value.(shared.UnionValue)
		return formatValue(kind.Params[union.Tag], union.Value, nested)
	case Kind_Enum:
		return kind.KindName + "." + kind.Params[value.(int)].FieldName
	case Kind_None:
		return "none"
	case Kind_Function:
		return "function"
	case Kind_Map:
		m := value.(shared.MapValue)
		parts := make([]string, len(m.Keys))
		for i, key := range m.Keys {
			parts[i] = formatValue(kind.Params[0], key, true) + " = " + formatValue(kind.Params[1], m.Values[i], true)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case Kind_Error:
		entries := value.([]any)
		renderedEntries := make([]string, len(entries))
		for i, entry := range entries {
			entryFields := entry.([]any)
			message := entryFields[1].(string)
			entryParts := entryFields[2].([]any)
			if len(entryParts) == 0 {
				renderedEntries[i] = message
				continue
			}
			partStrings := make([]string, len(entryParts))
			for j, part := range entryParts {
				partStrings[j] = part.(string)
			}
			renderedEntries[i] = message + ": " + strings.Join(partStrings, ", ")
		}
		return strings.Join(renderedEntries, "; ")
	}

	return ""
}

func flooredModulo(dividend, divisor float64) float64 {
	remainder := math.Mod(dividend, divisor)
	if remainder != 0 && (remainder < 0) != (divisor < 0) {
		remainder += divisor
	}

	if remainder == 0 {
		return math.Copysign(0, divisor)
	}

	return remainder
}

func parseNumber(resultKind KindInfo, source string, errorID int) shared.UnionValue {
	if numberFormat.MatchString(source) {
		if number, err := strconv.ParseFloat(source, 64); err == nil {
			return shared.UnionValue{Tag: UnionMemberIndex(resultKind, MakeKindNumber()), Value: number}
		}
	}

	invalidNumber := []any{[]any{errorID, shared.InvalidNumberErrorMessage, []any{source}}}
	return shared.UnionValue{Tag: UnionMemberIndex(resultKind, MakeKindError()), Value: invalidNumber}
}

func errorsShareID(leftEntries, rightEntries []any) bool {
	for _, leftEntry := range leftEntries {
		for _, rightEntry := range rightEntries {
			if leftEntry.([]any)[0] == rightEntry.([]any)[0] {
				return true
			}
		}
	}

	return false
}

func formatNumber(number float64) string {
	switch {
	case math.IsNaN(number):
		return "nan"
	case math.IsInf(number, 1):
		return "inf"
	case math.IsInf(number, -1):
		return "-inf"
	}

	return strconv.FormatFloat(number, 'f', -1, 64)
}

func ZeroValue(k KindInfo) any {
	return zeroValue(k, make(map[*KindInfo]bool))
}

func zeroValue(k KindInfo, building map[*KindInfo]bool) any {
	switch k.KindType {
	case Kind_String:
		return ""
	case Kind_Number:
		return float64(0)
	case Kind_Bool:
		return false
	case Kind_List, Kind_Error:
		return make([]any, 0)
	case Kind_Tuple, Kind_Record:
		identity := recordIdentity(k)
		if identity != nil {
			building[identity] = true
			defer delete(building, identity)
		}
		tuple := make([]any, len(k.Params))
		for i, subKind := range k.Params {
			tuple[i] = zeroValue(subKind, building)
		}
		return tuple
	case Kind_Union:
		for i, memberKind := range k.Params {
			if isInhabited(memberKind, building) {
				return shared.UnionValue{Tag: i, Value: zeroValue(memberKind, building)}
			}
		}
		return nil
	case Kind_Map:
		return shared.NewMapValue()
	case Kind_Enum:
		return 0
	case Kind_None:
		return shared.NoneValue{}
	default:
		return nil
	}
}

func IsInhabited(k KindInfo) bool {
	return isInhabited(k, make(map[*KindInfo]bool))
}

func isInhabited(k KindInfo, building map[*KindInfo]bool) bool {
	switch k.KindType {
	case Kind_Tuple, Kind_Record:
		identity := recordIdentity(k)
		if identity != nil {
			if building[identity] {
				return false
			}
			building[identity] = true
			defer delete(building, identity)
		}
		for _, subKind := range k.Params {
			if !isInhabited(subKind, building) {
				return false
			}
		}
		return true
	case Kind_Union:
		for _, memberKind := range k.Params {
			if isInhabited(memberKind, building) {
				return true
			}
		}
		return false
	default:
		return true
	}
}

func checkSliceBounds(from, to, length int) {
	if from < 0 || from > to+1 || to >= length {
		panic(shared.ProgramPanic{Message: shared.SliceOutOfRange})
	}
}
