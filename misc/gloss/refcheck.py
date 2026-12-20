#!/usr/bin/env python3
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""refcheck.py holds the language reference to the compiler.

    misc/gloss/refcheck.py [-k text] [doc/gloss/reference.md]

It runs each fenced block of the reference with the tree's gloss:

    ```gloss        a program: it must compile and run. A block
                    ```output that follows it is what it must print.
    ```gloss-error  a program that must not compile. A block ```output
                    that follows it is text the errors must contain.
    ```gloss-part   a part of a program, shown for its shape: not run.

It prints each block that fails, with the section it is in and its
line, and exits 1 if any did. -k runs only the blocks whose section
or text contains the text given.
"""

import concurrent.futures
import os
import re
import subprocess
import sys
import tempfile

root = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))


def blocks(path):
    out = []
    section = ''
    kind = None
    body = []
    start = 0
    for n, line in enumerate(open(path).read().split('\n'), 1):
        if kind is None:
            m = re.match(r'^```([a-z-]+)\s*$', line)
            if m:
                kind, body, start = m.group(1), [], n
            elif line.startswith('#'):
                section = line.lstrip('# ').strip()
        elif line.startswith('```'):
            out.append({'kind': kind, 'text': '\n'.join(body) + '\n', 'line': start, 'section': section})
            kind = None
        else:
            body.append(line)
    # An output block belongs to the program before it.
    progs = []
    for b in out:
        if b['kind'] == 'output':
            if progs and progs[-1].get('output') is None and progs[-1]['kind'] in ('gloss', 'gloss-error'):
                progs[-1]['output'] = b['text']
            continue
        b['output'] = None
        progs.append(b)
    return progs


def check(b):
    if b['kind'] == 'gloss-part':
        return None
    if b['kind'] not in ('gloss', 'gloss-error'):
        return None
    env = dict(os.environ, GLOSSROOT=root, GOROOT=root)
    with tempfile.TemporaryDirectory() as d:
        open(os.path.join(d, 'main.gl'), 'w').write(b['text'])
        try:
            r = subprocess.run([os.path.join(root, 'bin', 'gloss'), 'run', '.'], cwd=d, env=env,
                               capture_output=True, text=True, timeout=120)
        except subprocess.TimeoutExpired:
            return 'did not finish in two minutes'
        got = r.stdout
        errs = r.stderr
    if b['kind'] == 'gloss':
        if r.returncode != 0:
            return 'does not run:\n' + errs.strip()[:2000]
        if b['output'] is not None and got.strip() != b['output'].strip():
            return 'prints\n' + got.strip() + '\nand the reference says\n' + b['output'].strip()
        return None
    if r.returncode == 0:
        return 'compiles and runs, and the reference says it is an error'
    if 'internal compiler error' in errs or 'panic:' in errs:
        return 'the compiler fails rather than report an error:\n' + errs.strip()[:2000]
    if b['output'] is not None:
        for want in b['output'].strip().split('\n'):
            if want.strip() and want.strip() not in errs:
                return 'its errors are\n' + errs.strip()[:2000] + '\nwithout\n' + want.strip()
    return None


def main():
    args = sys.argv[1:]
    only = None
    if args[:1] == ['-k']:
        only = args[1]
        args = args[2:]
    path = args[0] if args else os.path.join(root, 'doc', 'gloss', 'reference.md')
    bs = [b for b in blocks(path) if b['kind'] in ('gloss', 'gloss-error')]
    if only:
        bs = [b for b in bs if only in b['section'] or only in b['text']]
    failed = 0
    with concurrent.futures.ThreadPoolExecutor(max_workers=os.cpu_count() or 4) as pool:
        for b, why in zip(bs, pool.map(check, bs)):
            if why:
                failed += 1
                print('%s:%d: (%s) %s\n' % (os.path.relpath(path), b['line'], b['section'], why))
    print('refcheck: %d of %d blocks as the reference says' % (len(bs) - failed, len(bs)))
    sys.exit(1 if failed else 0)


if __name__ == '__main__':
    main()
