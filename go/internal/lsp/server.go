package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type diagnosticJSON struct {
	Range    LSPRange `json:"range"`
	Severity int      `json:"severity"`
	Source   string   `json:"source"`
	Message  string   `json:"message"`
}

type publishDiagnosticsParams struct {
	URI         string           `json:"uri"`
	Diagnostics []diagnosticJSON `json:"diagnostics"`
}

type Server struct {
	reader    *bufio.Reader
	writer    io.Writer
	writeMu   sync.Mutex
	docs      map[string]string
	published map[string]bool
	shutdown  bool
}

func Run(in io.Reader, out io.Writer) error {
	server := &Server{
		reader:    bufio.NewReader(in),
		writer:    out,
		docs:      map[string]string{},
		published: map[string]bool{},
	}
	for {
		body, err := readMessage(server.reader)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}

		var msg rpcMessage
		if err := json.Unmarshal(body, &msg); err != nil {
			return err
		}

		stop := server.handle(msg)
		if stop {
			return nil
		}
	}
}

func readMessage(reader *bufio.Reader) ([]byte, error) {
	length := -1
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && line == "" {
				return nil, io.EOF
			}
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(key), "content-length") {
			parsed, err := strconv.Atoi(strings.TrimSpace(value))
			if err != nil {
				return nil, err
			}
			length = parsed
		}
	}
	if length < 0 {
		return nil, errors.New("missing Content-Length header")
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}
	return body, nil
}

func (s *Server) send(value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := fmt.Fprintf(s.writer, "Content-Length: %d\r\n\r\n", len(data)); err != nil {
		return err
	}
	_, err = s.writer.Write(data)
	return err
}

func (s *Server) respond(id json.RawMessage, result any, rpcErr *rpcError) {
	response := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
	}
	if rpcErr != nil {
		response["error"] = rpcErr
	} else {
		response["result"] = result
	}
	if err := s.send(response); err != nil {
		fmt.Fprintln(os.Stderr, "tarn-lsp:", err)
	}
}

func (s *Server) notify(method string, params any) {
	err := s.send(map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "tarn-lsp:", err)
	}
}

func (s *Server) handle(msg rpcMessage) bool {
	hasID := len(msg.ID) != 0
	var result any
	var rpcErr *rpcError
	stop := false

	switch msg.Method {
	case "initialize":
		result = map[string]any{
			"capabilities": map[string]any{
				"textDocumentSync":   1,
				"definitionProvider": true,
				"semanticTokensProvider": map[string]any{
					"legend": map[string]any{
						"tokenTypes":     semanticTokenTypes,
						"tokenModifiers": []string{},
					},
					"full": true,
				},
			},
			"serverInfo": map[string]any{
				"name":    "tarn-lsp",
				"version": "0.1.0",
			},
		}
	case "initialized":
	case "shutdown":
		s.shutdown = true
	case "exit":
		stop = true
	case "textDocument/didOpen":
		rpcErr = s.handleDidOpen(msg.Params)
	case "textDocument/didChange":
		rpcErr = s.handleDidChange(msg.Params)
	case "textDocument/didClose":
		rpcErr = s.handleDidClose(msg.Params)
	case "textDocument/didSave":
	case "textDocument/definition":
		result, rpcErr = s.handleDefinition(msg.Params)
	case "textDocument/semanticTokens/full":
		result, rpcErr = s.handleSemanticTokens(msg.Params)
	default:
		if hasID {
			rpcErr = &rpcError{Code: -32601, Message: "method not found: " + msg.Method}
		}
	}

	if hasID && !stop {
		s.respond(msg.ID, result, rpcErr)
	}
	return stop
}

func (s *Server) handleDidOpen(raw json.RawMessage) *rpcError {
	var params struct {
		TextDocument struct {
			URI  string `json:"uri"`
			Text string `json:"text"`
		} `json:"textDocument"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return &rpcError{Code: -32602, Message: err.Error()}
	}
	path := uriToPath(params.TextDocument.URI)
	s.docs[path] = params.TextDocument.Text
	s.validateAll()
	return nil
}

func (s *Server) handleDidChange(raw json.RawMessage) *rpcError {
	var params struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		ContentChanges []struct {
			Text string `json:"text"`
		} `json:"contentChanges"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return &rpcError{Code: -32602, Message: err.Error()}
	}
	path := uriToPath(params.TextDocument.URI)
	if len(params.ContentChanges) > 0 {
		s.docs[path] = params.ContentChanges[len(params.ContentChanges)-1].Text
	}
	s.validateAll()
	return nil
}

