// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements a language server for Gloss (the Language Server
// Protocol over standard input and output).

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A message is a JSON-RPC 2.0 request, response or notification.
type message struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method,omitempty"`
	Params  json.RawMessage  `json:"params,omitempty"`
	Result  any              `json:"result,omitempty"`
	Error   *rpcError        `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type lspRange struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type location struct {
	URI   string   `json:"uri"`
	Range lspRange `json:"range"`
}

type textDocumentPosition struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	Position position `json:"position"`
}

// A server is the state of the language server.
type server struct {
	out   *bufio.Writer
	outMu sync.Mutex

	mu       sync.Mutex
	docs     map[string]string    // open documents: path -> text
	checked  map[string]*pkgState // package directory -> last check
	timers   map[string]*time.Timer
	diagFor  map[string][]string // package directory -> files with diagnostics
	root     string              // the workspace's URI, from initialize
	shutdown bool
}

func runLSP(in io.Reader, out io.Writer) error {
	s := &server{
		out:     bufio.NewWriter(out),
		docs:    make(map[string]string),
		checked: make(map[string]*pkgState),
		timers:  make(map[string]*time.Timer),
		diagFor: make(map[string][]string),
	}
	r := bufio.NewReader(in)
	for {
		msg, err := readMessage(r)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if msg.Method == "exit" {
			return nil
		}
		s.handle(msg)
	}
}

func readMessage(r *bufio.Reader) (*message, error) {
	length := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if v, ok := strings.CutPrefix(line, "Content-Length:"); ok {
			length, err = strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return nil, err
			}
		}
	}
	if length < 0 {
		return nil, fmt.Errorf("missing Content-Length")
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	msg := new(message)
	if err := json.Unmarshal(body, msg); err != nil {
		return nil, err
	}
	return msg, nil
}

func (s *server) send(msg *message) {
	msg.JSONRPC = "2.0"
	body, err := json.Marshal(msg)
	if err != nil {
		return
	}
	s.outMu.Lock()
	defer s.outMu.Unlock()
	fmt.Fprintf(s.out, "Content-Length: %d\r\n\r\n", len(body))
	s.out.Write(body)
	s.out.Flush()
}

func (s *server) reply(id *json.RawMessage, result any) {
	if id == nil {
		return
	}
	if result == nil {
		result = json.RawMessage("null")
	}
	s.send(&message{ID: id, Result: result})
}

func (s *server) notify(method string, params any) {
	p, _ := json.Marshal(params)
	s.send(&message{Method: method, Params: p})
}

func (s *server) handle(msg *message) {
	// A bug in one request must not stop the server: answer it with an
	// error and carry on.
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "gloss lsp: %s: panic: %v\n%s", msg.Method, r, debug.Stack())
			if msg.ID != nil {
				s.send(&message{ID: msg.ID, Error: &rpcError{Code: -32603, Message: fmt.Sprintf("internal error: %v", r)}})
			}
		}
	}()
	switch msg.Method {
	case "initialize":
		var p struct {
			RootURI          string `json:"rootUri"`
			WorkspaceFolders []struct {
				URI string `json:"uri"`
			} `json:"workspaceFolders"`
		}
		json.Unmarshal(msg.Params, &p)
		s.mu.Lock()
		if s.root = p.RootURI; s.root == "" && len(p.WorkspaceFolders) > 0 {
			s.root = p.WorkspaceFolders[0].URI
		}
		s.mu.Unlock()
		s.reply(msg.ID, map[string]any{
			"capabilities": map[string]any{
				"textDocumentSync":           1, // full
				"hoverProvider":              true,
				"definitionProvider":         true,
				"documentFormattingProvider": true,
				"documentSymbolProvider":     true,
				"codeActionProvider": map[string]any{
					"codeActionKinds": []string{"quickfix", "source.organizeImports"},
				},
				"completionProvider": map[string]any{
					"triggerCharacters": []string{".", "("},
				},
				"referencesProvider":      true,
				"workspaceSymbolProvider": true,
				"inlayHintProvider":       true,
				"semanticTokensProvider": map[string]any{
					"legend": map[string]any{"tokenTypes": tokenTypes, "tokenModifiers": tokenModifiers},
					"full":   true,
				},
				"documentHighlightProvider": true,
				"renameProvider":            true,
				"signatureHelpProvider": map[string]any{
					"triggerCharacters":   []string{"(", ","},
					"retriggerCharacters": []string{","},
				},
			},
			"serverInfo": map[string]any{"name": "gloss", "version": "0.1"},
		})
	case "initialized":
	case "shutdown":
		s.shutdown = true
		s.reply(msg.ID, nil)
	case "textDocument/didOpen":
		var p struct {
			TextDocument struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"textDocument"`
		}
		json.Unmarshal(msg.Params, &p)
		s.setDoc(p.TextDocument.URI, p.TextDocument.Text, 0)
	case "textDocument/didChange":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			ContentChanges []struct {
				Text string `json:"text"`
			} `json:"contentChanges"`
		}
		json.Unmarshal(msg.Params, &p)
		if n := len(p.ContentChanges); n > 0 {
			s.setDoc(p.TextDocument.URI, p.ContentChanges[n-1].Text, 300*time.Millisecond)
		}
	case "textDocument/didSave":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		json.Unmarshal(msg.Params, &p)
		s.schedule(filepath.Dir(uriToPath(p.TextDocument.URI)), 0)
	case "textDocument/didClose":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		json.Unmarshal(msg.Params, &p)
		s.mu.Lock()
		delete(s.docs, uriToPath(p.TextDocument.URI))
		s.mu.Unlock()
	case "textDocument/hover", "textDocument/definition", "textDocument/completion",
		"textDocument/references", "textDocument/documentHighlight", "textDocument/rename",
		"textDocument/signatureHelp":
		var p struct {
			textDocumentPosition
			NewName string `json:"newName"`
			Context struct {
				IncludeDeclaration bool `json:"includeDeclaration"`
			} `json:"context"`
		}
		json.Unmarshal(msg.Params, &p)
		path := uriToPath(p.TextDocument.URI)
		pos := s.fromProtocol(path, p.Position)
		switch msg.Method {
		case "textDocument/hover":
			s.reply(msg.ID, s.hover(path, pos))
		case "textDocument/definition":
			s.reply(msg.ID, s.definition(path, pos))
		case "textDocument/completion":
			s.reply(msg.ID, s.completion(path, pos))
		case "textDocument/references":
			s.reply(msg.ID, s.references(path, pos, p.Context.IncludeDeclaration))
		case "textDocument/documentHighlight":
			s.reply(msg.ID, s.highlights(path, pos))
		case "textDocument/signatureHelp":
			s.reply(msg.ID, s.signatureHelp(path, pos))
		case "textDocument/rename":
			edit, err := s.rename(path, pos, p.NewName)
			if err != nil {
				s.send(&message{ID: msg.ID, Error: &rpcError{Code: -32803, Message: err.Error()}})
			} else {
				s.reply(msg.ID, edit)
			}
		}
	case "textDocument/formatting":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		json.Unmarshal(msg.Params, &p)
		s.reply(msg.ID, s.format(uriToPath(p.TextDocument.URI)))
	case "textDocument/codeAction":
		s.reply(msg.ID, s.codeAction(msg.Params))
	case "textDocument/semanticTokens/full":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		json.Unmarshal(msg.Params, &p)
		s.reply(msg.ID, s.semanticTokens(uriToPath(p.TextDocument.URI)))
	case "textDocument/inlayHint":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Range lspRange `json:"range"`
		}
		json.Unmarshal(msg.Params, &p)
		s.reply(msg.ID, s.inlayHints(uriToPath(p.TextDocument.URI), p.Range.Start.Line, p.Range.End.Line))
	case "workspace/symbol":
		var p struct {
			Query string `json:"query"`
		}
		json.Unmarshal(msg.Params, &p)
		s.reply(msg.ID, s.workspaceSymbols(p.Query))
	case "textDocument/documentSymbol":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		json.Unmarshal(msg.Params, &p)
		s.reply(msg.ID, s.symbols(uriToPath(p.TextDocument.URI)))
	default:
		if msg.ID != nil && msg.Method != "" {
			s.send(&message{ID: msg.ID, Error: &rpcError{Code: -32601, Message: "method not supported: " + msg.Method}})
		}
	}
}

