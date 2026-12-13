package core

import (
	"io"
	"strconv"
	"sync"

	"github.com/fletcharoo/tarn/internal/frontend"
	"github.com/fletcharoo/tarn/internal/ir"
	"github.com/fletcharoo/tarn/internal/shared"
)

const WriteFailedErrorName = "io.write_failed"

type externError struct {
	name    string
	message string
}

var externErrors = []externError{
	{name: WriteFailedErrorName, message: "failed to write"},
}

func Errors() map[string]shared.ExternError {
	errors := make(map[string]shared.ExternError, len(externErrors))
	for index, externError := range externErrors {
		errors[externError.name] = shared.ExternError{ID: shared.FirstExternErrorID - index, Message: externError.message}
	}
	return errors
}

func Externs(stdout, stderr io.Writer) (map[string]ir.ExternFunction, error) {
	writeKind, err := resolveKind("function<fd number, data string -> number or error>")
	if err != nil {
		return nil, err
	}

	return map[string]ir.ExternFunction{
		"io.write": {Kind: writeKind, Call: writeCall(stdout, stderr)},
	}, nil
}

func resolveKind(typeString string) (ir.KindInfo, error) {
	typeAnnotation, err := frontend.ParseType(frontend.NewLexer(typeString))
	if err != nil {
		return ir.KindInfo{}, err
	}
	return frontend.ResolveType(typeAnnotation)
}

func writeCall(stdout, stderr io.Writer) func(arg any) any {
	var writeMutex sync.Mutex
	return func(arg any) any {
		args := arg.([]any)
		fileDescriptor := args[0].(float64)
		data := args[1].(string)

		var writer io.Writer
		switch fileDescriptor {
		case 1:
			writer = stdout
		case 2:
			writer = stderr
		default:
			return newError(WriteFailedErrorName, "invalid file descriptor: "+strconv.FormatFloat(fileDescriptor, 'f', -1, 64))
		}

		writeMutex.Lock()
		bytesWritten, err := io.WriteString(writer, data)
		writeMutex.Unlock()
		if err != nil {
			return newError(WriteFailedErrorName, err.Error())
		}

		return shared.UnionValue{Tag: 0, Value: float64(bytesWritten)}
	}
}

func newError(name string, part string) shared.UnionValue {
	externError := Errors()[name]
	return shared.UnionValue{Tag: 1, Value: []any{[]any{externError.ID, externError.Message, []any{part}}}}
}
