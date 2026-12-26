package golang

import (
	"go/ast"

	"github.com/gabotechs/dep-tree/internal/language"
)

func (l *Language) ParseExports(file *language.FileInfo) (*language.ExportsResult, error) {
	content := file.Content.(*File)
	results := language.ExportsResult{}
	for _, symbol := range declaredSymbols(content.AstFile) {
		if ast.IsExported(symbol) {
			results.Exports = append(results.Exports, language.ExportEntry{
				Symbols: []language.ExportSymbol{{
					Original: symbol,
				}},
				AbsPath: file.AbsPath,
			})
		}
	}
	return &results, nil
}
