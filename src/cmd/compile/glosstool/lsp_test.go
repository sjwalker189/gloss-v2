// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bufio"
	"cmd/compile/internal/types2"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lspClient drives runLSP over pipes.
type lspClient struct {
	t   *testing.T
	in  *io.PipeWriter
	out *bufio.Reader
	id  int
}

func startLSP(t *testing.T) *lspClient {
	types2.GlossSyntax = true // as main sets it
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	go func() {
		runLSP(inR, outW)
		outW.Close()
	}()
	c := &lspClient{t: t, in: inW, out: bufio.NewReader(outR)}
	t.Cleanup(func() { c.notify("exit", nil); inW.Close() })
	c.call("initialize", map[string]any{"capabilities": map[string]any{}})
	return c
}

func (c *lspClient) send(m map[string]any) {
	m["jsonrpc"] = "2.0"
	b, _ := json.Marshal(m)
	io.WriteString(c.in, "Content-Length: "+itoa(len(b))+"\r\n\r\n")
	c.in.Write(b)
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func (c *lspClient) notify(method string, params any) {
	c.send(map[string]any{"method": method, "params": params})
}

// call sends a request and returns its result, skipping notifications.
func (c *lspClient) call(method string, params any) json.RawMessage {
	c.id++
	c.send(map[string]any{"id": c.id, "method": method, "params": params})
	for {
		msg, err := readMessage(c.out)
		if err != nil {
			c.t.Fatalf("%s: %v", method, err)
		}
		if msg.ID != nil && string(*msg.ID) == itoa(c.id) {
			if msg.Error != nil {
				c.t.Fatalf("%s: %s", method, msg.Error.Message)
			}
			b, _ := json.Marshal(msg.Result)
			return b
		}
	}
}

const lspSrc = `package main

import (
	"fmt"
	"os"
)

struct Pending {}
struct Connected {}
struct Closed {}

struct Server<T any> {
	state T

	fn connect() Server<Connected> { return Server<Connected>(...self) }

	fn stop() Server<Closed> { return Server<Closed>(...self) }
}
enum Op {
	Add
	Sub
}

fn apply(o Op) int {
	return switch o {
	case Add: 1
	}
}

struct Idle {}
struct Ready { n int }

type Phase = Idle | Ready

struct Job<T Phase> {
	state T

	mut fn describe() string {
		return switch typeof(self.state) {
		case Idle: "idle"
		case Ready: ` + "`" + `ready ${self.state.n}` + "`" + `
		}
	}
}

fn main() {
	ch := chan[int](1)
	ch.send(1)
	srv := Server<Pending>()
	srv := srv.connect()
	srv.stop()
	fmt.println(apply(Add), strings.repeat("x", 2))
}
`

func TestLSP(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/lsptest\n\ngo 1.27\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "main.gl")
	if err := os.WriteFile(path, []byte(lspSrc), 0o666); err != nil {
		t.Fatal(err)
	}
	uri := pathToURI(path)
	c := startLSP(t)
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "gloss", "version": 1, "text": lspSrc}})

	lines := strings.Split(lspSrc, "\n")
	at := func(needle string) map[string]any {
		for i, l := range lines {
			if j := strings.Index(l, needle); j >= 0 {
				return map[string]any{"line": i, "character": j + len(needle)}
			}
		}
		t.Fatalf("no %q in source", needle)
		return nil
	}
	doc := map[string]any{"uri": uri}

	t.Run("completion", func(t *testing.T) {
		for needle, want := range map[string]string{"srv := srv.": "connect", "\tsrv.": "stop", "\tch.": "receive"} {
			res := c.call("textDocument/completion", map[string]any{"textDocument": doc, "position": at(needle)})
			var items []struct{ Label, Detail string }
			json.Unmarshal(res, &items)
			var labels []string
			for _, it := range items {
				labels = append(labels, it.Label)
			}
			if !strings.Contains(strings.Join(labels, " "), want) {
				t.Errorf("completion after %q = %v, want %s", needle, labels, want)
			}
		}
	})

	t.Run("hover", func(t *testing.T) {
		res := c.call("textDocument/hover", map[string]any{"textDocument": doc, "position": at("srv.conn")})
		var h struct{ Contents struct{ Value string } }
		json.Unmarshal(res, &h)
		if want := "connect() Server<Connected>"; !strings.Contains(h.Contents.Value, want) {
			t.Errorf("hover = %s, want %s", h.Contents.Value, want)
		}
	})

	t.Run("typeof", func(t *testing.T) {
		kw := at("switch typeof(self.st")
		kw["character"] = kw["character"].(int) - 10 // on typeof
		for _, tc := range []struct {
			pos  map[string]any
			want string
		}{
			{kw, "switch typeof(x)"},
			{at("typeof(self.st"), "field state T"},
			{at("${self.st"), "var self.state Ready"},
		} {
			res := c.call("textDocument/hover", map[string]any{"textDocument": doc, "position": tc.pos})
			if !strings.Contains(string(res), tc.want) {
				t.Errorf("hover at %v = %s, want %s", tc.pos, res, tc.want)
			}
		}
	})

	t.Run("gloss names", func(t *testing.T) {
		res := c.call("textDocument/completion", map[string]any{"textDocument": doc, "position": at("fmt.")})
		if s := string(res); !strings.Contains(s, `"println"`) || strings.Contains(s, `"Println"`) {
			t.Errorf("completion after fmt. = %.300s, want println, not Println", s)
		}
	})

	t.Run("definition", func(t *testing.T) {
		res := c.call("textDocument/definition", map[string]any{"textDocument": doc, "position": at("srv.sto")})
		var loc location
		json.Unmarshal(res, &loc)
		if loc.Range.Start.Line != 16 {
			t.Errorf("definition = %s, want 0-based line 16 (stop)", res)
		}
	})

	t.Run("codeAction", func(t *testing.T) {
		res := c.call("textDocument/codeAction", map[string]any{
			"textDocument": doc,
			"range":        map[string]any{"start": map[string]any{"line": 0, "character": 0}, "end": map[string]any{"line": len(lines), "character": 0}},
			"context":      map[string]any{"diagnostics": []any{}},
		})
		for _, want := range []string{"Add missing case Sub", `Add import \"strings\"`, `Remove unused import \"os\"`, "Organize imports"} {
			if !strings.Contains(string(res), want) {
				t.Errorf("code actions = %s, missing %s", res, want)
			}
		}
	})
}

