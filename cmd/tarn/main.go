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

	"github.com/fletcharoo/tarn/internal/core"
	"github.com/fletcharoo/tarn/internal/frontend"
	"github.com/fletcharoo/tarn/internal/ir"
	"github.com/fletcharoo/tarn/internal/shared"
)

func main() {
	os.Exit(runCommand(os.Args[1:], os.Stdout, os.Stderr))
}

func runCommand(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "run" {
		fmt.Fprintln(stderr, "usage: tarn run <file.tarn>")
		return 2
	}

	absolutePath, err := filepath.Abs(args[1])
	if err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}

	root := filepath.VolumeName(absolutePath) + string(filepath.Separator)
	entryPath := filepath.ToSlash(strings.TrimPrefix(absolutePath, root))
	exitCode, err := execute(os.DirFS(root), entryPath, stdout, stderr)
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

func execute(fsys fs.FS, entryPath string, stdout, stderr io.Writer) (exitCode int, err error) {
	loaded, err := frontend.Load(fsys, entryPath)
	if err != nil {
		return 0, err
	}

	program, err := frontend.CompileProgram(loaded, core.Errors())
	if err != nil {
		return 0, err
	}

	if program.Blocks[0].ResultKind.KindType != ir.Kind_Number {
		return 0, shared.ErrEntryResultNotNumber
	}

	program.Preprocess()
	if err := program.Validate(); err != nil {
		return 0, err
	}

	externs, err := core.Externs(stdout, stderr)
	if err != nil {
		return 0, err
	}

	if err := program.Link(externs); err != nil {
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
