package rust

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gabotechs/dep-tree/internal/language"
)

func TestLanguage_ParseImports(t *testing.T) {
	absTestFolder, _ := filepath.Abs(testFolder)

	tests := []struct {
		Name     string
		Expected []language.ImportEntry
		Errors   []error
	}{
		{
			Name: "lib.rs",
			Expected: []language.ImportEntry{
				language.EmptyImport(filepath.Join(absTestFolder, "src", "sum.rs")),
				language.EmptyImport(filepath.Join(absTestFolder, "src", "div", "mod.rs")),
				language.EmptyImport(filepath.Join(absTestFolder, "src", "avg.rs")),
				language.EmptyImport(filepath.Join(absTestFolder, "src", "abs.rs")),
				language.EmptyImport(filepath.Join(absTestFolder, "src", "avg_2.rs")),
				{
					Symbols: []string{"abs"},
					AbsPath: filepath.Join(absTestFolder, "src", "abs", "abs.rs"),
				},
				language.EmptyImport(filepath.Join(absTestFolder, "src", "div", "div.rs")),
				{
					Symbols: []string{"avg"},
					AbsPath: filepath.Join(absTestFolder, "src", "avg_2.rs"),
				},
				language.EmptyImport(filepath.Join(absTestFolder, "src", "sum.rs")),
				{
					All:     true,
					AbsPath: filepath.Join(absTestFolder, "src", "sum.rs"),
				},
				{
					Symbols: []string{"run"},
					AbsPath: filepath.Join(absTestFolder, "src", "lib.rs"),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			_lang, err := MakeRustLanguage(nil)
			a.NoError(err)

			lang := _lang.(*Language)

			file, err := lang.ParseFile(filepath.Join(absTestFolder, "src", tt.Name))
			a.NoError(err)

			exports, err := lang.ParseImports(file)
			a.NoError(err)
			a.Equal(tt.Expected, exports.Imports)
			a.Equal(tt.Errors, exports.Errors)
		})
	}
}

func writeRustFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		full := filepath.Join(root, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(content), 0o600))
	}
}

func TestCargoWorkspaceInheritanceAndTargets(t *testing.T) {
	t.Run("workspace.dependencies inheritance, hyphen normalization, renamed deps, and target deps", func(t *testing.T) {
		root := t.TempDir()
		writeRustFiles(t, root, map[string]string{
			"Cargo.toml": `[workspace]
members = ["crates/*"]

[workspace.dependencies]
my-core = { path = "crates/my-core" }
my-utils = { path = "crates/my-utils" }
my-unix = { path = "crates/my-unix" }
`,
			"crates/my-core/Cargo.toml": `[package]
name = "my-core"
`,
			"crates/my-core/src/lib.rs": `pub mod engine;
pub use ext_vte;
`,
			"crates/my-core/src/engine.rs": `pub fn run() {}
`,
			"crates/my-utils/Cargo.toml": `[package]
name = "my-utils"
`,
			"crates/my-utils/src/lib.rs": `pub fn helper() {}
`,
			"crates/my-unix/Cargo.toml": `[package]
name = "my-unix"
`,
			"crates/my-unix/src/lib.rs": `pub fn poll() {}
`,
			"crates/app/Cargo.toml": `[package]
name = "app"

[dependencies]
my-core.workspace = true
utils = { package = "my-utils", workspace = true }

[target.'cfg(unix)'.dependencies]
my-unix = { workspace = true }
`,
			"crates/app/src/lib.rs": `pub fn lib_entry() {}
`,
			"crates/app/src/main.rs": `mod cli;
use crate::cli::Args;
use app::lib_entry;
use my_core::engine::run;
use my_core::ext_vte::ansi::Color;
use utils::helper;
use my_unix::poll;
`,
			"crates/app/src/cli.rs": `pub struct Args;
`,
		})

		lang := &Language{}
		mainPath := filepath.Join(root, "crates", "app", "src", "main.rs")
		fi, err := lang.ParseFile(mainPath)
		require.NoError(t, err)
		require.Equal(t, filepath.Join("crates", "app", "src", "main.rs"), fi.RelPath)

		res, err := lang.ParseImports(fi)
		require.NoError(t, err)
		require.Empty(t, res.Errors)
		require.Equal(t, []language.ImportEntry{
			language.EmptyImport(filepath.Join(root, "crates", "app", "src", "cli.rs")),
			{Symbols: []string{"Args"}, AbsPath: filepath.Join(root, "crates", "app", "src", "cli.rs")},
			{Symbols: []string{"lib_entry"}, AbsPath: filepath.Join(root, "crates", "app", "src", "lib.rs")},
			{Symbols: []string{"run"}, AbsPath: filepath.Join(root, "crates", "my-core", "src", "engine.rs")},
			{Symbols: []string{"Color"}, AbsPath: filepath.Join(root, "crates", "my-core", "src", "lib.rs")},
			{Symbols: []string{"helper"}, AbsPath: filepath.Join(root, "crates", "my-utils", "src", "lib.rs")},
			{Symbols: []string{"poll"}, AbsPath: filepath.Join(root, "crates", "my-unix", "src", "lib.rs")},
		}, res.Imports)
	})
}

