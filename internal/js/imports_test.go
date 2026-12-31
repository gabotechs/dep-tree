package js

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gabotechs/dep-tree/internal/language"
)

const importsTestFolder = ".imports_test"

func TestParser_parseImports(t *testing.T) {
	wd, _ := os.Getwd()

	tests := []struct {
		Name           string
		File           string
		Expected       []language.ImportEntry
		ExpectedErrors []string
	}{
		{
			Name: "test 1",
			File: filepath.Join(importsTestFolder, "index.ts"),
			Expected: []language.ImportEntry{
				{Symbols: []string{"a", "b"}, AbsPath: filepath.Join(wd, importsTestFolder, "2", "2.ts")},
				{All: true, AbsPath: filepath.Join(wd, importsTestFolder, "2", "index.ts")},
				{All: true, AbsPath: filepath.Join(wd, importsTestFolder, "1", "a", "a.ts")},
				{All: true, AbsPath: filepath.Join(wd, importsTestFolder, "1", "a", "index.ts")},
				{Symbols: []string{"Unexisting"}, AbsPath: filepath.Join(wd, importsTestFolder, "1", "a", "index.ts")},
				{All: true, AbsPath: filepath.Join(wd, importsTestFolder, "2", "2.ts")},
				{Symbols: []string{"a", "b"}, AbsPath: filepath.Join(wd, importsTestFolder, "2", "2.ts")},
				{AbsPath: filepath.Join(wd, importsTestFolder, "1", "a", "index.ts")},
			},
			ExpectedErrors: []string{
				"could not perform relative import for './unexisting'",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			lang, err := MakeJsLanguage(nil)
			a.NoError(err)

			parsed, err := lang.ParseFile(tt.File)
			a.NoError(err)

			result, err := lang.ParseImports(parsed)
			a.NoError(err)
			a.Equal(tt.Expected, result.Imports)

			a.Equal(len(tt.ExpectedErrors), len(result.Errors))
			if result.Errors != nil {
				for i, err := range result.Errors {
					a.ErrorContains(err, tt.ExpectedErrors[i])
				}
			}
		})
	}
}

func TestExcludeDynamicImportsBeforeResolution(t *testing.T) {
	root := t.TempDir()
	main := filepath.Join(root, "main.js")
	const content = `
		import("./missing", { with: { type: "json" } })
		import("./shared")
		import { value } from "./shared"
		require("./missing-static")
	`
	shared := filepath.Join(root, "shared.js")
	require.NoError(t, os.WriteFile(main, []byte(content), 0o600))
	require.NoError(t, os.WriteFile(shared, []byte("export const value = 1"), 0o600))

	lang, err := MakeJsLanguage(&Config{ExcludeDynamicImports: true})
	require.NoError(t, err)
	parsed, err := lang.ParseFile(main)
	require.NoError(t, err)
	result, err := lang.ParseImports(parsed)
	require.NoError(t, err)
	require.Equal(t, []language.ImportEntry{{Symbols: []string{"value"}, AbsPath: shared}}, result.Imports)
	require.Len(t, result.Errors, 1)
	require.ErrorContains(t, result.Errors[0], "./missing-static")
}

func TestImportsNamedLikeModifiers(t *testing.T) {
	root := t.TempDir()
	main := filepath.Join(root, "main.ts")
	const content = `
		import type from "./shared"
		import type, { other } from "./shared"
		import { type, type as kind, type as as alias, type type } from "./shared"
	`
	shared := filepath.Join(root, "shared.ts")
	require.NoError(t, os.WriteFile(main, []byte(content), 0o600))
	require.NoError(t, os.WriteFile(shared, nil, 0o600))

	lang, err := MakeJsLanguage(nil)
	require.NoError(t, err)
	parsed, err := lang.ParseFile(main)
	require.NoError(t, err)
	result, err := lang.ParseImports(parsed)
	require.NoError(t, err)
	require.Empty(t, result.Errors)
	require.Equal(t, []language.ImportEntry{
		{Symbols: []string{"default"}, AbsPath: shared},
		{Symbols: []string{"default", "other"}, AbsPath: shared},
		{Symbols: []string{"type", "type", "as", "type"}, AbsPath: shared},
	}, result.Imports)
}
