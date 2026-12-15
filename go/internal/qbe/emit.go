package qbe

import (
	"fmt"
	"math"
	"strings"

	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

type emitter struct {
	code          strings.Builder
	data          strings.Builder
	kinds         []kindEntry
	stringSymbols map[string]string
	tempCount     int
	labelCount    int
	block         ir.BlockInfo
}

func generateIL(program ir.Program) (string, error) {
	e := &emitter{stringSymbols: make(map[string]string)}
	for index, block := range program.Blocks {
		if err := e.emitBlock(index, block); err != nil {
			return "", err
		}
	}
	e.emitEntry()
	e.emitKinds()
	return e.data.String() + "\n" + e.code.String(), nil
}

func (e *emitter) emitEntry() {
	e.code.WriteString("export function l $tarn_entry() {\n@start\n")
	closure := e.call("tarn_closure_new", "l $tarn_block_0", "l 0")
	result := e.call("tarn_call", "l "+closure, "l 0")
	e.line("ret %s", result)
	e.code.WriteString("}\n")
}

func (e *emitter) emitBlock(index int, block ir.BlockInfo) error {
	e.block = block
	fmt.Fprintf(&e.code, "function l $tarn_block_%d(l %%parent, l %%arg) {\n@start\n", index)
	defer e.code.WriteString("}\n\n")

	if block.IsExtern {
		e.emitExternBody(block)
		return nil
	}

	e.line("%%f =l call $tarn_frame_new(l %%parent, l %d)", len(block.Declarations))
	for register, declaration := range block.Declarations {
		e.emitDeclaration(register, declaration)
	}

	if block.HasParam {
		e.store(0, e.call("tarn_copy", e.kindArg(block.ParamKind), "l %arg"))
	}

	terminated := false
	for _, instruction := range block.Instructions {
		if terminated && instruction.Type != ir.Opcode_LineLabel {
			e.labelCount++
			fmt.Fprintf(&e.code, "@dead%d\n", e.labelCount)
		}

		var err error
		terminated, err = e.emitInstruction(instruction)
		if err != nil {
			return err
		}
	}

	return nil
}

func (e *emitter) emitExternBody(block ir.BlockInfo) {
	var args []string
	if block.HasParam {
		args = append(args, "l "+e.call("tarn_copy", e.kindArg(block.ParamKind), "l %arg"))
	}
	e.line("ret %s", e.call("tarn."+block.ExternName, args...))
}

func (e *emitter) emitDeclaration(register int, declaration ir.Value) {
	switch declaration.Kind.KindType {
	case ir.Kind_String:
		value, _ := declaration.Value.(string)
		e.store(register, e.stringSymbol(value))
	case ir.Kind_Number:
		value, _ := declaration.Value.(float64)
		if bits := math.Float64bits(value); bits != 0 {
			e.store(register, fmt.Sprint(int64(bits)))
		}
	case ir.Kind_Bool:
		if value, _ := declaration.Value.(bool); value {
			e.store(register, "1")
		}
	case ir.Kind_Enum:
		if caseIndex, _ := declaration.Value.(int); caseIndex != 0 {
			e.store(register, fmt.Sprint(caseIndex))
		}
	case ir.Kind_None, ir.Kind_Function, ir.Kind_Routine:
	default:
		e.store(register, e.call("tarn_zero", e.kindArg(declaration.Kind)))
	}
}

func (e *emitter) emitInstruction(instruction ir.Instruction) (terminated bool, err error) {
	p1, p2, p3 := instruction.Param1, instruction.Param2, instruction.Param3

	switch instruction.Type {
	case ir.Opcode_Exit:
		e.line("ret %s", e.load(p1))
		return true, nil
	case ir.Opcode_Add, ir.Opcode_Subtract, ir.Opcode_Multiply, ir.Opcode_Divide:
		left, right := e.loadNumber(p2), e.loadNumber(p3)
		result := e.temp()
		e.line("%s =d %s %s, %s", result, numberOperation(instruction), left, right)
		e.storeNumber(p1, result)
	case ir.Opcode_Remainder, ir.Opcode_Modulo, ir.Opcode_IntegerDivide, ir.Opcode_Power:
		e.storeNumber(p1, e.callNumber(numberOperation(instruction), "d "+e.loadNumber(p2), "d "+e.loadNumber(p3)))
	case ir.Opcode_LessThan, ir.Opcode_LessThanEqual, ir.Opcode_GreaterThan, ir.Opcode_GreaterThanEqual:
		e.store(p1, e.compareNumbers(numberOperation(instruction), p2, p3))
	case ir.Opcode_Equal:
		e.store(p1, e.equal(p2, p3))
	case ir.Opcode_NotEqual:
		result := e.temp()
		e.line("%s =l xor %s, 1", result, e.equal(p2, p3))
		e.store(p1, result)
	case ir.Opcode_Not:
		result := e.temp()
		e.line("%s =l xor %s, 1", result, e.load(p2))
		e.store(p1, result)
	case ir.Opcode_Concat:
		e.store(p1, e.call("tarn_concat", "l "+e.load(p2), "l "+e.load(p3)))
	case ir.Opcode_Copy:
		e.store(p1, e.copyValue(e.kind(p2), e.load(p2)))
	case ir.Opcode_ListNew:
		e.store(p1, e.call("tarn_list_new"))
	case ir.Opcode_ListAdd:
		e.store(p1, e.call("tarn_list_add", "l "+e.load(p1), "l "+e.load(p2)))
	case ir.Opcode_ListSet:
		e.callVoid("tarn_list_set", "l "+e.load(p1), "d "+e.loadNumber(p2), "l "+e.load(p3))
	case ir.Opcode_ListGet:
		function := "tarn_list_get"
		if e.kind(p1).KindType == ir.Kind_Error {
			function = "tarn_error_get"
		}
		e.store(p2, e.call(function, "l "+e.load(p1), "d "+e.loadNumber(p3)))
	case ir.Opcode_ListDel:
		e.store(p1, e.call("tarn_list_del", "l "+e.load(p1), "d "+e.loadNumber(p2)))
	case ir.Opcode_ListSlice:
		e.store(p1, e.call("tarn_list_slice", "l "+e.load(p1), "d "+e.loadNumber(p2), "d "+e.loadNumber(p3)))
	case ir.Opcode_StrGet:
		e.store(p2, e.call("tarn_str_get", "l "+e.load(p1), "d "+e.loadNumber(p3)))
	case ir.Opcode_StrSet:
		e.store(p1, e.call("tarn_str_set", "l "+e.load(p1), "d "+e.loadNumber(p2), "l "+e.load(p3)))
	case ir.Opcode_StrSlice:
		e.store(p1, e.call("tarn_str_slice", "l "+e.load(p1), "d "+e.loadNumber(p2), "d "+e.loadNumber(p3)))
	case ir.Opcode_TupleNew, ir.Opcode_RecordNew:
		e.store(p1, e.call("tarn_zero", e.kindArg(e.kind(p1))))
	case ir.Opcode_TupleSet:
		e.callVoid("tarn_tuple_set", "l "+e.load(p1), "d "+e.loadNumber(p2), "l "+e.load(p3))
	case ir.Opcode_TupleGet:
		e.store(p2, e.call("tarn_tuple_get", "l "+e.load(p1), "d "+e.loadNumber(p3)))
	case ir.Opcode_UnionSet:
		tag := ir.UnionMemberIndex(e.kind(p1), e.kind(p2))
		e.store(p1, e.call("tarn_union_new", fmt.Sprintf("l %d", tag), e.kindArg(e.kind(p2)), "l "+e.load(p2)))
	case ir.Opcode_UnionGet:
		tag := ir.UnionMemberIndex(e.kind(p1), e.kind(p2))
		e.store(p2, e.call("tarn_union_get", "l "+e.load(p1), fmt.Sprintf("l %d", tag), e.kindArg(e.kind(p2))))
	case ir.Opcode_UnionIs:
		tag := ir.UnionMemberIndex(e.kind(p2), e.kind(p3))
		e.store(p1, e.call("tarn_union_is", "l "+e.load(p2), fmt.Sprintf("l %d", tag)))
	case ir.Opcode_RecordSet:
		e.callVoid("tarn_record_set", "l "+e.load(p1), fmt.Sprintf("l %d", p2), e.kindArg(e.kind(p3)), "l "+e.load(p3))
	case ir.Opcode_RecordGet:
		e.store(p2, e.call("tarn_record_get", "l "+e.load(p1), fmt.Sprintf("l %d", p3), e.kindArg(e.kind(p2))))
	case ir.Opcode_LineLabel:
		fmt.Fprintf(&e.code, "@L%d\n", p1)
	case ir.Opcode_Jump:
		e.line("jmp @L%d", p1)
		return true, nil
	case ir.Opcode_JumpIf:
		condition := e.temp()
		e.line("%s =w cnel %s, 0", condition, e.load(p1))
		e.line("jnz %s, @L%d, @L%d", condition, p2, p3)
		return true, nil
	case ir.Opcode_FunctionNew:
		e.store(p1, e.call("tarn_closure_new", fmt.Sprintf("l $tarn_block_%d", p2), "l %f"))
	case ir.Opcode_Call:
		result := e.call("tarn_call", "l "+e.load(p2), e.optionalArg(p3))
		e.store(p1, e.copyValue(e.kind(p1), result))
	case ir.Opcode_TailCall:
		e.callVoid("tarn_tail", "l "+e.load(p1), e.optionalArg(p2))
		e.line("ret 0")
		return true, nil
	case ir.Opcode_OuterGet:
		e.store(p1, e.call("tarn_outer_get", "l %f", fmt.Sprintf("l %d", p2), fmt.Sprintf("l %d", p3), e.kindArg(e.kind(p1))))
	case ir.Opcode_OuterSet:
		e.callVoid("tarn_outer_set", "l %f", fmt.Sprintf("l %d", p1), fmt.Sprintf("l %d", p2), e.kindArg(e.kind(p3)), "l "+e.load(p3))
	case ir.Opcode_Unreachable:
		e.callVoid("tarn_unreachable")
		e.line("ret 0")
		return true, nil
	case ir.Opcode_ToString:
		e.store(p1, e.call("tarn_to_str", e.kindArg(e.kind(p2)), "l "+e.load(p2)))
	case ir.Opcode_ToNumber:
		numberTag := ir.UnionMemberIndex(e.kind(p1), ir.MakeKindNumber())
		errorTag := ir.UnionMemberIndex(e.kind(p1), ir.MakeKindError())
		e.store(p1, e.call("tarn_to_num", "l "+e.load(p2), fmt.Sprintf("l %d", numberTag), fmt.Sprintf("l %d", errorTag), fmt.Sprintf("l %d", p3)))
	case ir.Opcode_Len:
		e.emitLen(p1, p2)
	case ir.Opcode_Panic:
		e.callVoid("tarn_panic", "l "+e.load(p1))
		e.line("ret 0")
		return true, nil
	case ir.Opcode_ErrorNew:
		e.store(p1, e.call("tarn_error_new", "l "+e.load(p2), fmt.Sprintf("l %d", p3)))
	case ir.Opcode_ErrorConcat:
		function := "tarn_error_concat_error"
		if e.kind(p3).KindType == ir.Kind_String {
			function = "tarn_error_concat_string"
		}
		e.store(p1, e.call(function, "l "+e.load(p2), "l "+e.load(p3)))
	case ir.Opcode_ErrorIs:
		e.store(p1, e.call("tarn_error_is", "l "+e.load(p2), "l "+e.load(p3)))
	case ir.Opcode_MapNew:
		e.store(p1, e.call("tarn_map_new"))
	case ir.Opcode_MapSet:
		e.callVoid("tarn_map_set", "l "+e.load(p1), e.kindArg(e.kind(p1).Params[0]), "l "+e.load(p2), "l "+e.load(p3))
	case ir.Opcode_MapHas:
		e.store(p1, e.call("tarn_map_has", "l "+e.load(p2), e.kindArg(e.kind(p2).Params[0]), "l "+e.load(p3)))
	case ir.Opcode_MapGet:
		e.store(p2, e.call("tarn_map_get", "l "+e.load(p1), e.kindArg(e.kind(p1).Params[0]), "l "+e.load(p3)))
	case ir.Opcode_MapKeyAt:
		e.store(p2, e.call("tarn_map_key_at", "l "+e.load(p1), "d "+e.loadNumber(p3)))
	case ir.Opcode_MapValueAt:
		e.store(p2, e.call("tarn_map_value_at", "l "+e.load(p1), "d "+e.loadNumber(p3)))
	case ir.Opcode_Spawn:
		arg := "l 0"
		if p3 != -1 {
			arg = "l " + e.copyValue(e.kind(p3), e.load(p3))
		}
		e.store(p1, e.call("tarn_routine_new", "l "+e.load(p2), arg))
	case ir.Opcode_Wait:
		e.store(p1, e.call("tarn_wait", e.kindArg(e.kind(p1)), e.kindArg(e.kind(p2)), "l "+e.load(p2)))
	default:
		return false, fmt.Errorf("%w: %d", shared.ErrUnknownOpcode, instruction.Type)
	}

	return false, nil
}

func numberOperation(instruction ir.Instruction) string {
	switch instruction.Type {
	case ir.Opcode_Add:
		return "add"
	case ir.Opcode_Subtract:
		return "sub"
	case ir.Opcode_Multiply:
		return "mul"
	case ir.Opcode_Divide:
		return "div"
	case ir.Opcode_Remainder:
		return "tarn_rem"
	case ir.Opcode_Modulo:
		return "tarn_mod"
	case ir.Opcode_IntegerDivide:
		return "tarn_idiv"
	case ir.Opcode_Power:
		return "tarn_pow"
	case ir.Opcode_LessThan:
		return "cltd"
	case ir.Opcode_LessThanEqual:
		return "cled"
	case ir.Opcode_GreaterThan:
		return "cgtd"
	}
	return "cged"
}

func (e *emitter) emitLen(destination, source int) {
	sourceKind := e.kind(source)
	switch sourceKind.KindType {
	case ir.Kind_String:
		e.storeNumber(destination, e.callNumber("tarn_str_len", "l "+e.load(source)))
	case ir.Kind_Map:
		e.storeNumber(destination, e.callNumber("tarn_map_len", "l "+e.load(source)))
	case ir.Kind_Tuple, ir.Kind_Record:
		e.store(destination, fmt.Sprint(int64(math.Float64bits(float64(len(sourceKind.Params))))))
	default:
		e.storeNumber(destination, e.callNumber("tarn_list_len", "l "+e.load(source)))
	}
}

func (e *emitter) equal(left, right int) string {
	if e.kind(left).KindType != ir.Kind_Number {
		return e.call("tarn_equal", e.kindArg(e.kind(left)), "l "+e.load(left), "l "+e.load(right))
	}
	return e.compareNumbers("ceqd", left, right)
}

func (e *emitter) compareNumbers(comparison string, left, right int) string {
	leftNumber, rightNumber := e.loadNumber(left), e.loadNumber(right)
	condition := e.temp()
	e.line("%s =w %s %s, %s", condition, comparison, leftNumber, rightNumber)
	result := e.temp()
	e.line("%s =l extuw %s", result, condition)
	return result
}

func (e *emitter) copyValue(kind ir.KindInfo, value string) string {
	return e.call("tarn_copy", e.kindArg(kind), "l "+value)
}

func (e *emitter) optionalArg(register int) string {
	if register == -1 {
		return "l 0"
	}
	return "l " + e.load(register)
}

func (e *emitter) kind(register int) ir.KindInfo {
	return e.block.Declarations[register].Kind
}

func (e *emitter) temp() string {
	e.tempCount++
	return fmt.Sprintf("%%t%d", e.tempCount)
}

func (e *emitter) line(format string, args ...any) {
	e.code.WriteString("\t")
	fmt.Fprintf(&e.code, format, args...)
	e.code.WriteString("\n")
}

func (e *emitter) address(register int) string {
	address := e.temp()
	e.line("%s =l add %%f, %d", address, 8+8*register)
	return address
}

func (e *emitter) load(register int) string {
	address := e.address(register)
	value := e.temp()
	e.line("%s =l loadl %s", value, address)
	return value
}

func (e *emitter) store(register int, value string) {
	address := e.address(register)
	e.line("storel %s, %s", value, address)
}

func (e *emitter) loadNumber(register int) string {
	value := e.load(register)
	number := e.temp()
	e.line("%s =d cast %s", number, value)
	return number
}

func (e *emitter) storeNumber(register int, number string) {
	value := e.temp()
	e.line("%s =l cast %s", value, number)
	e.store(register, value)
}

func (e *emitter) call(function string, args ...string) string {
	result := e.temp()
	e.line("%s =l call $%s(%s)", result, function, strings.Join(args, ", "))
	return result
}

func (e *emitter) callNumber(function string, args ...string) string {
	result := e.temp()
	e.line("%s =d call $%s(%s)", result, function, strings.Join(args, ", "))
	return result
}

func (e *emitter) callVoid(function string, args ...string) {
	e.line("call $%s(%s)", function, strings.Join(args, ", "))
}
