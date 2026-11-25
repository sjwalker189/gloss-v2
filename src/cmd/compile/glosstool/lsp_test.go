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
		{`fn paint(k Kind, n int) {}

fn main() {
	paint(Pu
}
`, "paint(Pu", "Pub", "Import"},
		{`fn want(n int, o Option<Kind>) {}

fn main() {
	want(1, Some(
}
`, "want(1, Some(", "Import", "Ok"},
		{`fn main() {
	var k Kind = I
	_ = k
}
`, "var k Kind = I", "Import", "Pub"},
		{`fn main() {
	k := Kind.Pub
	k = Pa
	_ = k
}
`, "k = Pa", "Package", "Pub"},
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
	var edit struct {
		Changes map[string][]struct{ NewText string }
	}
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
	if !strings.Contains(string(res), "fn fmt.println") {
		t.Errorf("hover on println = %s", res)
	}
}

// TestLSPTokensHintsSymbols checks semantic tokens, inlay hints,
// workspace symbols and the range of a diagnostic.
func TestLSPTokensHintsSymbols(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	const src = `package main

import "strings"

enum Kind {
	Pkg
	Fn
}

fn shout(s string) string { return strings.toUpper(s) }

fn apply(cond fn(int) bool) bool { return cond(1) }

struct Box {
	n int

	fn get() int { return self.n }
}

fn main() {
	k := Kind.Fn
	words := ["a", "b"]
	for i, w := range words {
		_, _, _ = i, w, k
	}
	_ = shout(undefinedName)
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

	// semantic tokens: strings is a namespace, s a parameter, Fn a variant
	res := c.call("textDocument/semanticTokens/full", map[string]any{"textDocument": doc})
	var st struct{ Data []int }
	json.Unmarshal(res, &st)
	lines := strings.Split(src, "\n")
	got := map[string]string{}
	count := map[string]int{}
	line, col := 0, 0
	for i := 0; i+5 <= len(st.Data); i += 5 {
		if st.Data[i] > 0 {
			col = 0
		}
		line += st.Data[i]
		col += st.Data[i+1]
		word := lines[line][col : col+st.Data[i+2]]
		got[word] = tokenTypes[st.Data[i+3]]
		count[word]++
	}
	// A called parameter keeps the editor's color of a call.
	if count["cond"] != 1 {
		t.Errorf("cond has %d tokens, want 1, its declaration", count["cond"])
	}
	// Only what syntax highlighting can't tell is sent.
	for word, want := range map[string]string{"strings": "namespace", "s": "parameter", "Kind": "", "shout": "", "words": "", "self": ""} {
		if got[word] != want {
			t.Errorf("token %s = %q, want %q (all: %v)", word, got[word], want, got)
		}
	}

	// Tokens asked for right after an edit are those of the new text:
	// with a line added above, strings is a line further down.
	edited := "// a new first line\n" + src
	c.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": uri, "version": 2}, "contentChanges": []any{map[string]any{"text": edited}}})
	res = c.call("textDocument/semanticTokens/full", map[string]any{"textDocument": doc})
	json.Unmarshal(res, &st)
	elines := strings.Split(edited, "\n")
	line, col = 0, 0
	for i := 0; i+5 <= len(st.Data); i += 5 {
		if st.Data[i] > 0 {
			col = 0
		}
		line += st.Data[i]
		col += st.Data[i+1]
		word := elines[line][col : col+st.Data[i+2]]
		if word != "strings" && word != "s" && word != "cond" {
			t.Errorf("after an edit, a token at %d:%d covers %q", line, col, word)
		}
	}
	c.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": uri, "version": 3}, "contentChanges": []any{map[string]any{"text": src}}})

	// inlay hints: k Kind, words []string, i int, w string
	res = c.call("textDocument/inlayHint", map[string]any{"textDocument": doc, "range": map[string]any{"start": map[string]any{"line": 0, "character": 0}, "end": map[string]any{"line": 30, "character": 0}}})
	for _, want := range []string{`" Kind"`, `" []string"`, `" int"`, `" string"`} {
		if !strings.Contains(string(res), want) {
			t.Errorf("inlay hints = %s, missing %s", res, want)
		}
	}

	// workspace symbols, from the documents' module
	res = c.call("workspace/symbol", map[string]any{"query": "sho"})
	if !strings.Contains(string(res), `"shout"`) || strings.Contains(string(res), `"main"`) {
		t.Errorf("workspace symbols for sho = %s", res)
	}
}

// TestLSPRenameAcrossPackages checks that references and rename of a pub
// function include its uses in another package of the program, which
// imports it relatively, and that files need no package clause.
func TestLSPRenameAcrossPackages(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".git"), 0o777) // the program's root
	os.MkdirAll(filepath.Join(dir, "util"), 0o777)
	const lib = "// A comment.\n\n// greet greets.\npub fn greet(name string) string { return \"hi \" + name }\n"
	const app = "import (\n\t\"fmt\"\n\n\t\"./util\"\n)\n\nfn main() {\n\tfmt.println(util.greet(\"a\"), util.greet(\"b\"))\n}\n"
	libPath := filepath.Join(dir, "util", "util.gl")
	os.WriteFile(libPath, []byte(lib), 0o666)
	os.WriteFile(filepath.Join(dir, "main.gl"), []byte(app), 0o666)
	uri := pathToURI(libPath)
	c := startLSP(t)
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "gloss", "version": 1, "text": lib}})
	pos := map[string]any{"line": 3, "character": 8}
	res := c.call("textDocument/references", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": pos, "context": map[string]any{"includeDeclaration": true}})
	var locs []location
	json.Unmarshal(res, &locs)
	if len(locs) != 3 {
		t.Errorf("references of greet = %s, want 3 (the declaration and two uses in main.gl)", res)
	}
	res = c.call("textDocument/rename", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": pos, "newName": "welcome"})
	var edit struct {
		Changes map[string][]struct{ NewText string }
	}
	json.Unmarshal(res, &edit)
	if n := len(edit.Changes[pathToURI(filepath.Join(dir, "main.gl"))]); n != 2 {
		t.Errorf("rename edits in main.gl = %d (%s), want 2", n, res)
	}
}

// TestLSPMemberCompletionMidEdit checks that completing self. in a method
// offers the methods declared after it: the line being typed must not
// make the parser swallow the closing brace and the declarations after it.
func TestLSPMemberCompletionMidEdit(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	for _, line := range []string{"\t\tself.", "\t\tself.pu", "\t\tfoo(self.", "\t\tif self.", "\t\tfor _, t := range self."} {
		src := "package main\n\nstruct Lexer {\n\tpos int\n\n\tmut fn first() {\n" + line + "\n\t}\n\n\tmut fn push(n int) {\n\t\tself.pos += n\n\t}\n\n\tfn later() int { return 1 }\n}\n"
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/m\n\ngo 1.27\n"), 0o666)
		path := filepath.Join(dir, "main.gl")
		os.WriteFile(path, []byte(src), 0o666)
		uri := pathToURI(path)
		c := startLSP(t)
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "gloss", "version": 1, "text": src}})
		res := c.call("textDocument/completion", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": map[string]any{"line": 6, "character": strings.LastIndex(line, ".") + 1}})
		var items []struct{ Label string }
		json.Unmarshal(res, &items)
		got := map[string]bool{}
		for _, it := range items {
			got[it.Label] = true
		}
		for _, want := range []string{"first", "push", "later", "pos"} {
			if !got[want] {
				t.Errorf("completion after %q: no %s in %v", line, want, items)
			}
		}
	}
}

func TestLSPOptionalChainCompletion(t *testing.T) {
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	for _, line := range []string{"\tu?.", "\tu?.na", "\t_ = u?.address?."} {
		src := "struct Address { city string }\n\nstruct User {\n\tname string\n\taddress ?*Address\n\n\tfn greet() string { return self.name }\n}\n\nfn f(u ?*User) {\n" + line + "\n}\n"
		dir := t.TempDir()
		os.Mkdir(filepath.Join(dir, ".git"), 0o777)
		path := filepath.Join(dir, "main.gl")
		os.WriteFile(path, []byte(src), 0o666)
		uri := pathToURI(path)
		c := startLSP(t)
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "gloss", "version": 1, "text": src}})
		res := c.call("textDocument/completion", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": map[string]any{"line": 10, "character": len(line)}})
		var items []struct{ Label string }
		json.Unmarshal(res, &items)
		got := map[string]bool{}
		for _, it := range items {
			got[it.Label] = true
		}
		want := []string{"name", "address", "greet"}
		switch {
		case strings.Contains(line, "address?."):
			want = []string{"city"}
		case strings.HasSuffix(line, "na"):
			want = []string{"name"}
		}
		for _, w := range want {
			if !got[w] {
				t.Errorf("completion after %q: no %s in %v", line, w, items)
			}
		}
	}
}
