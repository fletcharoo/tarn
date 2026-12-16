package lsp

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSemanticTokens(t *testing.T) {
	content := "# comment\nadd function<a number -> number> = [a + 1]\nadd(2)\n"
	data := semanticTokens(content)
	require.NotEmpty(t, data)
	require.Equal(t, 0, len(data)%5)

	types := map[int]bool{}
	for i := 0; i < len(data); i += 5 {
		types[data[i+3]] = true
	}
	assert.True(t, types[tokenTypeComment])
	assert.True(t, types[tokenTypeNumber])
	assert.True(t, types[tokenTypeOperator])
	assert.True(t, types[tokenTypeType])
	assert.True(t, types[tokenTypeFunction])
}

func TestValidateDocument(t *testing.T) {
	root, fsPath := splitRoot("/tmp/tarn-lsp-test/main.tarn")

	diagnostics := validateDocument(root, fsPath, map[string]string{
		fsPath: "x = 1\ny = )",
	})
	require.Len(t, diagnostics, 1)
	assert.Equal(t, 2, diagnostics[0].position.Line)
	assert.Equal(t, 5, diagnostics[0].position.Column)
	assert.Contains(t, diagnostics[0].message, "unexpected token")

	diagnostics = validateDocument(root, fsPath, map[string]string{
		fsPath: "x = 1\nx = 2\nx",
	})
	require.Len(t, diagnostics, 1)
	assert.Equal(t, 2, diagnostics[0].position.Line)
	assert.Equal(t, 1, diagnostics[0].position.Column)
}

func TestValidateGenericComparison(t *testing.T) {
	root, fsPath := splitRoot("/tmp/tarn-lsp-test/main.tarn")
	diagnostics := validateDocument(root, fsPath, map[string]string{
		fsPath: "same function<a *T, b *T -> bool> = [a == b]\nsame(1, 1)\n",
	})
	assert.Empty(t, diagnostics)
}

func TestValidateEntryWithMutableReassignment(t *testing.T) {
	root, fsPath := splitRoot("/tmp/tarn-lsp-test/main.tarn")
	diagnostics := validateDocument(root, fsPath, map[string]string{
		fsPath: "t mutable = 1\nt = 2\nt\n",
	})
	assert.Empty(t, diagnostics)
}

func TestValidateModuleDocument(t *testing.T) {
	root, fsPath := splitRoot("/tmp/tarn-lsp-test/lib.tarn")
	diagnostics := validateDocument(root, fsPath, map[string]string{
		fsPath: "value public number = 1\n",
	})
	assert.Empty(t, diagnostics)
}

func TestValidateImportedModuleError(t *testing.T) {
	folder := t.TempDir()
	mainPath := filepath.Join(folder, "main.tarn")
	libPath := filepath.Join(folder, "lib.tarn")
	root, mainFS := splitRoot(mainPath)
	_, libFS := splitRoot(libPath)

	diagnostics := validateDocument(root, mainFS, map[string]string{
		mainFS: "lib = use \"./lib.tarn\"\nlib.value\n",
		libFS:  "value public string = 1\n",
	})
	require.Len(t, diagnostics, 1)
	assert.Equal(t, libPath, diagnostics[0].path)
	assert.Equal(t, 1, diagnostics[0].position.Line)
}

func TestFindDefinition(t *testing.T) {
	folder := t.TempDir()
	mainPath := filepath.Join(folder, "main.tarn")
	libPath := filepath.Join(folder, "lib.tarn")

	mainContent := "lib = use \"./lib.tarn\"\nx = 1\ny = x + lib.value\n"
	libContent := "value public number = 42\n"

	files := map[string]string{}
	_, mainFS := splitRoot(mainPath)
	_, libFS := splitRoot(libPath)
	files[mainFS] = mainContent
	files[libFS] = libContent

	// y = x + ... on line 3, cursor on x (character 5)
	location := findDefinition(mainPath, mainContent, LSPPosition{Line: 2, Character: 5}, files)
	require.NotNil(t, location)
	assert.Equal(t, pathToURI(mainPath), location.URI)
	assert.Equal(t, 1, location.Range.Start.Line)
	assert.Equal(t, 0, location.Range.Start.Character)

	// ... + lib.value on line 3, cursor on value (character 15)
	location = findDefinition(mainPath, mainContent, LSPPosition{Line: 2, Character: 15}, files)
	require.NotNil(t, location)
	assert.Equal(t, pathToURI(libPath), location.URI)
	assert.Equal(t, 0, location.Range.Start.Line)
	assert.Equal(t, 0, location.Range.Start.Character)

	// no definition on punctuation
	assert.Nil(t, findDefinition(mainPath, mainContent, LSPPosition{Line: 0, Character: 4}, files))
}

