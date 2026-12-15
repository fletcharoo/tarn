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

	if err := l.loadImports(entry, []string{entryPath}); err != nil {
		return LoadedProgram{}, err
	}

	return LoadedProgram{Entry: entry, Modules: l.modules}, nil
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