func TestModernRustModulesAndResolution(t *testing.T) {
	t.Run("non-mod.rs submodules, #[path], inline mod super scoping, and enum variant globs", func(t *testing.T) {
		root := t.TempDir()
		writeRustFiles(t, root, map[string]string{
			"Cargo.toml": `[package]
name = "demo"
`,
			"src/lib.rs": `pub mod foo;
#[path = "custom_imp.rs"]
pub mod imp;

#[cfg(test)]
mod tests {
	use super::*;
}
`,
			"src/custom_imp.rs": `pub fn platform() {}
`,
			"src/foo.rs": `pub mod bar;
pub enum Kind { A, B }

use crate::imp::platform;
use self::Kind::*;

#[cfg(test)]
mod tests {
	use super::Kind;
}
`,
			"src/foo/bar.rs": `use super::Kind::A;
`,
		})

		lang := &Language{}

		// 1. lib.rs resolves #[path = "custom_imp.rs"] and inline mod tests `use super::*;` without error.
		libFi, err := lang.ParseFile(filepath.Join(root, "src", "lib.rs"))
		require.NoError(t, err)
		libRes, err := lang.ParseImports(libFi)
		require.NoError(t, err)
		require.Empty(t, libRes.Errors)
		require.Equal(t, []language.ImportEntry{
			language.EmptyImport(filepath.Join(root, "src", "foo.rs")),
			language.EmptyImport(filepath.Join(root, "src", "custom_imp.rs")),
			{All: true, AbsPath: filepath.Join(root, "src", "lib.rs")},
		}, libRes.Imports)

		// 2. Non-mod.rs `src/foo.rs` resolves `mod bar;` to `src/foo/bar.rs`, `self::Kind::*`, and inline `super::Kind` to `src/foo.rs`.
		fooFi, err := lang.ParseFile(filepath.Join(root, "src", "foo.rs"))
		require.NoError(t, err)
		fooRes, err := lang.ParseImports(fooFi)
		require.NoError(t, err)
		require.Empty(t, fooRes.Errors)
		require.Equal(t, []language.ImportEntry{
			language.EmptyImport(filepath.Join(root, "src", "foo", "bar.rs")),
			{Symbols: []string{"platform"}, AbsPath: filepath.Join(root, "src", "custom_imp.rs")},
			{All: true, AbsPath: filepath.Join(root, "src", "foo.rs")},
			{Symbols: []string{"Kind"}, AbsPath: filepath.Join(root, "src", "foo.rs")},
		}, fooRes.Imports)

		// 3. `src/foo/bar.rs` resolves `use super::Kind::A;` to `src/foo.rs`.
		barFi, err := lang.ParseFile(filepath.Join(root, "src", "foo", "bar.rs"))
		require.NoError(t, err)
		barRes, err := lang.ParseImports(barFi)
		require.NoError(t, err)
		require.Empty(t, barRes.Errors)
		require.Equal(t, []language.ImportEntry{
			{Symbols: []string{"A"}, AbsPath: filepath.Join(root, "src", "foo.rs")},
		}, barRes.Imports)
	})
}

