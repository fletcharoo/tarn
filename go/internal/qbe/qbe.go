package qbe

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/fletcharoo/tarn/go/internal/ir"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

//go:embed runtime
var runtimeFiles embed.FS

func Compile(program ir.Program, externErrors map[string]shared.ExternError, outputPath string) error {
	il, err := generateIL(program)
	if err != nil {
		return err
	}

	qbePath, err := exec.LookPath("qbe")
	if err != nil {
		return shared.ErrQBENotFound
	}

	ccPath, err := exec.LookPath("cc")
	if err != nil {
		return shared.ErrCCNotFound
	}

	absoluteOutputPath, err := filepath.Abs(outputPath)
	if err != nil {
		return err
	}

	buildDir, err := os.MkdirTemp("", "tarn-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(buildDir)

	sourcePaths, err := writeRuntime(buildDir, externErrors)
	if err != nil {
		return err
	}

	ilPath := filepath.Join(buildDir, "program.ssa")
	if err := os.WriteFile(ilPath, []byte(il), 0o644); err != nil {
		return err
	}

	assemblyPath := filepath.Join(buildDir, "program.s")
	if err := runTool(qbePath, "-o", assemblyPath, ilPath); err != nil {
		return err
	}

	ccArgs := append([]string{"-O2", "-ffp-contract=off", "-I", buildDir, "-o", absoluteOutputPath, assemblyPath}, sourcePaths...)
	return runTool(ccPath, append(ccArgs, "-lm")...)
}

func writeRuntime(buildDir string, externErrors map[string]shared.ExternError) ([]string, error) {
	var sourcePaths []string
	err := fs.WalkDir(runtimeFiles, "runtime", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		contents, err := runtimeFiles.ReadFile(path)
		if err != nil {
			return err
		}

		destination := filepath.Join(buildDir, entry.Name())
		if strings.HasSuffix(entry.Name(), ".c") {
			sourcePaths = append(sourcePaths, destination)
		}
		return os.WriteFile(destination, contents, 0o644)
	})
	if err != nil {
		return nil, err
	}

	header := generateHeader(externErrors)
	if err := os.WriteFile(filepath.Join(buildDir, "tarn_generated.h"), []byte(header), 0o644); err != nil {
		return nil, err
	}

	return sourcePaths, nil
}

func runTool(path string, args ...string) error {
	var stderr bytes.Buffer
	command := exec.Command(path, args...)
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("%w: %s: %v: %s", shared.ErrBuildFailed, filepath.Base(path), err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func generateHeader(externErrors map[string]shared.ExternError) string {
	var header strings.Builder
	defines := [][2]string{
		{"KIND_STRING", fmt.Sprint(int(ir.Kind_String))},
		{"KIND_NUMBER", fmt.Sprint(int(ir.Kind_Number))},
		{"KIND_BOOL", fmt.Sprint(int(ir.Kind_Bool))},
		{"KIND_LIST", fmt.Sprint(int(ir.Kind_List))},
		{"KIND_TUPLE", fmt.Sprint(int(ir.Kind_Tuple))},
		{"KIND_UNION", fmt.Sprint(int(ir.Kind_Union))},
		{"KIND_RECORD", fmt.Sprint(int(ir.Kind_Record))},
		{"KIND_FUNCTION", fmt.Sprint(int(ir.Kind_Function))},
		{"KIND_ERROR", fmt.Sprint(int(ir.Kind_Error))},
		{"KIND_MAP", fmt.Sprint(int(ir.Kind_Map))},
		{"KIND_ENUM", fmt.Sprint(int(ir.Kind_Enum))},
		{"KIND_NONE", fmt.Sprint(int(ir.Kind_None))},
		{"KIND_ROUTINE", fmt.Sprint(int(ir.Kind_Routine))},
		{"MESSAGE_INVALID_EXIT_CODE", cString(shared.ErrInvalidExitCode.Error())},
		{"MESSAGE_INVALID_NUMBER", cString(shared.InvalidNumberErrorMessage)},
		{"MESSAGE_STR_SET_NOT_ONE_CODE_POINT", cString(shared.StrSetNotOneCodePoint)},
		{"MESSAGE_MAP_KEY_NAN", cString(shared.MapKeyNaN)},
		{"MESSAGE_MAP_KEY_NOT_FOUND", cString(shared.MapKeyNotFound)},
		{"MESSAGE_SLICE_OUT_OF_RANGE", cString(shared.SliceOutOfRange)},
		{"MESSAGE_UNREACHABLE", cString(shared.ErrUnreachable.Error())},
		{"MESSAGE_UNION_WRONG_MEMBER", cString(shared.ErrUnionWrongMember.Error())},
		{"MESSAGE_FUNCTION_NOT_SET", cString(shared.ErrFunctionNotSet.Error())},
		{"MESSAGE_INDEX_OUT_OF_RANGE", cString("index out of range")},
	}

	errorNames := make([]string, 0, len(externErrors))
	for name := range externErrors {
		errorNames = append(errorNames, name)
	}
	sort.Strings(errorNames)
	for _, name := range errorNames {
		macroName := "ERROR_" + strings.ToUpper(strings.ReplaceAll(name, ".", "_"))
		defines = append(defines,
			[2]string{macroName + "_ID", fmt.Sprintf("((int64_t)%dLL)", externErrors[name].ID)},
			[2]string{macroName + "_MESSAGE", cString(externErrors[name].Message)},
		)
	}

	header.WriteString("#ifndef TARN_GENERATED_H\n#define TARN_GENERATED_H\n")
	for _, define := range defines {
		header.WriteString("#define " + define[0] + " " + define[1] + "\n")
	}
	header.WriteString("#endif\n")
	return header.String()
}

func cString(s string) string {
	var quoted strings.Builder
	quoted.WriteByte('"')
	for i := range len(s) {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			quoted.WriteByte('\\')
			quoted.WriteByte(c)
		case c < 0x20 || c >= 0x7f:
			fmt.Fprintf(&quoted, "\\%03o", c)
		default:
			quoted.WriteByte(c)
		}
	}
	quoted.WriteByte('"')
	return quoted.String()
}