// setDoc records the text of the open document uri and schedules a check
// of its package after delay.
func (s *server) setDoc(uri, text string, delay time.Duration) {
	path := uriToPath(uri)
	s.mu.Lock()
	s.docs[path] = text
	s.mu.Unlock()
	s.schedule(filepath.Dir(path), delay)
}

// schedule (re)checks the package in dir after delay.
func (s *server) schedule(dir string, delay time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t := s.timers[dir]; t != nil {
		t.Stop()
	}
	s.timers[dir] = time.AfterFunc(delay, func() { s.check(dir) })
}

// text returns the current text of the file path: the open document's, or
// the file's on disk.
func (s *server) text(path string) (string, bool) {
	s.mu.Lock()
	t, ok := s.docs[path]
	s.mu.Unlock()
	if ok {
		return t, true
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return string(b), true
}

// check type-checks the package in dir and publishes its diagnostics.
func (s *server) check(dir string) {
	ps := s.checkPackage(dir)
	s.mu.Lock()
	s.checked[dir] = ps
	old := s.diagFor[dir]
	s.mu.Unlock()

	byFile := make(map[string][]map[string]any)
	for _, d := range ps.diags {
		severity := 1 // error
		if d.warning {
			severity = 2
		}
		byFile[d.file] = append(byFile[d.file], map[string]any{
			"range":    ps.toProtocol(d.file, position{d.line, d.col}, ps.tokenLen(d.file, d.line, d.col)),
			"severity": severity,
			"source":   "gloss",
			"message":  d.msg,
		})
	}
	var files []string
	for _, f := range ps.files {
		files = append(files, f)
	}
	for _, f := range old {
		if _, ok := byFile[f]; !ok {
			byFile[f] = nil
		}
	}
	for _, f := range files {
		if _, ok := byFile[f]; !ok {
			byFile[f] = nil
		}
	}
	var reported []string
	for f, diags := range byFile {
		if diags == nil {
			diags = []map[string]any{}
		}
		s.notify("textDocument/publishDiagnostics", map[string]any{
			"uri":         pathToURI(f),
			"diagnostics": diags,
		})
		reported = append(reported, f)
	}
	s.mu.Lock()
	s.diagFor[dir] = reported
	s.mu.Unlock()
}

// state returns the last check of the package of path, checking it now if
// it was not checked yet.
func (s *server) state(path string) *pkgState {
	dir := filepath.Dir(path)
	s.mu.Lock()
	ps := s.checked[dir]
	s.mu.Unlock()
	if ps == nil {
		s.check(dir)
		s.mu.Lock()
		ps = s.checked[dir]
		s.mu.Unlock()
	}
	return ps
}

func (s *server) format(path string) any {
	text, ok := s.text(path)
	if !ok {
		return nil
	}
	out, err := formatSource([]byte(text))
	if err != nil || string(out) == text {
		return []any{}
	}
	lines := strings.Count(text, "\n") + 1
	return []any{map[string]any{
		"range":   lspRange{position{0, 0}, position{lines, 0}},
		"newText": string(out),
	}}
}

func uriToPath(uri string) string {
	if u, err := url.Parse(uri); err == nil && u.Scheme == "file" {
		return filepath.Clean(u.Path)
	}
	return uri
}

func pathToURI(path string) string {
	return (&url.URL{Scheme: "file", Path: path}).String()
}
