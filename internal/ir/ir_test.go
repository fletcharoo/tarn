package ir

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func makeKindString() KindInfo {
	return KindInfo{
		KindType: Kind_String,
	}
}

func makeKindNumber() KindInfo {
	return KindInfo{
		KindType: Kind_Number,
	}
}

func makeValueString(value string) Value {
	return Value{
		Kind:  makeKindString(),
		Value: value,
	}
}

func makeValueNumber(value float64) Value {
	return Value{
		Kind:  makeKindNumber(),
		Value: value,
	}
}

func makeInstruction(op opcode, param1, param2, param3 int) Instruction {
	return Instruction{
		Type:   op,
		Param1: param1,
		Param2: param2,
		Param3: param3,
	}
}

func makeInstructionExit(param1 int) Instruction {
	return makeInstruction(Opcode_Exit, param1, 0, 0)
}

func makeInstructionAdd(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Add, param1, param2, param3)
}

func makeInstructionSubtract(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Subtract, param1, param2, param3)
}

func makeInstructionMultiply(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Multiply, param1, param2, param3)
}

func makeInstructionDivide(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Divide, param1, param2, param3)
}

func makeInstructionConcat(param1, param2, param3 int) Instruction {
	return makeInstruction(Opcode_Concat, param1, param2, param3)
}

func Test_Run(t *testing.T) {
	testCases := map[string]struct {
		p        *Program
		expected any
	}{
		"exit_constant": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						BlockID: 0,
						Declarations: []Value{
							makeValueNumber(3),
						},
						Instructions: []Instruction{
							makeInstructionExit(0),
						},
					},
				},
			},
			expected: float64(3),
		},
		"add": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						BlockID: 0,
						Declarations: []Value{
							makeValueNumber(1),
							makeValueNumber(2),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionAdd(2, 0, 1),
							makeInstructionExit(2),
						},
					},
				},
			},
			expected: float64(3),
		},
		"subtract": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						BlockID: 0,
						Declarations: []Value{
							makeValueNumber(5),
							makeValueNumber(2),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionSubtract(2, 0, 1),
							makeInstructionExit(2),
						},
					},
				},
			},
			expected: float64(3),
		},
		"multiply": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						BlockID: 0,
						Declarations: []Value{
							makeValueNumber(5),
							makeValueNumber(2),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionMultiply(2, 0, 1),
							makeInstructionExit(2),
						},
					},
				},
			},
			expected: float64(10),
		},
		"divide": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						BlockID: 0,
						Declarations: []Value{
							makeValueNumber(5),
							makeValueNumber(2),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionDivide(2, 0, 1),
							makeInstructionExit(2),
						},
					},
				},
			},
			expected: float64(2.5),
		},
		"multiple_arithmetic": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						BlockID: 0,
						Declarations: []Value{
							makeValueNumber(1),
							makeValueNumber(2),
							makeValueNumber(3),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionAdd(3, 0, 1),
							makeInstructionMultiply(3, 3, 2),
							makeInstructionExit(3),
						},
					},
				},
			},
			expected: float64(9),
		},
		"concatinate": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						BlockID: 0,
						Declarations: []Value{
							makeValueString("hello"),
							makeValueString(" "),
							makeValueString("world"),
							makeValueString(""),
						},
						Instructions: []Instruction{
							makeInstructionConcat(3, 0, 1),
							makeInstructionConcat(3, 3, 2),
							makeInstructionExit(3),
						},
					},
				},
			},
			expected: "hello world",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			actual := tc.p.Run()
			assert.Equal(t, tc.expected, actual)
		})
	}
}

func Test_Run_BlockRegistersReset(t *testing.T) {
	p := &Program{
		Blocks: []BlockInfo{
			{
				BlockID: 0,
				Declarations: []Value{
					makeValueNumber(1),
					makeValueNumber(2),
					makeValueNumber(3),
					makeValueNumber(0),
				},
				Instructions: []Instruction{
					makeInstructionAdd(3, 3, 0),
					makeInstructionAdd(3, 3, 1),
					makeInstructionAdd(3, 3, 2),
					makeInstructionExit(3),
				},
			},
		},
	}
	expected := float64(6)

	actual := p.Run()
	assert.Equal(t, expected, actual)
	actual = p.Run()
	assert.Equal(t, expected, actual)
}

