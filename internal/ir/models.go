package ir

// Instructions
type opcode int

const (
	Opcode_Undefined opcode = iota
	Opcode_Exit
	Opcode_Add
	Opcode_Subtract
	Opcode_Multiply
	Opcode_Divide
	Opcode_Concat
)

type Instruction struct {
	Type   opcode
	Param1 int
	Param2 int
	Param3 int
}

// Values
type kindType int

const (
	Kind_Undefined kindType = iota
	Kind_String
	Kind_Number
	Kind_Bool
	Kind_List
	Kind_Tuple
	Kind_Record
	Kind_Function
)

type KindInfo struct {
	KindType kindType
	Name     string
	Params   []KindInfo
}

func isSameKind(k1, k2 KindInfo) bool {
	if k1.KindType != k2.KindType {
		return false
	}

	if k1.Name != k2.Name {
		return false
	}

	if len(k1.Params) != len(k2.Params) {
		return false
	}

	for i := range len(k1.Params) {
		if !isSameKind(k1.Params[i], k2.Params[i]) {
			return false
		}
	}

	return true
}

type Value struct {
	Kind  KindInfo
	Value any
}

// Blocks
type BlockInfo struct {
	BlockID      int
	ResultKind   KindInfo
	Instructions []Instruction
	Registers    []Value
	Declarations []Value
}

// Program
type Program struct {
	Blocks []BlockInfo
}