const lspMatchSrc = `package main

import "fmt"

enum Cause {
	NotFound
	Gone
}

enum Error {
	Missing
	Wrapped(Cause, string)
}

fn request() Result<void, Error> { return Err(Missing) }

fn main() {
	match request() {
		Ok() => fmt.println("ok"),
		Err(Wrapped(N
		E
	}
	switch request() {
	case Er
	}
}

`

// TestLSPPatternCompletion checks that completion in the pattern of a
// match or switch arm offers the variants of the type expected there.
func TestLSPPatternCompletion(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/m\n\ngo 1.27\n"), 0o666)
	path := filepath.Join(dir, "main.gl")
	os.WriteFile(path, []byte(lspMatchSrc), 0o666)
	uri := pathToURI(path)
	c := startLSP(t)
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "gloss", "version": 1, "text": lspMatchSrc}})
	lines := strings.Split(lspMatchSrc, "\n")
	for _, tc := range []struct{ needle, want, not string }{
		{"Err(Wrapped(N", "NotFound", "Missing"}, // the first element of Wrapped, a Cause
		{"\t\tE", "Err", "Missing"},              // an arm of the Result
		{"case Er", "Err", "Error"},
	} {
		var pos map[string]any
		for i, l := range lines {
			if strings.HasSuffix(l, tc.needle) {
				pos = map[string]any{"line": i, "character": len(l)}
			}
		}
		res := c.call("textDocument/completion", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": pos})
		var items []struct{ Label string }
		json.Unmarshal(res, &items)
		var labels []string
		for _, it := range items {
			labels = append(labels, it.Label)
		}
		got := " " + strings.Join(labels, " ") + " "
		if !strings.Contains(got, " "+tc.want+" ") || strings.Contains(got, " "+tc.not+" ") {
			t.Errorf("completion after %q = %v, want %s and not %s", tc.needle, labels, tc.want, tc.not)
		}
	}
}

// TestLSPValueCompletion checks that completion where an enum value is
// expected, as in return Some(| in a function returning Option<Kind>,
// offers the variants of the type expected first. Each source has the one
// incomplete line being written.
func TestLSPValueCompletion(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	const head = `package main

enum Kind {
	Package
	Import
	Pub
}

`
	for _, tc := range []struct{ src, needle, want, not string }{
		{`fn keyword(text string) Option<Kind> {
	return match text {
		"package" => Some(Package)
		"import" => Some(
		_ => None
	}
}
`, `"import" => Some(`, "Import", "Ok"},
		{`fn keyword(text string) Option<Kind> {
	return match text {
		"pub" => Some(Pu
		_ => None
	}
}
`, `"pub" => Some(Pu`, "Pub", "Package"},
		{`fn first() Option<Kind> {
	return Some(Im
}
`, "return Some(Im", "Import", "Pub"},
		{`fn first() Option<Kind> {
	return N
}
`, "return N", "None", "Some"},
	} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/m\n\ngo 1.27\n"), 0o666)
		src := head + tc.src
		path := filepath.Join(dir, "main.gl")
		os.WriteFile(path, []byte(src), 0o666)
		uri := pathToURI(path)
		c := startLSP(t)
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "gloss", "version": 1, "text": src}})
		var pos map[string]any
		for i, l := range strings.Split(src, "\n") {
			if strings.HasSuffix(l, tc.needle) {
				pos = map[string]any{"line": i, "character": len(l)}
			}
		}
		res := c.call("textDocument/completion", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": pos})
		var items []struct{ Label, SortText string }
		json.Unmarshal(res, &items)
		var variants []string
		for _, it := range items {
			if it.SortText != "" {
				variants = append(variants, it.Label)
			}
		}
		got := " " + strings.Join(variants, " ") + " "
		if !strings.Contains(got, " "+tc.want+" ") || strings.Contains(got, " "+tc.not+" ") {
			t.Errorf("completion after %q: variants %v, want %s and not %s", tc.needle, variants, tc.want, tc.not)
		}
	}
}

