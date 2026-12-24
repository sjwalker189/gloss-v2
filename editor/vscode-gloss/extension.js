// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The Gloss extension: starts `gloss lsp` for .gl files.
const vscode = require('vscode');
const { LanguageClient, TransportKind } = require('vscode-languageclient/node');

let client;

function start() {
  const config = vscode.workspace.getConfiguration('gloss');
  const command = config.get('path') || 'gloss';
  const env = { ...process.env };
  const root = config.get('root');
  if (root) {
    env.GLOSS_ROOT = root;
  }
  const run = { command, args: ['lsp'], transport: TransportKind.stdio, options: { env } };
  client = new LanguageClient(
    'gloss',
    'Gloss',
    { run, debug: run },
    {
      documentSelector: [{ scheme: 'file', language: 'gloss' }],
      synchronize: { fileEvents: vscode.workspace.createFileSystemWatcher('**/{*.gl,gloss.toml,gloss.lock}') },
    },
  );
  return client.start().catch((err) => {
    vscode.window.showErrorMessage(
      `Gloss: could not start "${command} lsp" (${err.message}). Install Gloss, or set gloss.path to the gloss command.`,
    );
  });
}

async function stop() {
  const old = client;
  client = undefined;
  if (old) {
    await old.stop().catch(() => {});
  }
}

async function activate(context) {
  context.subscriptions.push(
    vscode.commands.registerCommand('gloss.restartServer', async () => {
      await stop();
      await start();
    }),
    vscode.workspace.onDidChangeConfiguration(async (e) => {
      if (e.affectsConfiguration('gloss.path') || e.affectsConfiguration('gloss.root')) {
        await stop();
        await start();
      }
    }),
  );
  await start();
}

function deactivate() {
  return stop();
}

module.exports = { activate, deactivate };
