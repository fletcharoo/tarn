package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/fletcharoo/tarn/go/internal/externs"
	"github.com/fletcharoo/tarn/go/internal/frontend"
	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/qbe"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

func main() {
	os.Exit(runCommand(os.Args[1:], os.Stdout, os.Stderr))
}

const usage = "usage: tarn run <file.tarn> [args...]\n       tarn test <file.test.tarn> [args...]\n       tarn build <file.tarn> -o <binary>"

func runCommand(args []string, stdout, stderr io.Writer) int {
	isRun := len(args) >= 2 && args[0] == "run"
	isTest := len(args) >= 2 && args[0] == "test"
	isBuild := len(args) == 4 && args[0] == "build" && args[2] == "-o"
	if !isRun && !isTest && !isBuild {
		fmt.Fprintln(stderr, usage)
		return 2
	}

	absolutePath, err := filepath.Abs(args[1])
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	root := filepath.VolumeName(absolutePath) + string(filepath.Separator)
	entryPath := filepath.ToSlash(strings.TrimPrefix(absolutePath, root))

	if isBuild {
		if err := build(os.DirFS(root), entryPath, args[3]); err != nil {
			printError(stderr, err)
			return 1
		}
		return 0
	}

	exitCode, err := execute(os.DirFS(root), entryPath, args[2:], stdout, stderr)
	if err != nil {
		printError(stderr, err)
		return 1
	}

	return exitCode
}

func printError(stderr io.Writer, err error) {
	var programPanic shared.ProgramPanic
	if errors.As(err, &programPanic) {
		fmt.Fprintln(stderr, programPanic)
		return
	}

	fmt.Fprintln(stderr, "error:", err)
}

func compileProgram(fsys fs.FS, entryPath string, programArgs []string, stdout, stderr io.Writer) (ir.Program, error) {
	loaded, err := frontend.Load(fsys, entryPath)
	if err != nil {
		return ir.Program{}, err
	}

	program, err := frontend.CompileProgram(loaded, externs.Errors())
	if err != nil {
		return ir.Program{}, err
	}

	if program.Blocks[0].ResultKind.KindType != ir.Kind_Number {
		return ir.Program{}, shared.ErrEntryResultNotNumber
	}

	program.Preprocess()
	if err := program.Validate(); err != nil {
		return ir.Program{}, err
	}

	externFunctions, err := externs.Functions(stdout, stderr, programArgs)
	if err != nil {
		return ir.Program{}, err
	}

	if err := program.Link(externFunctions); err != nil {
		return ir.Program{}, err
	}

	return program, nil
}

func build(fsys fs.FS, entryPath, outputPath string) error {
	program, err := compileProgram(fsys, entryPath, nil, io.Discard, io.Discard)
	if err != nil {
		return err
	}

	return qbe.Compile(program, externs.Errors(), outputPath)
}

func execute(fsys fs.FS, entryPath string, programArgs []string, stdout, stderr io.Writer) (exitCode int, err error) {
	program, err := compileProgram(fsys, entryPath, programArgs, stdout, stderr)
	if err != nil {
		return 0, err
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

	result := program.Run().(float64)
	if result != math.Trunc(result) || result < 0 || result > 255 {
		return 0, fmt.Errorf("%w: %s", shared.ErrInvalidExitCode, strconv.FormatFloat(result, 'f', -1, 64))
	}

	return int(result), nil
}