func Test_Validate(t *testing.T) {
	testCases := map[string]struct {
		p *Program
	}{
		"exit_constant_string": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindString(),
						Declarations: []Value{
							makeValueString(""),
						},
						Instructions: []Instruction{
							makeInstructionExit(0),
						},
					},
				},
			},
		},
		"exit_constant_number": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindNumber(),
						Declarations: []Value{
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionExit(0),
						},
					},
				},
			},
		},
		"add": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindNumber(),
						Declarations: []Value{
							makeValueNumber(0),
							makeValueNumber(0),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionAdd(2, 0, 1),
							makeInstructionExit(0),
						},
					},
				},
			},
		},
		"subtract": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindNumber(),
						Declarations: []Value{
							makeValueNumber(0),
							makeValueNumber(0),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionAdd(2, 0, 1),
							makeInstructionExit(0),
						},
					},
				},
			},
		},
		"multiply": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindNumber(),
						Declarations: []Value{
							makeValueNumber(0),
							makeValueNumber(0),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionAdd(2, 0, 1),
							makeInstructionExit(0),
						},
					},
				},
			},
		},
		"divide": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindNumber(),
						Declarations: []Value{
							makeValueNumber(0),
							makeValueNumber(0),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionAdd(2, 0, 1),
							makeInstructionExit(0),
						},
					},
				},
			},
		},
		"concat": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindString(),
						Declarations: []Value{
							makeValueString(""),
							makeValueString(""),
							makeValueString(""),
						},
						Instructions: []Instruction{
							makeInstructionConcat(2, 0, 1),
							makeInstructionExit(0),
						},
					},
				},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			err := tc.p.Validate()
			assert.NoError(t, err)
		})
	}
}

func Test_Validate_Error(t *testing.T) {
	testCases := map[string]struct {
		p        *Program
		expected error
	}{
		"empty": {
			expected: errNoBlocks,
			p:        &Program{},
		},
		"no_exit": {
			expected: errNoExit,
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindString(),
						Declarations: []Value{
							makeValueString(""),
							makeValueString(""),
							makeValueString(""),
						},
						Instructions: []Instruction{
							makeInstructionConcat(2, 0, 1),
						},
					},
				},
			},
		},
		"multiple_exit": {
			expected: errMultipleExitFound,
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindString(),
						Declarations: []Value{
							makeValueString(""),
							makeValueString(""),
							makeValueString(""),
						},
						Instructions: []Instruction{
							makeInstructionConcat(2, 0, 1),
							makeInstructionExit(2),
							makeInstructionExit(2),
						},
					},
				},
			},
		},
		"register_out_of_bounds": {
			expected: errRegisterOutOfBounds,
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindString(),
						Declarations: []Value{
							makeValueString(""),
						},
						Instructions: []Instruction{
							makeInstructionConcat(2, 0, 1),
							makeInstructionExit(2),
						},
					},
				},
			},
		},
		"register_not_string": {
			expected: errRegisterNotString,
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindString(),
						Declarations: []Value{
							makeValueNumber(0),
							makeValueNumber(0),
							makeValueNumber(0),
						},
						Instructions: []Instruction{
							makeInstructionConcat(2, 0, 1),
							makeInstructionExit(2),
						},
					},
				},
			},
		},
		"register_not_number": {
			expected: errRegisterNotNumber,
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: makeKindNumber(),
						Declarations: []Value{
							makeValueString(""),
							makeValueString(""),
							makeValueString(""),
						},
						Instructions: []Instruction{
							makeInstructionAdd(2, 0, 1),
							makeInstructionExit(2),
						},
					},
				},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			err := tc.p.Validate()
			assert.ErrorIs(t, err, tc.expected)
		})
	}
}