func TestModuleUseAndUniformPaths(t *testing.T) {
	t.Run("use importing a module resolves directly to the module file", func(t *testing.T) {
		root := t.TempDir()
		writeRustFiles(t, root, map[string]string{
			"Cargo.toml": `[package]
name = "demo"
`,
			"src/lib.rs": `mod route;
pub mod filters;
pub mod reply;
`,
			"src/route.rs": `pub struct Route;
`,
			"src/filters/mod.rs": `pub mod header;
pub mod cookie;
pub mod reply;
`,
			"src/filters/header.rs": `pub fn header() {}
`,
			"src/filters/cookie.rs": `use super::header;
use crate::route;
use crate::route::{self, Route};
use serde::Serialize;
use http;
`,
			"src/filters/reply.rs": `pub fn with_header() {}
`,
			"src/reply.rs": `pub use crate::filters::reply as with;
`,
		})

		lang := &Language{}

		cookieFi, err := lang.ParseFile(filepath.Join(root, "src", "filters", "cookie.rs"))
		require.NoError(t, err)
		cookieRes, err := lang.ParseImports(cookieFi)
		require.NoError(t, err)
		require.Empty(t, cookieRes.Errors)
		require.Equal(t, []language.ImportEntry{
			language.EmptyImport(filepath.Join(root, "src", "filters", "header.rs")),
			language.EmptyImport(filepath.Join(root, "src", "route.rs")),
			language.EmptyImport(filepath.Join(root, "src", "route.rs")),
			language.SymbolsImport([]string{"Route"}, filepath.Join(root, "src", "route.rs")),
			language.SymbolsImport([]string{"http"}, filepath.Join(root, "src", "filters", "cookie.rs")),
		}, cookieRes.Imports)

		replyFi, err := lang.ParseFile(filepath.Join(root, "src", "reply.rs"))
		require.NoError(t, err)
		replyImports, err := lang.ParseImports(replyFi)
		require.NoError(t, err)
		require.Empty(t, replyImports.Errors)
		require.Equal(t, []language.ImportEntry{
			language.EmptyImport(filepath.Join(root, "src", "filters", "reply.rs")),
		}, replyImports.Imports)

		replyExports, err := lang.ParseExports(replyFi)
		require.NoError(t, err)
		require.Empty(t, replyExports.Errors)
		require.Equal(t, []language.ExportEntry{
			{
				Symbols: []language.ExportSymbol{{Original: "reply", Alias: "with"}},
				AbsPath: filepath.Join(root, "src", "filters", "reply.rs"),
			},
		}, replyExports.Exports)
	})

	t.Run("bare child module paths without self prefix and unwrap-exports safety", func(t *testing.T) {
		root := t.TempDir()
		writeRustFiles(t, root, map[string]string{
			"Cargo.toml": `[package]
name = "demo"
`,
			"src/lib.rs": `mod impl_only;
mod reexport_only;
pub mod sub;
`,
			"src/impl_only.rs": `impl std::fmt::Display for super::sub::Foo {
	fn fmt(&self, _f: &mut std::fmt::Formatter) -> std::fmt::Result { Ok(()) }
}
`,
			"src/reexport_only.rs": `pub use crate::sub::Foo;
`,
			"src/sub/mod.rs": `mod a;
mod b;
pub use a::Foo;
fn private_helper() {}
`,
			"src/sub/a.rs": `pub struct Foo;
`,
			"src/sub/b.rs": `use super::Foo;
use super::private_helper;
`,
		})

		lang := &Language{}
		parser := language.NewParser(lang)
		parser.UnwrapProxyExports = true

		// lib.rs keeps impl_only.rs and reexport_only.rs under --unwrap-exports.
		libNode, err := parser.Node(filepath.Join(root, "src", "lib.rs"))
		require.NoError(t, err)
		libDeps, err := parser.Deps(libNode)
		require.NoError(t, err)
		libDepPaths := make([]string, len(libDeps))
		for i, d := range libDeps {
			libDepPaths[i] = d.Id
		}
		require.Equal(t, []string{
			filepath.Join(root, "src", "impl_only.rs"),
			filepath.Join(root, "src", "reexport_only.rs"),
			filepath.Join(root, "src", "sub", "mod.rs"),
		}, libDepPaths)

		// sub/b.rs unwraps `use super::Foo` (via bare `pub use a::Foo`) to sub/a.rs,
		// and keeps `use super::private_helper` pointing to sub/mod.rs.
		bNode, err := parser.Node(filepath.Join(root, "src", "sub", "b.rs"))
		require.NoError(t, err)
		bDeps, err := parser.Deps(bNode)
		require.NoError(t, err)
		bDepPaths := make([]string, len(bDeps))
		for i, d := range bDeps {
			bDepPaths[i] = d.Id
		}
		require.Equal(t, []string{
			filepath.Join(root, "src", "sub", "a.rs"),
			filepath.Join(root, "src", "sub", "mod.rs"),
		}, bDepPaths)
	})
}
