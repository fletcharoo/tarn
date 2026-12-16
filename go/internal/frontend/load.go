package frontend

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/fletcharoo/tarn/go/internal/shared"
)

type LoadedProgram struct {
	Entry   File
	Modules []File
}

type File struct {
	Path    string
	Body    BlockEval
	Imports map[string]string
}

type loader struct {
	fsys    fs.FS
	modules []File
	loaded  map[string]bool
	loading map[string]bool
}

func Load(fsys fs.FS, entryPath string) (LoadedProgram, error) {
	l := &loader{
		fsys:    fsys,
		loaded:  map[string]bool{},
		loading: map[string]bool{entryPath: true},
	}

	entry, err := l.loadFile(entryPath)
	if err != nil {
		return LoadedProgram{}, err
	}

	if modulePath, ok := testModulePath(entryPath); ok {
		module, found, err := l.loadTestModule(modulePath)
		if err != nil {
			return LoadedProgram{}, err
		}
		if found {
			entry = mergeTestModule(module, entry)
		}
	}

	if err := l.loadImports(entry, []string{entryPath}); err != nil {
		return LoadedProgram{}, err
	}

	return LoadedProgram{Entry: entry, Modules: l.modules}, nil
}

func testModulePath(filePath string) (string, bool) {
	const testSuffix = ".test.tarn"
	if !strings.HasSuffix(filePath, testSuffix) {
		return "", false
	}

	return strings.TrimSuffix(filePath, testSuffix) + ".tarn", true
}

func (l *loader) loadTestModule(modulePath string) (File, bool, error) {
	_, err := fs.Stat(l.fsys, modulePath)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, false, nil
	}
	if err != nil {
		return File{}, false, fmt.Errorf("%s: %w", modulePath, err)
	}

	module, err := l.loadFile(modulePath)
	if err != nil {
		return File{}, false, err
	}
	return module, true, nil
}

func splitLeadingUses(expressions []Expr) (uses, rest []Expr) {
	index := 0
	for index < len(expressions) {
		if _, ok := expressions[index].(UseModule); !ok {
			break
		}
		index++
	}
	return expressions[:index], expressions[index:]
}

func stripModulePublic(expressions []Expr) []Expr {
	stripped := make([]Expr, len(expressions))
	for i, expression := range expressions {
		switch declaration := expression.(type) {
		case VariableAssign:
			declaration.Public = false
			stripped[i] = declaration
		case RecordDefinition:
			declaration.Public = false
			declaration.Fields = slices.Clone(declaration.Fields)
			for j := range declaration.Fields {
				declaration.Fields[j].Public = false
			}
			stripped[i] = declaration
		case EnumDefinition:
			declaration.Public = false
			stripped[i] = declaration
		case MethodDefinition:
			declaration.Public = false
			stripped[i] = declaration
		default:
			stripped[i] = expression
		}
	}
	return stripped
}

func mergeTestModule(module, test File) File {
	moduleUses, moduleRest := splitLeadingUses(module.Body.Expressions)
	testUses, testRest := splitLeadingUses(test.Body.Expressions)

	imports := maps.Clone(module.Imports)
	if imports == nil {
		imports = map[string]string{}
	}
	maps.Copy(imports, test.Imports)

	uses := slices.Clone(moduleUses)
	for _, statement := range testUses {
		use := statement.(UseModule)
		testPath := test.Imports[use.Label]
		if modulePath, ok := module.Imports[use.Label]; ok && modulePath == testPath {
			continue
		}
		uses = append(uses, statement)
	}

	moduleRest = stripModulePublic(moduleRest)
	expressions := make([]Expr, 0, len(uses)+len(moduleRest)+len(testRest))
	expressions = append(expressions, uses...)
	expressions = append(expressions, moduleRest...)
	expressions = append(expressions, testRest...)

	return File{
		Path:    test.Path,
		Body:    BlockEval{Position: test.Body.Position, Expressions: expressions},
		Imports: imports,
	}
}

func (l *loader) loadFile(filePath string) (File, error) {
	source, err := fs.ReadFile(l.fsys, filePath)
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", filePath, err)
	}

	lexer := NewLexer(string(source))
	lexer.path = filePath
	body, err := Parse(lexer)
	if err != nil {
		return File{}, shared.LocateError(err, filePath)
	}

	file := File{Path: filePath, Body: body, Imports: map[string]string{}}
	for _, statement := range body.Expressions {
		use, ok := statement.(UseModule)
		if !ok {
			continue
		}

		modulePath := path.Join(path.Dir(filePath), use.Path)
		if modulePath == ".." || strings.HasPrefix(modulePath, "../") {
			err := fmt.Errorf("%w: %s", shared.ErrModuleOutsideRoot, use.Path)
			return File{}, shared.LocateError(shared.AtPosition(err, use.Position), filePath)
		}

		file.Imports[use.Label] = modulePath
	}

	return file, nil
}

func (l *loader) loadImports(file File, chain []string) error {
	modulePaths := slices.Compact(slices.Sorted(maps.Values(file.Imports)))
	for _, modulePath := range modulePaths {
		if err := l.loadModule(modulePath, append(slices.Clone(chain), modulePath), file.usePosition(modulePath)); err != nil {
			return err
		}
	}

	return nil
}

func (f File) usePosition(modulePath string) shared.Position {
	for _, statement := range f.Body.Expressions {
		if use, ok := statement.(UseModule); ok && f.Imports[use.Label] == modulePath {
			return use.Position
		}
	}

	return shared.Position{}
}

func (l *loader) loadModule(modulePath string, chain []string, usePosition shared.Position) error {
	if l.loading[modulePath] {
		err := fmt.Errorf("%w: %s", shared.ErrImportCycle, strings.Join(chain, " → "))
		return shared.LocateError(shared.AtPosition(err, usePosition), "")
	}

	if l.loaded[modulePath] {
		return nil
	}

	l.loading[modulePath] = true
	module, err := l.readModule(modulePath, usePosition)
	if err != nil {
		return err
	}

	if err := l.loadImports(module, chain); err != nil {
		return err
	}

	delete(l.loading, modulePath)
	l.loaded[modulePath] = true
	l.modules = append(l.modules, module)
	return nil
}

func (l *loader) readModule(modulePath string, usePosition shared.Position) (File, error) {
	_, err := fs.Stat(l.fsys, modulePath)
	if errors.Is(err, fs.ErrNotExist) {
		err := fmt.Errorf("%w: %s", shared.ErrModuleNotFound, modulePath)
		return File{}, shared.LocateError(shared.AtPosition(err, usePosition), "")
	}
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", modulePath, err)
	}

	return l.loadFile(modulePath)
}