// TestLSPHoverDocs checks that hover shows the documentation of builtins
// and the doc comments of declarations.
func TestLSPHoverDocs(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	const src = `package main

// double returns twice x.
fn double(x int) int { return x * 2 }

fn main() {
	m := make(map<string, int>)
	s := inspect(m)
	c := clone m
	var v void = void()
	_, _, _ = s, c, v
	_ = double(len(s))
	_ = Some(1)
}
`
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/m\n\ngo 1.27\n"), 0o666)
	path := filepath.Join(dir, "main.gl")
	os.WriteFile(path, []byte(src), 0o666)
	uri := pathToURI(path)
	c := startLSP(t)
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "gloss", "version": 1, "text": src}})
	lines := strings.Split(src, "\n")
	for _, tc := range []struct{ needle, want string }{
		{"make(", "Makes a slice, map or channel"},
		{"inspect(", "in Gloss syntax"},
		{"clone m", "deep copy"},
		{"var v void", "unit type"},
		{"len(", "The length of v"},
		{"double(len", "double returns twice x."},
		{"Some(", "Some returns the Option holding v."},
	} {
		var pos map[string]any
		for i, l := range lines {
			if j := strings.Index(l, tc.needle); j >= 0 {
				pos = map[string]any{"line": i, "character": j + 1}
				if tc.needle == "var v void" {
					pos["character"] = j + len("var v v")
				}
				break
			}
		}
		res := c.call("textDocument/hover", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": pos})
		var h struct{ Contents struct{ Value string } }
		json.Unmarshal(res, &h)
		if !strings.Contains(h.Contents.Value, tc.want) {
			t.Errorf("hover on %q = %q, want %q", tc.needle, h.Contents.Value, tc.want)
		}
	}
}

// TestLSPNavigation checks references, document highlights, rename,
// signature help, hover on a Go function called by its Gloss name, and
// UTF-16 columns.
func TestLSPNavigation(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	const src = `package main

import "fmt"

// total adds a and b.
fn total(a int, b int) int { return a + b }

fn main() {
	n := total(1, 2)
	s := "héllo→" + fmt.sprint(total(n, n))
	fmt.println(s, n)
}
`
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/m\n\ngo 1.27\n"), 0o666)
	path := filepath.Join(dir, "main.gl")
	os.WriteFile(path, []byte(src), 0o666)
	uri := pathToURI(path)
	c := startLSP(t)
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "gloss", "version": 1, "text": src}})
	doc := map[string]any{"uri": uri}
	pos := func(line, char int) map[string]any { return map[string]any{"line": line, "character": char} }

	// references of total, from its use on line 8
	res := c.call("textDocument/references", map[string]any{"textDocument": doc, "position": pos(8, 7), "context": map[string]any{"includeDeclaration": true}})
	var locs []location
	json.Unmarshal(res, &locs)
	if len(locs) != 3 {
		t.Errorf("references of total = %s, want 3", res)
	}
	// The use after "héllo→" is at UTF-16 column 28: é and → are one
	// code unit each, but 2 and 3 bytes.
	found := false
	for _, l := range locs {
		if l.Range.Start.Line == 9 && l.Range.Start.Character == 28 && l.Range.End.Character == 33 {
			found = true
		}
	}
	if !found {
		t.Errorf("references of total = %s, want one at 9:28-33 (UTF-16)", res)
	}

	res = c.call("textDocument/documentHighlight", map[string]any{"textDocument": doc, "position": pos(8, 1)})
	var hs []struct{ Kind int }
	json.Unmarshal(res, &hs)
	if len(hs) != 4 {
		t.Errorf("highlights of n = %s, want 4", res)
	}

	res = c.call("textDocument/rename", map[string]any{"textDocument": doc, "position": pos(5, 4), "newName": "sum"})
	var edit struct{ Changes map[string][]struct{ NewText string } }
	json.Unmarshal(res, &edit)
	if len(edit.Changes[uri]) != 3 {
		t.Errorf("rename total = %s, want 3 edits", res)
	}

	// signature help in total(n, |n) at UTF-16 column 35
	res = c.call("textDocument/signatureHelp", map[string]any{"textDocument": doc, "position": pos(9, 36)})
	var sh struct {
		Signatures []struct {
			Label         string
			Documentation struct{ Value string }
		}
		ActiveParameter int
	}
	json.Unmarshal(res, &sh)
	if len(sh.Signatures) != 1 || sh.Signatures[0].Label != "total(a int, b int) int" || sh.ActiveParameter != 1 || !strings.Contains(sh.Signatures[0].Documentation.Value, "total adds") {
		t.Errorf("signature help = %s", res)
	}

	// hover on fmt.println, which is Go's Println
	res = c.call("textDocument/hover", map[string]any{"textDocument": doc, "position": pos(10, 7)})
	if !strings.Contains(string(res), "Println") {
		t.Errorf("hover on println = %s", res)
	}
}
