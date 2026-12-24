// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Checks the TextMate grammar: tokenizes a program and holds some of its
// tokens to their scopes. Run with `npm run check`.
const fs = require('fs');
const path = require('path');
const tm = require('vscode-textmate');
const onig = require('vscode-oniguruma');

const source = `// A comment.
import std.fmt;
import std.sync.{spawn, Channel};
import "acme/shapes" as older;

@open
pub enum Shape { Circle(r: f64), Rect(w: f64, h: f64) }

impl Shape {
	pub fn area(self) f64 {
		return match self {
			Circle(r) => 3.14 * r * r,
			Rect(w, h) => w * h,
		};
	}
}

opaque struct Id { n: int }

fn evens() Iterator<int> {
	yield 2;
}

fn zeros<N const int>() Array<int, N> {
	var a: Array<int, N>;
	return a;
}

fn main() {
	val name = "gloss\\n";
	var total: int = 0x1f;
	for x in [1, 2, 3] { total += x; }
	fmt.println(\`hello \${name} and \${total + 1}\`, xs.map(x => x * 2));
}
`;

const want = [
  ['// A comment.', 'comment.line'],
  ['import', 'keyword.control.import'],
  ['fmt', 'entity.name.namespace'],
  // (A string import, an error since 1.0, is still a string.)
  ['acme/shapes', 'string.quoted.double'],
  ['older', 'entity.name.namespace'],
  ['open', 'storage.type.annotation'],
  ['opaque', 'storage.modifier'],
  ['yield', 'keyword.control'],
  ['const', 'storage.type'],
  ['Array', 'support.type'],
  ['pub', 'storage.modifier'],
  ['enum', 'storage.type'],
  ['Shape', 'entity.name.type'],
  ['f64', 'support.type.primitive'],
  ['impl', 'storage.type.impl'],
  ['area', 'entity.name.function'],
  ['self', 'variable.language.self'],
  ['return', 'keyword.control'],
  ['match', 'keyword.control'],
  ['3.14', 'constant.numeric.float'],
  ['=>', 'keyword.operator.arrow'],
  ['val', 'storage.type'],
  ['\\n', 'constant.character.escape'],
  ['0x1f', 'constant.numeric.hex'],
  ['int', 'support.type.primitive'],
  ['in', 'keyword.control'],
  ['println', 'entity.name.function.member'],
  ['hello ', 'string.template'],
  ['${', 'punctuation.definition.template-expression.begin'],
  ['map', 'entity.name.function.member'],
];

async function main() {
  const wasm = fs.readFileSync(require.resolve('vscode-oniguruma/release/onig.wasm')).buffer;
  await onig.loadWASM(wasm);
  const registry = new tm.Registry({
    onigLib: Promise.resolve({
      createOnigScanner: (s) => new onig.OnigScanner(s),
      createOnigString: (s) => new onig.OnigString(s),
    }),
    loadGrammar: async () =>
      tm.parseRawGrammar(
        fs.readFileSync(path.join(__dirname, '..', 'syntaxes', 'gloss.tmLanguage.json'), 'utf8'),
        'gloss.tmLanguage.json',
      ),
  });
  const grammar = await registry.loadGrammar('source.gloss');
  const tokens = [];
  let stack = tm.INITIAL;
  for (const line of source.split('\n')) {
    const r = grammar.tokenizeLine(line, stack);
    for (const t of r.tokens) {
      tokens.push([line.slice(t.startIndex, t.endIndex), t.scopes.join(' ')]);
    }
    stack = r.ruleStack;
  }
  let failed = 0;
  for (const [text, scope] of want) {
    const found = tokens.filter((t) => t[0] === text);
    if (!found.some((t) => t[1].includes(scope))) {
      failed++;
      console.error(`${JSON.stringify(text)}: want ${scope}, got ${found.map((t) => t[1]).join(' | ') || 'no such token'}`);
    }
  }
  if (failed) {
    process.exit(1);
  }
  console.log(`ok: ${want.length} tokens`);
}

main();
