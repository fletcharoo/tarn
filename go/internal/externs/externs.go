package externs

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fletcharoo/tarn/go/internal/frontend"
	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

const (
	WriteFailedErrorName          = "io.write_failed"
	FileNotFoundErrorName         = "file.not_found"
	FilePermissionDeniedErrorName = "file.permission_denied"
	FileIsDirectoryErrorName      = "file.is_directory"
	FileFailedErrorName           = "file.failed"
	ProcessNotFoundErrorName      = "process.not_found"
	ProcessStartFailedErrorName   = "process.start_failed"
	ProcessFailedErrorName        = "process.failed"
)

type externError struct {
	name    string
	message string
}

var externErrors = []externError{
	{name: WriteFailedErrorName, message: "failed to write"},
	{name: FileNotFoundErrorName, message: "file not found"},
	{name: FilePermissionDeniedErrorName, message: "permission denied"},
	{name: FileIsDirectoryErrorName, message: "is a directory"},
	{name: FileFailedErrorName, message: "file operation failed"},
	{name: ProcessNotFoundErrorName, message: "command not found"},
	{name: ProcessStartFailedErrorName, message: "failed to start process"},
	{name: ProcessFailedErrorName, message: "process failed"},
}

func Errors() map[string]shared.ExternError {
	errors := make(map[string]shared.ExternError, len(externErrors))
	for index, externError := range externErrors {
		errors[externError.name] = shared.ExternError{ID: shared.FirstExternErrorID - index, Message: externError.message}
	}
	return errors
}

func Functions(stdout, stderr io.Writer, args []string) (map[string]ir.ExternFunction, error) {
	externs := map[string]ir.ExternFunction{}
	externDefinitions := []struct {
		name       string
		typeString string
		call       func(arg any) any
	}{
		{"io.write", "function<fd number, data string -> number or error>", writeCall(stdout, stderr)},
		{"file.read", "function<path string -> string or error>", fileReadCall},
		{"file.write", "function<path string, data string -> number or error>", fileWriteCall},
		{"file.append", "function<path string, data string -> number or error>", fileAppendCall},
		{"file.exists", "function<path string -> bool or error>", fileExistsCall},
		{"file.delete", "function<path string -> none or error>", fileDeleteCall},
		{"env.args", "function<-> list<string>>", envArgsCall(args)},
		{"env.get", "function<name string -> string or none>", envGetCall},
		{"process.run", "function<command string, args list<string> -> string or error>", processRunCall},
		{"time.unix_micro", "function<-> number>", timeUnixMicroCall},
	}

	for _, definition := range externDefinitions {
		kind, err := resolveKind(definition.typeString)
		if err != nil {
			return nil, err
		}
		externs[definition.name] = ir.ExternFunction{Kind: kind, Call: definition.call}
	}

	return externs, nil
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

func fileReadCall(arg any) any {
	path := arg.(string)
	data, err := os.ReadFile(path)
	if err != nil {
		return fileError(err, path)
	}
	return shared.UnionValue{Tag: 0, Value: string(data)}
}

func fileWriteCall(arg any) any {
	return writeFileWithFlags(arg, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
}

func fileAppendCall(arg any) any {
	return writeFileWithFlags(arg, os.O_WRONLY|os.O_CREATE|os.O_APPEND)
}

func writeFileWithFlags(arg any, flags int) any {
	args := arg.([]any)
	path := args[0].(string)
	data := args[1].(string)

	file, err := os.OpenFile(path, flags, 0o666)
	if err != nil {
		return fileError(err, path)
	}

	_, writeErr := file.WriteString(data)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return fileError(err, path)
	}

	return shared.UnionValue{Tag: 0, Value: float64(len(data))}
}

func fileExistsCall(arg any) any {
	path := arg.(string)
	_, err := os.Stat(path)
	if err == nil {
		return shared.UnionValue{Tag: 0, Value: true}
	}

	var errno syscall.Errno
	if errors.As(err, &errno) && errno == syscall.ENOENT {
		return shared.UnionValue{Tag: 0, Value: false}
	}
	return fileError(err, path)
}

func fileDeleteCall(arg any) any {
	path := arg.(string)
	if err := os.Remove(path); err != nil {
		return fileError(err, path)
	}
	return shared.UnionValue{Tag: 0, Value: shared.NoneValue{}}
}

func envArgsCall(args []string) func(arg any) any {
	return func(arg any) any {
		values := make([]any, len(args))
		for index, value := range args {
			values[index] = value
		}
		return values
	}
}

func envGetCall(arg any) any {
	name := arg.(string)
	if name == "" || strings.ContainsAny(name, "=\x00") {
		return shared.UnionValue{Tag: 1, Value: shared.NoneValue{}}
	}

	value, ok := os.LookupEnv(name)
	if !ok {
		return shared.UnionValue{Tag: 1, Value: shared.NoneValue{}}
	}
	return shared.UnionValue{Tag: 0, Value: value}
}

func processRunCall(arg any) any {
	args := arg.([]any)
	command := args[0].(string)
	argValues, _ := args[1].([]any)
	commandArgs := make([]string, len(argValues))
	for index, value := range argValues {
		commandArgs[index] = value.(string)
	}

	var stdout, stderr bytes.Buffer
	process := exec.Command(command, commandArgs...)
	process.Stdout = &stdout
	process.Stderr = &stderr
	err := process.Run()

	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return shared.UnionValue{Tag: 0, Value: stdout.String()}
	case errors.As(err, &exitErr):
		return newError(ProcessFailedErrorName, stderr.String())
	case errors.Is(err, exec.ErrNotFound), errors.Is(err, fs.ErrNotExist):
		return newError(ProcessNotFoundErrorName, command)
	default:
		return newError(ProcessStartFailedErrorName, command)
	}
}

func timeUnixMicroCall(arg any) any {
	return float64(time.Now().UnixMicro())
}

func newError(name string, part string) shared.UnionValue {
	externError := Errors()[name]
	return shared.UnionValue{Tag: 1, Value: []any{[]any{externError.ID, externError.Message, []any{part}}}}
}

func fileError(err error, path string) shared.UnionValue {
	var errno syscall.Errno
	errors.As(err, &errno)
	switch errno {
	case syscall.ENOENT:
		return newError(FileNotFoundErrorName, path)
	case syscall.EACCES, syscall.EPERM:
		return newError(FilePermissionDeniedErrorName, path)
	case syscall.EISDIR:
		return newError(FileIsDirectoryErrorName, path)
	default:
		return newError(FileFailedErrorName, path)
	}
}
