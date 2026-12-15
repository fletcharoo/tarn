package ir

import (
	"fmt"

	"github.com/fletcharoo/tarn/go/internal/shared"
)

func (p *Program) Link(externs map[string]ExternFunction) error {
	for i, b := range p.Blocks {
		if !b.IsExtern {
			continue
		}

		externFunction, ok := externs[b.ExternName]
		if !ok {
			return fmt.Errorf("%w: %s", shared.ErrExternNotFound, b.ExternName)
		}

		if !IsSameKind(functionKindOfBlock(b), externFunction.Kind) {
			return fmt.Errorf("%w: %s", shared.ErrExternKindMismatch, b.ExternName)
		}

		p.Blocks[i].ExternCall = externFunction.Call
	}

	return nil
}
