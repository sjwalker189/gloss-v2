//! The Gloss extension for Zed: runs `gloss lsp` as the language server.

use zed_extension_api::{self as zed, settings::LspSettings, Result};

struct GlossExtension;

impl zed::Extension for GlossExtension {
    fn new() -> Self {
        GlossExtension
    }

    fn language_server_command(
        &mut self,
        language_server_id: &zed::LanguageServerId,
        worktree: &zed::Worktree,
    ) -> Result<zed::Command> {
        // The command is the one the settings name (lsp.gloss.binary.path),
        // or gloss on the PATH.
        let binary = LspSettings::for_worktree(language_server_id.as_ref(), worktree)
            .ok()
            .and_then(|settings| settings.binary);
        let args = binary
            .as_ref()
            .and_then(|binary| binary.arguments.clone())
            .unwrap_or_else(|| vec!["lsp".to_string()]);
        let command = match binary.and_then(|binary| binary.path) {
            Some(path) => path,
            None => worktree.which("gloss").ok_or_else(|| {
                "gloss is not on the PATH: install Gloss, or set lsp.gloss.binary.path".to_string()
            })?,
        };
        Ok(zed::Command {
            command,
            args,
            env: worktree.shell_env(),
        })
    }
}

zed::register_extension!(GlossExtension);
