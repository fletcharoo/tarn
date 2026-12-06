package ir

func (p *Program) Run() any {
	return p.runBlock(p.Blocks[0])
}

func (p *Program) runBlock(b BlockInfo) any {
	b.Registers = make([]Value, len(b.Declarations))
	for i := range len(b.Declarations) {
		b.Registers[i] = b.Declarations[i]
	}

	for _, instr := range b.Instructions {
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
		case Opcode_Concat:
			str1 := b.Registers[instr.Param2].Value.(string)
			str2 := b.Registers[instr.Param3].Value.(string)
			b.Registers[instr.Param1].Value = str1 + str2
		case Opcode_Copy:
			value := b.Registers[instr.Param2].Value
			b.Registers[instr.Param1].Value = value
		}
	}

	return nil
}