func (s *Server) handleDidClose(raw json.RawMessage) *rpcError {
	var params struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return &rpcError{Code: -32602, Message: err.Error()}
	}
	delete(s.docs, uriToPath(params.TextDocument.URI))
	s.validateAll()
	return nil
}

func (s *Server) handleDefinition(raw json.RawMessage) (any, *rpcError) {
	var params struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
		Position LSPPosition `json:"position"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, &rpcError{Code: -32602, Message: err.Error()}
	}
	path := uriToPath(params.TextDocument.URI)
	content, ok := s.docs[path]
	if !ok {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, nil
		}
		content = string(data)
	}
	files := s.overlayFilesFor(path)
	location := findDefinition(path, content, params.Position, files)
	if location == nil {
		return nil, nil
	}
	return location, nil
}

func (s *Server) handleSemanticTokens(raw json.RawMessage) (any, *rpcError) {
	var params struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, &rpcError{Code: -32602, Message: err.Error()}
	}
	path := uriToPath(params.TextDocument.URI)
	content, ok := s.docs[path]
	if !ok {
		data, err := os.ReadFile(path)
		if err != nil {
			return map[string]any{"data": []int{}}, nil
		}
		content = string(data)
	}
	companion := ""
	if companionPath, ok := companionModulePath(path); ok {
		companion = readFileContent(companionPath, s.overlayFilesFor(path))
	}
	return map[string]any{"data": semanticTokensWithCompanion(content, companion)}, nil
}

func (s *Server) overlayFilesFor(absPath string) map[string]string {
	root, _ := splitRoot(absPath)
	files := map[string]string{}
	for path, content := range s.docs {
		docRoot, fsPath := splitRoot(path)
		if docRoot == root {
			files[fsPath] = content
		}
	}
	return files
}

func (s *Server) validateAll() {
	allDiagnostics := map[string][]diagnosticJSON{}

	for absPath := range s.docs {
		root, fsPath := splitRoot(absPath)
		files := s.overlayFilesFor(absPath)
		diagnostics := validateDocument(root, fsPath, files)
		for _, d := range diagnostics {
			uri := pathToURI(d.path)
			content := readFileContent(d.path, files)
			diag := diagnosticJSON{
				Range:    diagnosticRange(content, d),
				Severity: 1,
				Source:   "tarn",
				Message:  d.message,
			}
			duplicate := false
			for _, existing := range allDiagnostics[uri] {
				if existing.Range == diag.Range && existing.Message == diag.Message {
					duplicate = true
					break
				}
			}
			if !duplicate {
				allDiagnostics[uri] = append(allDiagnostics[uri], diag)
			}
		}
	}

	for uri, diagnostics := range allDiagnostics {
		if len(diagnostics) == 0 {
			continue
		}
		s.notify("textDocument/publishDiagnostics", publishDiagnosticsParams{
			URI:         uri,
			Diagnostics: diagnostics,
		})
		s.published[uri] = true
	}

	for uri := range s.published {
		if len(allDiagnostics[uri]) == 0 {
			s.notify("textDocument/publishDiagnostics", publishDiagnosticsParams{
				URI:         uri,
				Diagnostics: []diagnosticJSON{},
			})
			delete(s.published, uri)
		}
	}
}

func uriToPath(uri string) string {
	parsed, err := url.Parse(uri)
	if err != nil {
		return filepath.Clean(uri)
	}
	path := parsed.Path
	if path == "" {
		path = parsed.Opaque
	}
	if runtime.GOOS == "windows" && strings.HasPrefix(path, "/") && len(path) >= 3 && path[2] == ':' {
		path = path[1:]
	}
	return filepath.Clean(filepath.FromSlash(path))
}

func pathToURI(absPath string) string {
	path := filepath.ToSlash(filepath.Clean(absPath))
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}
