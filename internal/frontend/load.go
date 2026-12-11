package frontend

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/fletcharoo/tarn/internal/shared"
)

type LoadedProgram struct {
	Entry   File
	Modules []Module
}

type Module struct {
	Path  string
	Files []File
}

type File struct {
	Path    string
	Body    BlockEval
	Imports map[string]string
}

type loader struct {
	fsys        fs.FS
	entryFolder string
	modules     []Module
	loaded      map[string]bool
	loading     map[string]bool
}

func Load(fsys fs.FS, entryPath string) (LoadedProgram, error) {
	l := &loader{
		fsys:        fsys,
		entryFolder: path.Dir(entryPath),
		loaded:      map[string]bool{},
		loading:     map[string]bool{},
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

	body, err := Parse(NewLexer(string(source)))
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", filePath, err)
	}

	file := File{Path: filePath, Body: body, Imports: map[string]string{}}
	for _, statement := range body.Expressions {
		use, ok := statement.(UseModule)
		if !ok {
			continue
		}

		modulePath := path.Join(path.Dir(filePath), use.Path)
		if modulePath == ".." || strings.HasPrefix(modulePath, "../") {
			return File{}, fmt.Errorf("%s: %w: %s", filePath, shared.ErrModuleOutsideRoot, use.Path)
		}

		file.Imports[use.Label] = modulePath
	}

	return file, nil
}

func (l *loader) loadImports(file File, chain []string) error {
	modulePaths := slices.Compact(slices.Sorted(maps.Values(file.Imports)))
	for _, modulePath := range modulePaths {
		if err := l.loadModule(modulePath, append(slices.Clone(chain), modulePath)); err != nil {
			return err
		}
	}

	return nil
}

func (l *loader) loadModule(modulePath string, chain []string) error {
	if modulePath == l.entryFolder {
		return fmt.Errorf("%w: %s", shared.ErrModuleIsEntryFolder, strings.Join(chain, " → "))
	}

	if l.loading[modulePath] {
		return fmt.Errorf("%w: %s", shared.ErrImportCycle, strings.Join(chain, " → "))
	}

	if l.loaded[modulePath] {
		return nil
	}

	l.loading[modulePath] = true
	module, err := l.readModule(modulePath)
	if err != nil {
		return err
	}

	for _, file := range module.Files {
		if err := l.loadImports(file, chain); err != nil {
			return err
		}
	}

	delete(l.loading, modulePath)
	l.loaded[modulePath] = true
	l.modules = append(l.modules, module)
	return nil
}

func (l *loader) readModule(modulePath string) (Module, error) {
	info, err := fs.Stat(l.fsys, modulePath)
	if errors.Is(err, fs.ErrNotExist) {
		return Module{}, fmt.Errorf("%w: %s", shared.ErrModuleNotFound, modulePath)
	}
	if err != nil {
		return Module{}, fmt.Errorf("%s: %w", modulePath, err)
	}

	if !info.IsDir() {
		return Module{}, fmt.Errorf("%w: %s", shared.ErrModuleNotFolder, modulePath)
	}

	entries, err := fs.ReadDir(l.fsys, modulePath)
	if err != nil {
		return Module{}, fmt.Errorf("%s: %w", modulePath, err)
	}

	module := Module{Path: modulePath}
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != ".tarn" {
			continue
		}

		file, err := l.loadFile(path.Join(modulePath, entry.Name()))
		if err != nil {
			return Module{}, err
		}

		module.Files = append(module.Files, file)
	}

	if len(module.Files) == 0 {
		return Module{}, fmt.Errorf("%w: %s", shared.ErrModuleEmpty, modulePath)
	}

	return module, nil
}
