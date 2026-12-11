package sdk

import (
	"fmt"

	"github.com/fletcharoo/tarn/internal/frontend"
	"github.com/fletcharoo/tarn/internal/ir"
	"github.com/fletcharoo/tarn/internal/shared"
)

type Extern struct {
	Type string
	Call func(arg any) any
}

type UnionValue = shared.UnionValue

type ProgramPanic = shared.ProgramPanic

func Run(input string, externs map[string]Extern) (result any, err error) {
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
	externFunctions, err := resolveExterns(externs)
	if err != nil {
		return nil, err
	}
	if err := program.Link(externFunctions); err != nil {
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

func resolveExterns(externs map[string]Extern) (map[string]ir.ExternFunction, error) {
	externFunctions := make(map[string]ir.ExternFunction, len(externs))
	for name, extern := range externs {
		typeAnnotation, err := frontend.ParseType(frontend.NewLexer(extern.Type))
		if err != nil {
			return nil, fmt.Errorf("%w: extern %s", err, name)
		}

		kind, err := frontend.ResolveType(typeAnnotation)
		if err != nil {
			return nil, fmt.Errorf("%w: extern %s", err, name)
		}

		externFunctions[name] = ir.ExternFunction{Kind: kind, Call: extern.Call}
	}
	return externFunctions, nil
}
