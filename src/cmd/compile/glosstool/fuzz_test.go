// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"cmd/compile/internal/base"
	"cmd/compile/internal/syntax"
)

// TestFuzzLSP mutates Gloss programs the way editing does (truncating
// them, cutting lines, deleting, duplicating and inserting tokens) and
// runs the language server's checker, formatter and requests on each
// mutant, at many positions. Any panic is a bug; so is a formatting that
// changes the tokens or isn't idempotent.
//
// It runs only when GLOSS_FUZZ is set to the number of mutants, as in
// GLOSS_FUZZ=2000 go test -run TestFuzzLSP. GLOSS_FUZZ_SEED picks the
// random seed and GLOSS_FUZZ_OUT a directory for the failing mutants.
func TestFuzzLSP(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("GLOSS_FUZZ"))
	if n == 0 {
		t.Skip("set GLOSS_FUZZ to the number of mutants")
	}
	if _, err := os.Stat(filepath.Join(goroot(), "bin", "gloss")); err != nil {
		t.Skip("needs the built gloss toolchain")
	}
	base.Flag.LowerH = 1 // fatal errors panic, as in the server
	seed, _ := strconv.ParseInt(os.Getenv("GLOSS_FUZZ_SEED"), 10, 64)
	rng := rand.New(rand.NewSource(seed))
	out := os.Getenv("GLOSS_FUZZ_OUT")

	var seeds []string
	for _, pat := range []string{"doc/byexample/examples/*/*.gl", "test/gloss/*.gl"} {
		m, _ := filepath.Glob(filepath.Join(goroot(), pat))
		seeds = append(seeds, m...)
	}
	sort.Strings(seeds)
	var srcs []string
	for _, f := range seeds {
		b, err := os.ReadFile(f)
		if err == nil && !bytes.Contains(b, []byte("// skip")) && !bytes.Contains(b, []byte("// errorcheck")) {
			srcs = append(srcs, string(b))
		}
	}

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module example.com/fuzz\n\ngo 1.27\n"), 0o666)
	path := filepath.Join(dir, "main.gl")

	bugs := make(map[string]int) // by first frame of the stack
	report := func(what, src string, r any, stack []byte) {
		key := what + ": " + firstFrame(stack)
		bugs[key]++
		if bugs[key] > 1 {
			return
		}
		t.Errorf("%s: panic: %v\n%s", key, r, stack)
		if out != "" {
			name := filepath.Join(out, fmt.Sprintf("bug%d.gl", len(bugs)))
			os.WriteFile(name, []byte(src), 0o666)
			t.Logf("mutant written to %s", name)
		}
	}
	try := func(what, src string, f func()) {
		defer func() {
			if r := recover(); r != nil {
				report(what, src, r, debug.Stack())
			}
		}()
		f()
	}

	for i := 0; i < n; i++ {
		src := mutate(rng, srcs[rng.Intn(len(srcs))])
		if out != "" {
			// The mutant being run, for a run killed by a hang.
			os.WriteFile(filepath.Join(out, "current.gl"), []byte(src), 0o666)
		}
		// A mutant that takes this long hangs: fail with its source.
		watchdog := time.AfterFunc(30*time.Second, func() {
			panic(fmt.Sprintf("a mutant hangs the checker or a request (in GLOSS_FUZZ_OUT/current.gl):\n%s", src))
		})

		try("format", src, func() {
			got, err := syntax.FormatGloss([]byte(src))
			if err != nil {
				return
			}
			if a, b := tokens(src), tokens(string(got)); a != b {
				t.Errorf("format changed the tokens of:\n%s\ngot:\n%s", src, got)
			}
			if again, _ := syntax.FormatGloss(got); !bytes.Equal(again, got) {
				t.Errorf("format not idempotent on:\n%s\nfirst:\n%s\nsecond:\n%s", src, got, again)
			}
		})

		s := &server{out: bufio.NewWriter(io.Discard), docs: map[string]string{path: src}, checked: map[string]*pkgState{}, timers: map[string]*time.Timer{}, diagFor: map[string][]string{}}
		checkPanicHook = func(r any, stack []byte) { report("check", src, r, stack) }
		var ps *pkgState
		try("check", src, func() {
			ps = s.checkPackage(dir)
			s.checked[dir] = ps
		})
		if ps == nil {
			continue
		}
		lines := strings.Split(src, "\n")
		uri := pathToURI(path)
		for k := 0; k < 12; k++ {
			l := rng.Intn(len(lines))
			p := position{l, rng.Intn(len(lines[l]) + 1)}
			try("hover", src, func() { s.hover(path, p) })
			try("definition", src, func() { s.definition(path, p) })
			try("highlights", src, func() { s.highlights(path, p) })
			try("signatureHelp", src, func() { s.signatureHelp(path, p) })
			if k < 2 {
				try("completion", src, func() { s.completion(path, p) })
				try("references", src, func() { s.references(path, p, true) })
				try("rename", src, func() { s.rename(path, p, "renamed") })
			}
		}
		try("symbols", src, func() { s.symbols(path) })
		try("semanticTokens", src, func() { s.semanticTokens(path) })
		try("inlayHints", src, func() { s.inlayHints(path, 0, len(lines)) })
		try("codeAction", src, func() {
			params, _ := json.Marshal(map[string]any{
				"textDocument": map[string]any{"uri": uri},
				"range":        lspRange{position{0, 0}, position{len(lines), 0}},
				"context":      map[string]any{"diagnostics": []any{}},
			})
			s.codeAction(params)
		})
		watchdog.Stop()
	}
	for k, c := range bugs {
		t.Logf("%d× %s", c, k)
	}
}

