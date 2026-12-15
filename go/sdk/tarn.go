package sdk

import (
	"fmt"
	"sync/atomic"

	"github.com/fletcharoo/tarn/go/internal/frontend"
	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

type Extern struct {
	Type   string
	Errors []Error
	Call   func(arg any) any
}

type Error struct {
	name    string
	message string
	id      int
}

var externErrorsCreated atomic.Int64

func NewError(name, message string) Error {
	index := externErrorsCreated.Add(1) - 1
	return Error{name: name, message: message, id: shared.FirstExternErrorID - int(index)}
}

func (e Error) New(parts ...string) any {
	partValues := make([]any, len(parts))
	for i, part := range parts {
		partValues[i] = part
	}
	return []any{[]any{e.id, e.message, partValues}}
}

type UnionValue = shared.UnionValue

type None = shared.NoneValue

type ProgramPanic = shared.ProgramPanic

func Run(input string, externs map[string]Extern) (result any, err error) {
	lexer := frontend.NewLexer(input)
	block, err := frontend.Parse(lexer)
	if err != nil {
		return nil, shared.LocateError(err, "")
	}
	externErrors, err := resolveExternErrors(externs)
	if err != nil {
		return nil, err
	}
	program, err := frontend.Compile(block, externErrors)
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

func resolveExternErrors(externs map[string]Extern) (map[string]shared.ExternError, error) {
	externErrors := make(map[string]shared.ExternError)
	for _, extern := range externs {
		for _, externError := range extern.Errors {
			existing, ok := externErrors[externError.name]
			if ok && existing.ID != externError.id {
				return nil, fmt.Errorf("%w: %s", shared.ErrExternErrorDuplicate, externError.name)
			}
			externErrors[externError.name] = shared.ExternError{ID: externError.id, Message: externError.message}
		}
	}
	return externErrors, nil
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
