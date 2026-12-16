package lsp

import (
	"errors"
	"maps"
	"os"
	"path"
	"unicode"

	"github.com/fletcharoo/tarn/go/internal/externs"
	"github.com/fletcharoo/tarn/go/internal/frontend"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

type diagnostic struct {
	path     string
	position shared.Position
	length   int
	message  string
}

func compileFS(fsys overlayFS, entry string) error {
	loaded, err := frontend.Load(fsys, entry)
	if err != nil {
		return err
	}
	_, err = frontend.CompileProgram(loaded, externs.Errors())
	return err
}

func validateDocument(root, fsPath string, files map[string]string) []diagnostic {
	entryErr := compileFS(overlayFS{root: root, files: files}, fsPath)
	if entryErr == nil {
		return nil
	}

	err := entryErr
	if _, isTest := companionModulePath(fsPath); !isTest {
		fileSet := maps.Clone(files)
		if fileSet == nil {
			fileSet = map[string]string{}
		}
		virtualEntry := path.Join(path.Dir(fsPath), ".tarn-lsp-entry.tarn")
		fileSet[virtualEntry] = "m = use \"./" + path.Base(fsPath) + "\"; 0\n"
		moduleErr := compileFS(overlayFS{root: root, files: fileSet}, virtualEntry)
		if moduleErr == nil {
			return nil
		}

		if errors.Is(entryErr, shared.ErrPublicNotModuleTopLevel) && !errors.Is(moduleErr, shared.ErrModuleBodyNotDeclaration) {
			err = moduleErr
		}
	}

	position := shared.Position{Line: 1, Column: 1}
	message := err.Error()
	var positioned shared.PositionError
	if errors.As(err, &positioned) {
		position = positioned.Position
		message = positioned.Err.Error()
	}
	if position.Line <= 0 {
		position.Line = 1
	}
	if position.Column <= 0 {
		position.Column = 1
	}

	targetFS := fsPath
	if position.Path != "" {
		targetFS = position.Path
	}
	targetPath := joinRoot(root, targetFS)

	content, ok := files[targetFS]
	if !ok {
		content = readFileContent(targetPath, files)
	}

	index := newSourceIndex(content)
	offset := index.internalOffset(position)
	length := 1
	if offset < len(index.runes) {
		r := index.runes[offset]
		if r == '\n' || r == '\r' {
			length = 0
		} else if unicode.IsLetter(r) || r == '_' {
			length = 0
			for offset+length < len(index.runes) {
				next := index.runes[offset+length]
				if !unicode.IsLetter(next) && !unicode.IsNumber(next) && next != '_' {
					break
				}
				length++
			}
		}
	} else {
		offset = len(index.runes)
	}

	return []diagnostic{{
		path:     targetPath,
		position: position,
		length:   length,
		message:  message,
	}}
}

func readFileContent(absPath string, files map[string]string) string {
	_, fsPath := splitRoot(absPath)
	if content, ok := files[fsPath]; ok {
		return content
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		return ""
	}
	return string(data)
}

func diagnosticRange(content string, d diagnostic) LSPRange {
	index := newSourceIndex(content)
	start := index.internalOffset(d.position)
	end := start + d.length
	if end > len(index.runes) {
		end = len(index.runes)
	}
	if end < start {
		end = start
	}
	if end > index.lineEnds[index.lineOf(start)] {
		end = index.lineEnds[index.lineOf(start)]
	}
	return LSPRange{Start: index.offsetToLSP(start), End: index.offsetToLSP(end)}
}