// mutate returns src changed as editing changes it.
func mutate(rng *rand.Rand, src string) string {
	toks := tokenList(src)
	for range 1 + rng.Intn(3) {
		lines := strings.Split(src, "\n")
		switch rng.Intn(7) {
		case 0: // truncate: the rest isn't written yet
			src = src[:rng.Intn(len(src)+1)]
		case 1: // cut a line at a column
			l := rng.Intn(len(lines))
			lines[l] = lines[l][:rng.Intn(len(lines[l])+1)]
			src = strings.Join(lines, "\n")
		case 2: // delete a line
			l := rng.Intn(len(lines))
			src = strings.Join(append(lines[:l:l], lines[l+1:]...), "\n")
		case 3: // duplicate a line
			l := rng.Intn(len(lines))
			src = strings.Join(append(lines[:l+1:l+1], lines[l:]...), "\n")
		case 4, 5: // insert a token
			if len(toks) > 0 {
				i := rng.Intn(len(src) + 1)
				src = src[:i] + " " + toks[rng.Intn(len(toks))] + " " + src[i:]
			}
		case 6: // delete a span of bytes
			i := rng.Intn(len(src) + 1)
			j := min(len(src), i+rng.Intn(12))
			src = src[:i] + src[j:]
		}
	}
	return src
}

// tokenList returns the tokens of src, and some Gloss punctuation and
// keywords, to insert.
func tokenList(src string) []string {
	list := []string{"(", ")", "{", "}", "[", "]", "<", ">", ",", ":", "=>", "|>", "?", ".", "match", "fn", "mut", "struct", "enum", "case", "_", "self", "void", "Some(", "None", "Ok()", "Err(", "&", "*", "...", "`a ${", "\"", "//"}
	for _, t := range syntax.GlossTokens(src) {
		if !strings.HasPrefix(t, "//") && !strings.HasPrefix(t, "/*") && !strings.Contains(t, "\n") {
			list = append(list, t)
		}
	}
	return list
}

// tokens returns the token sequence of src, without white space, for
// comparing a formatting with its source.
func tokens(src string) string {
	list := syntax.GlossTokens(src)
	for i, t := range list {
		if strings.HasPrefix(t, "//") {
			list[i] = strings.TrimRight(t, " \t\r") // trailing space is removed
		}
	}
	return strings.Join(list, " ")
}

// firstFrame returns the first frame of stack in the compiler or the
// tool, after the panic.
func firstFrame(stack []byte) string {
	lines := strings.Split(string(stack), "\n")
	for i, l := range lines {
		if strings.Contains(l, "panic(") {
			lines = lines[i:]
			break
		}
	}
	for _, l := range lines {
		f := strings.TrimSpace(l)
		j := strings.Index(f, "src/cmd/compile/")
		if !strings.HasPrefix(l, "\t") || j < 0 {
			continue
		}
		f = f[j+len("src/cmd/compile/"):]
		if k := strings.Index(f, " +0x"); k >= 0 {
			f = f[:k]
		}
		if strings.Contains(f, "fuzz_test") || strings.HasPrefix(f, "internal/types2/errors.go") || strings.HasPrefix(f, "internal/types2/check.go") || strings.HasPrefix(f, "internal/base/") {
			continue
		}
		return f
	}
	return "?"
}

// TestFuzzGen writes GLOSS_FUZZ_GEN mutants of the seed programs that
// parse without errors to the directory GLOSS_FUZZ_OUT, one module per
// mutant, for building with the real compiler: they reach the type
// checker's lowering, the noder and the back end, which the language
// server never runs.
func TestFuzzGen(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("GLOSS_FUZZ_GEN"))
	out := os.Getenv("GLOSS_FUZZ_OUT")
	if n == 0 || out == "" {
		t.Skip("set GLOSS_FUZZ_GEN and GLOSS_FUZZ_OUT")
	}
	seed, _ := strconv.ParseInt(os.Getenv("GLOSS_FUZZ_SEED"), 10, 64)
	rng := rand.New(rand.NewSource(seed))
	var srcs []string
	for _, pat := range []string{"doc/byexample/examples/*/*.gl", "test/gloss/*.gl"} {
		m, _ := filepath.Glob(filepath.Join(goroot(), pat))
		for _, f := range m {
			b, err := os.ReadFile(f)
			if err == nil && !bytes.Contains(b, []byte("// skip")) && !bytes.Contains(b, []byte("// errorcheck")) {
				srcs = append(srcs, string(b))
			}
		}
	}
	written := 0
	for tries := 0; written < n && tries < n*200; tries++ {
		src := mutate(rng, srcs[rng.Intn(len(srcs))])
		bad := false
		syntax.Parse(syntax.NewFileBase("main.gl"), strings.NewReader(src), func(error) { bad = true }, nil, syntax.GlossMode|syntax.CheckBranches)
		if bad {
			continue
		}
		dir := filepath.Join(out, fmt.Sprintf("m%05d", written))
		os.MkdirAll(dir, 0o777)
		os.WriteFile(filepath.Join(dir, "gloss.mod"), []byte("module m\n\ngo 1.27\n"), 0o666)
		os.WriteFile(filepath.Join(dir, "main.gl"), []byte(src), 0o666)
		written++
	}
	t.Logf("wrote %d mutants", written)
}
