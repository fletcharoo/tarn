package sdk

import (
	"github.com/fletcharoo/tarn/internal/frontend"
	"github.com/fletcharoo/tarn/internal/shared"
)

func Run(input string) (result any, err error) {
	lexer := frontend.NewLexer(input)
	block, err := frontend.Parse(lexer)
	if err != nil {
		return nil, err
	}
	program, err := frontend.Compile(block)
	if err != nil {
		return nil, err
	}
	program.Preprocess()
	if err := program.Validate(); err != nil {
		return nil, err
	}
	if err := program.Link(nil); err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			programPanic, ok := r.(shared.ProgramPanic)
			if !ok {
				panic(r)
			}
			err = programPanic
		}
	}()
	return program.Run(), nil
}
