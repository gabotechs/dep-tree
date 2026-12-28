package rust

import (
	"fmt"

	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/gabotechs/dep-tree/internal/rust/rust_grammar"
)

func (l *Language) ParseExports(file *language.FileInfo) (*language.ExportsResult, error) {
	exports := make([]language.ExportEntry, 0)
	var errors []error

	content := file.Content.(*rust_grammar.File)
	for _, stmt := range content.Statements {
		switch {
		case stmt.Use != nil && stmt.Use.Pub:
			for _, use := range stmt.Use.Flatten() {
				path, _, err := resolveUse(use, file.AbsPath)
				if err != nil {
					errors = append(errors, fmt.Errorf("error resolving use statement for name %s: %w", use.Name.Original, err))
					continue
				} else if path == "" {
					continue
				}

				if use.All {
					exports = append(exports, language.ExportEntry{
						All:     use.All,
						AbsPath: path,
					})
				} else {
					original := string(use.Name.Original)
					if original == self {
						if len(use.PathSlices) == 0 {
							continue
						}
						original = use.PathSlices[len(use.PathSlices)-1]
					}
					exports = append(exports, language.ExportEntry{
						Symbols: []language.ExportSymbol{{Original: original, Alias: string(use.Name.Alias)}},
						AbsPath: path,
					})
				}
			}
		case stmt.Pub != nil && stmt.Pub.Name != "_":
			exports = append(exports, language.ExportEntry{
				Symbols: []language.ExportSymbol{{Original: string(stmt.Pub.Name)}},
				AbsPath: file.AbsPath,
			})
		case stmt.Mod != nil && stmt.Mod.Pub:
			exports = append(exports, language.ExportEntry{
				Symbols: []language.ExportSymbol{{Original: string(stmt.Mod.Name)}},
				AbsPath: file.AbsPath,
			})
		}
	}

	return &language.ExportsResult{
		Exports: exports,
		Errors:  errors,
	}, nil
}