func TestFindDefinitionMethodField(t *testing.T) {
	content := "box record = [\n\tvalue number\n]\nadd method<b box -> number> = [b.value]\nb box = {value = 1}\nb::add()\n"
	mainPath := filepath.Join(t.TempDir(), "main.tarn")

	location := findDefinition(mainPath, content, LSPPosition{Line: 5, Character: 4}, map[string]string{})
	require.NotNil(t, location)
	assert.Equal(t, 3, location.Range.Start.Line)
}

func TestServerLifecycle(t *testing.T) {
	folder := t.TempDir()
	mainPath := filepath.Join(folder, "main.tarn")
	content := "x = 1\ny = nope\n"
	require.NoError(t, os.WriteFile(mainPath, []byte(content), 0o644))

	uri := pathToURI(mainPath)
	input := frame(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`) +
		frame(`{"jsonrpc":"2.0","method":"initialized","params":{}}`) +
		frame(`{"jsonrpc":"2.0","method":"textDocument/didOpen","params":{"textDocument":{"uri":"`+uri+`","languageId":"tarn","version":1,"text":"x = 1\ny = nope\n"}}}`) +
		frame(`{"jsonrpc":"2.0","id":2,"method":"textDocument/semanticTokens/full","params":{"textDocument":{"uri":"`+uri+`"}}}`) +
		frame(`{"jsonrpc":"2.0","id":3,"method":"shutdown","params":null}`) +
		frame(`{"jsonrpc":"2.0","method":"exit","params":null}`)

	var output strings.Builder
	require.NoError(t, Run(strings.NewReader(input), &output))
	assert.Contains(t, output.String(), "publishDiagnostics")
	assert.Contains(t, output.String(), "semanticTokensProvider")
	assert.Contains(t, output.String(), "variable is not defined")
}

func frame(payload string) string {
	return "Content-Length: " + strconv.Itoa(len(payload)) + "\r\n\r\n" + payload
}

func TestValidateTestDocument(t *testing.T) {
	root, testFS := splitRoot("/tmp/tarn-lsp-test/calc.test.tarn")
	_, moduleFS := splitRoot("/tmp/tarn-lsp-test/calc.tarn")

	files := map[string]string{
		testFS:   "match double(secret) [\n\t8 0\n\t_ 1\n]\n",
		moduleFS: "secret number = 4\ndouble function<n number -> number> = [n * 2]\n",
	}
	assert.Empty(t, validateDocument(root, testFS, files))

	files[testFS] = "missing\n0\n"
	diagnostics := validateDocument(root, testFS, files)
	require.Len(t, diagnostics, 1)
	assert.Contains(t, diagnostics[0].message, "variable is not defined")
}

func TestFindDefinitionInTestModule(t *testing.T) {
	folder := t.TempDir()
	testPath := filepath.Join(folder, "calc.test.tarn")
	modulePath := filepath.Join(folder, "calc.tarn")
	testContent := "double(secret)\n0\n"
	moduleContent := "secret number = 4\ndouble function<n number -> number> = [n * 2]\n"
	files := map[string]string{}
	_, testFS := splitRoot(testPath)
	_, moduleFS := splitRoot(modulePath)
	files[testFS] = testContent
	files[moduleFS] = moduleContent

	location := findDefinition(testPath, testContent, LSPPosition{Line: 0, Character: 2}, files)
	require.NotNil(t, location)
	assert.Equal(t, pathToURI(modulePath), location.URI)
	assert.Equal(t, 1, location.Range.Start.Line)

	location = findDefinition(testPath, testContent, LSPPosition{Line: 0, Character: 8}, files)
	require.NotNil(t, location)
	assert.Equal(t, pathToURI(modulePath), location.URI)
	assert.Equal(t, 0, location.Range.Start.Line)
}
