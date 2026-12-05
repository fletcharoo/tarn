package ir

import (
	"errors"
	"fmt"
)

var (
	errNoBlocks                   = errors.New("program has no blocks")
	errExitNotFound               = errors.New("no exit instruction in block")
	errRegisterOutOfBounds        = errors.New("register out of bounds")
	errRegisterNotString          = errors.New("register is not of kind string")
	errRegisterNotNumber          = errors.New("register is not of kind number")
	errRegisterFailConvertString  = errors.New("register failed to convert to string")
	errRegisterFailConvertFloat64 = errors.New("register failed to convert to float64")
)

func (p *Program) Run() (any, error) {
	if len(p.Blocks) == 0 {
		return nil, errNoBlocks
	}

	return p.runBlock(p.Blocks[0])
}

func (p *Program) runBlock(b BlockInfo) (any, error) {
	b.Registers = make([]Value, len(b.Declarations))
	for i := range len(b.Declarations) {
		b.Registers[i] = b.Declarations[i]
	}

	for _, instruction := range b.Instructions {
		switch instruction.Type {
		case Opcode_Exit:
			value, err := b.getRegister(instruction.Param1)
			if err != nil {
				return nil, err
			}
			return value.Value, nil
		case Opcode_Add:
			num1, err := b.getRegisterNumber(instruction.Param2)
			if err != nil {
				return nil, err
			}

			num2, err := b.getRegisterNumber(instruction.Param3)
			if err != nil {
				return nil, err
			}

			if err := b.setRegisterNumber(instruction.Param1, num1+num2); err != nil {
				return nil, err
			}
		case Opcode_Subtract:
			num1, err := b.getRegisterNumber(instruction.Param2)
			if err != nil {
				return nil, err
			}

			num2, err := b.getRegisterNumber(instruction.Param3)
			if err != nil {
				return nil, err
			}

			if err := b.setRegisterNumber(instruction.Param1, num1-num2); err != nil {
				return nil, err
			}
		case Opcode_Multiply:
			num1, err := b.getRegisterNumber(instruction.Param2)
			if err != nil {
				return nil, err
			}

			num2, err := b.getRegisterNumber(instruction.Param3)
			if err != nil {
				return nil, err
			}

			if err := b.setRegisterNumber(instruction.Param1, num1*num2); err != nil {
				return nil, err
			}
		case Opcode_Divide:
			num1, err := b.getRegisterNumber(instruction.Param2)
			if err != nil {
				return nil, err
			}

			num2, err := b.getRegisterNumber(instruction.Param3)
			if err != nil {
				return nil, err
			}

			if err := b.setRegisterNumber(instruction.Param1, num1/num2); err != nil {
				return nil, err
			}
		case Opcode_Concat:
			str1, err := b.getRegisterString(instruction.Param2)
			if err != nil {
				return nil, err
			}

			str2, err := b.getRegisterString(instruction.Param3)
			if err != nil {
				return nil, err
			}

			if err := b.setRegisterString(instruction.Param1, str1+str2); err != nil {
				return nil, err
			}
		}
	}

	return nil, fmt.Errorf("%w: %d", errExitNotFound, b.BlockID)
}

func (b *BlockInfo) getRegister(regNum int) (Value, error) {
	if len(b.Registers) <= regNum {
		return Value{}, fmt.Errorf("%w: %d", errRegisterOutOfBounds, regNum)
	}

	return b.Registers[regNum], nil
}

func (b *BlockInfo) getRegisterString(regNum int) (string, error) {
	value, err := b.getRegister(regNum)
	if err != nil {
		return "", err
	}

	if value.Kind.KindType != Kind_String {
		return "", fmt.Errorf("%w: %d", errRegisterNotString, regNum)
	}

	str, ok := value.Value.(string)
	if !ok {
		return "", fmt.Errorf("%w: %d", errRegisterFailConvertString, regNum)
	}

	return str, nil
}

func (b *BlockInfo) getRegisterNumber(regNum int) (float64, error) {
	value, err := b.getRegister(regNum)
	if err != nil {
		return 0, err
	}

	if value.Kind.KindType != Kind_Number {
		return 0, fmt.Errorf("%w: %d", errRegisterNotNumber, regNum)
	}

	str, ok := value.Value.(float64)
	if !ok {
		return 0, fmt.Errorf("%w: %d", errRegisterFailConvertFloat64, regNum)
	}

	return str, nil
}

func (b *BlockInfo) setRegisterString(regNum int, value string) error {
	if len(b.Registers) <= regNum {
		return fmt.Errorf("%w: %d", errRegisterOutOfBounds, regNum)
	}

	if b.Registers[regNum].Kind.KindType != Kind_String {
		return fmt.Errorf("%w: %d", errRegisterNotString, regNum)
	}

	b.Registers[regNum].Value = value
	return nil
}

func (b *BlockInfo) setRegisterNumber(regNum int, value float64) error {
	if len(b.Registers) <= regNum {
		return fmt.Errorf("%w: %d", errRegisterOutOfBounds, regNum)
	}

	if b.Registers[regNum].Kind.KindType != Kind_Number {
		return fmt.Errorf("%w: %d", errRegisterNotNumber, regNum)
	}

	b.Registers[regNum].Value = value
	return nil
}
