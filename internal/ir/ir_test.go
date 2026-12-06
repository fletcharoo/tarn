package ir

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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
							MakeValueNumber(3),
						},
						Instructions: []Instruction{
							MakeInstructionExit(0),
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
							MakeValueNumber(1),
							MakeValueNumber(2),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionAdd(2, 0, 1),
							MakeInstructionExit(2),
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
							MakeValueNumber(5),
							MakeValueNumber(2),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionSubtract(2, 0, 1),
							MakeInstructionExit(2),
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
							MakeValueNumber(5),
							MakeValueNumber(2),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionMultiply(2, 0, 1),
							MakeInstructionExit(2),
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
							MakeValueNumber(5),
							MakeValueNumber(2),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionDivide(2, 0, 1),
							MakeInstructionExit(2),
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
							MakeValueNumber(1),
							MakeValueNumber(2),
							MakeValueNumber(3),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionAdd(3, 0, 1),
							MakeInstructionMultiply(3, 3, 2),
							MakeInstructionExit(3),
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
							MakeValueString("hello"),
							MakeValueString(" "),
							MakeValueString("world"),
							MakeValueString(""),
						},
						Instructions: []Instruction{
							MakeInstructionConcat(3, 0, 1),
							MakeInstructionConcat(3, 3, 2),
							MakeInstructionExit(3),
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
					MakeValueNumber(1),
					MakeValueNumber(2),
					MakeValueNumber(3),
					MakeValueNumber(0),
				},
				Instructions: []Instruction{
					MakeInstructionAdd(3, 3, 0),
					MakeInstructionAdd(3, 3, 1),
					MakeInstructionAdd(3, 3, 2),
					MakeInstructionExit(3),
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
						ResultKind: MakeKindString(),
						Declarations: []Value{
							MakeValueString(""),
						},
						Instructions: []Instruction{
							MakeInstructionExit(0),
						},
					},
				},
			},
		},
		"exit_constant_number": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: MakeKindNumber(),
						Declarations: []Value{
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionExit(0),
						},
					},
				},
			},
		},
		"add": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: MakeKindNumber(),
						Declarations: []Value{
							MakeValueNumber(0),
							MakeValueNumber(0),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionAdd(2, 0, 1),
							MakeInstructionExit(0),
						},
					},
				},
			},
		},
		"subtract": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: MakeKindNumber(),
						Declarations: []Value{
							MakeValueNumber(0),
							MakeValueNumber(0),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionAdd(2, 0, 1),
							MakeInstructionExit(0),
						},
					},
				},
			},
		},
		"multiply": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: MakeKindNumber(),
						Declarations: []Value{
							MakeValueNumber(0),
							MakeValueNumber(0),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionAdd(2, 0, 1),
							MakeInstructionExit(0),
						},
					},
				},
			},
		},
		"divide": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: MakeKindNumber(),
						Declarations: []Value{
							MakeValueNumber(0),
							MakeValueNumber(0),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionAdd(2, 0, 1),
							MakeInstructionExit(0),
						},
					},
				},
			},
		},
		"concat": {
			p: &Program{
				Blocks: []BlockInfo{
					{
						ResultKind: MakeKindString(),
						Declarations: []Value{
							MakeValueString(""),
							MakeValueString(""),
							MakeValueString(""),
						},
						Instructions: []Instruction{
							MakeInstructionConcat(2, 0, 1),
							MakeInstructionExit(0),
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
						ResultKind: MakeKindString(),
						Declarations: []Value{
							MakeValueString(""),
							MakeValueString(""),
							MakeValueString(""),
						},
						Instructions: []Instruction{
							MakeInstructionConcat(2, 0, 1),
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
						ResultKind: MakeKindString(),
						Declarations: []Value{
							MakeValueString(""),
							MakeValueString(""),
							MakeValueString(""),
						},
						Instructions: []Instruction{
							MakeInstructionConcat(2, 0, 1),
							MakeInstructionExit(2),
							MakeInstructionExit(2),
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
						ResultKind: MakeKindString(),
						Declarations: []Value{
							MakeValueString(""),
						},
						Instructions: []Instruction{
							MakeInstructionConcat(2, 0, 1),
							MakeInstructionExit(2),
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
						ResultKind: MakeKindString(),
						Declarations: []Value{
							MakeValueNumber(0),
							MakeValueNumber(0),
							MakeValueNumber(0),
						},
						Instructions: []Instruction{
							MakeInstructionConcat(2, 0, 1),
							MakeInstructionExit(2),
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
						ResultKind: MakeKindNumber(),
						Declarations: []Value{
							MakeValueString(""),
							MakeValueString(""),
							MakeValueString(""),
						},
						Instructions: []Instruction{
							MakeInstructionAdd(2, 0, 1),
							MakeInstructionExit(2),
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
