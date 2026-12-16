package lsp

import (
	"path/filepath"

	"github.com/fletcharoo/tarn/go/internal/frontend"
	"github.com/fletcharoo/tarn/go/internal/shared"
)

func findDefinition(currentPath, content string, pos LSPPosition, files map[string]string) *LSPLocation {
	index := newSourceIndex(content)
	cursorOffset := index.lspToOffset(pos)
	spans, _ := frontend.LexSpans(content)

	tokenIndex := -1
	for i, span := range spans {
		if span.Token.Type != frontend.TokenType_Label {
			continue
		}
		if cursorOffset >= span.Start && cursorOffset <= span.End {
			tokenIndex = i
			break
		}
	}
	if tokenIndex == -1 {
		return nil
	}

	token := spans[tokenIndex].Token
	label := token.Value

	if tokenIndex >= 2 &&
		spans[tokenIndex-1].Token.Type == frontend.TokenType_Period &&
		spans[tokenIndex-2].Token.Type == frontend.TokenType_Label {
		moduleLabel := spans[tokenIndex-2].Token.Value
		moduleBase := currentPath
		modulePath, ok := modulePathFor(moduleLabel, content)
		if !ok {
			if companionPath, isTest := companionModulePath(currentPath); isTest {
				companionContent := readFileContent(companionPath, files)
				if companionContent != "" {
					if companionModulePath, found := modulePathFor(moduleLabel, companionContent); found {
						moduleBase = companionPath
						modulePath, ok = companionModulePath, true
					}
				}
			}
		}
		if ok {
			targetPath := filepath.Clean(filepath.Join(filepath.Dir(moduleBase), filepath.FromSlash(modulePath)))
			targetContent := readFileContent(targetPath, files)
			if location := findTopLevelDeclaration(targetPath, targetContent, label); location != nil {
				return location
			}
		}
	}

	syms := collectSymbols(content)
	cursorScope := scopeAt(spans, cursorOffset)

	var best *declaration
	bestScopeLen := -1
	bestOffset := -1
	for i := range syms.decls {
		decl := &syms.decls[i]
		if decl.label != label {
			continue
		}
		declOffset := index.internalOffset(decl.position)
		declScope := scopeAt(spans, declOffset)
		if !scopePrefix(declScope, cursorScope) {
			continue
		}
		scopeLen := len(declScope)
		if scopeLen > bestScopeLen || (scopeLen == bestScopeLen && (best == nil || declOffset < bestOffset)) {
			best = decl
			bestScopeLen = scopeLen
			bestOffset = declOffset
		}
	}
	if best != nil {
		return locationAt(currentPath, index, best.position, len([]rune(label)))
	}

	if tokenIndex >= 1 && (spans[tokenIndex-1].Token.Type == frontend.TokenType_Period || spans[tokenIndex-1].Token.Type == frontend.TokenType_DoubleColon) {
		var bestField *fieldDeclaration
		bestFieldOffset := -1
		for i := range syms.fields {
			field := &syms.fields[i]
			if field.label != label {
				continue
			}
			fieldOffset := index.internalOffset(field.position)
			if fieldOffset <= cursorOffset && fieldOffset >= bestFieldOffset {
				bestField = field
				bestFieldOffset = fieldOffset
			}
		}
		if bestField == nil {
			for i := range syms.fields {
				if syms.fields[i].label == label {
					bestField = &syms.fields[i]
					break
				}
			}
		}
		if bestField != nil {
			return locationAt(currentPath, index, bestField.position, len([]rune(label)))
		}
	}

	if companionPath, ok := companionModulePath(currentPath); ok {
		companionContent := readFileContent(companionPath, files)
		if companionContent != "" {
			if tokenIndex >= 1 && (spans[tokenIndex-1].Token.Type == frontend.TokenType_Period || spans[tokenIndex-1].Token.Type == frontend.TokenType_DoubleColon) {
				if location := findFieldDeclaration(companionPath, companionContent, label); location != nil {
					return location
				}
			}
			if location := findTopLevelDeclaration(companionPath, companionContent, label); location != nil {
				return location
			}
		}
	}

	return nil
}

func findFieldDeclaration(absPath, content, label string) *LSPLocation {
	syms := collectSymbols(content)
	index := newSourceIndex(content)
	for i := range syms.fields {
		if syms.fields[i].label == label {
			return locationAt(absPath, index, syms.fields[i].position, len([]rune(label)))
		}
	}
	return nil
}

func modulePathFor(moduleLabel, content string) (string, bool) {
	program, err := frontend.Parse(frontend.NewLexer(content))
	if err != nil {
		return "", false
	}
	for _, statement := range program.Expressions {
		use, ok := statement.(frontend.UseModule)
		if ok && use.Label == moduleLabel {
			return use.Path, true
		}
	}
	return "", false
}

func findTopLevelDeclaration(absPath, content, label string) *LSPLocation {
	if content == "" {
		return nil
	}
	index := newSourceIndex(content)
	program, err := frontend.Parse(frontend.NewLexer(content))
	if err != nil {
		return nil
	}

	for _, statement := range program.Expressions {
		var position shared.Position
		found := false
		switch s := statement.(type) {
		case frontend.VariableAssign:
			if s.Label == label {
				position = s.Position
				found = true
			}
		case frontend.RecordDefinition:
			if s.Label == label {
				position = s.Position
				found = true
			}
		case frontend.EnumDefinition:
			if s.Label == label {
				position = s.Position
				found = true
			}
		case frontend.MethodDefinition:
			if s.Label == label {
				position = s.Position
				found = true
			}
		case frontend.UseModule:
			if s.Label == label {
				position = s.Position
				found = true
			}
		case frontend.DestructureAssign:
			for _, target := range s.Targets {
				if target.Label == label {
					position = s.Position
					found = true
					break
				}
			}
		}
		if found {
			return locationAt(absPath, index, position, len([]rune(label)))
		}
	}

	return nil
}

func locationAt(absPath string, index *sourceIndex, position shared.Position, length int) *LSPLocation {
	return &LSPLocation{
		URI:   pathToURI(absPath),
		Range: index.rangeAt(position, length),
	}
}

func scopeAt(spans []frontend.TokenSpan, offset int) []int {
	var stack []int
	for _, span := range spans {
		if span.Start >= offset {
			break
		}
		switch span.Token.Type {
		case frontend.TokenType_OpenBracket, frontend.TokenType_OpenParan,
			frontend.TokenType_OpenBrace, frontend.TokenType_OpenListIndex:
			stack = append(stack, span.Start)
		case frontend.TokenType_CloseBracket, frontend.TokenType_CloseParan,
			frontend.TokenType_CloseBrace:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return append([]int(nil), stack...)
}

func scopePrefix(scope, cursor []int) bool {
	if len(scope) > len(cursor) {
		return false
	}
	for i := range scope {
		if scope[i] != cursor[i] {
			return false
		}
	}
	return true
}
