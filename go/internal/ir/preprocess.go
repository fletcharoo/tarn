package ir

func (p *Program) Preprocess() {
	for i := range p.Blocks {
		fillLineNumbers(&p.Blocks[i])
	}
}

func fillLineNumbers(b *BlockInfo) {
	for pc, v := range b.Instructions {
		if v.Type != Opcode_LineLabel {
			continue
		}

		for {
			if v.Param1 < len(b.LineLabels) {
				break
			}
			b.LineLabels = append(b.LineLabels, -1)
		}
		b.LineLabels[v.Param1] = pc
	}
}
