package golang

import (
	"go/ast"
	"strings"

	"github.com/gabotechs/dep-tree/internal/language"
)

//nolint:gocyclo
func (l *Language) ParseImports(file *language.FileInfo) (*language.ImportsResult, error) {
	content := file.Content.(*File)
	result := language.ImportsResult{}

	// 1. Load all local packages imported by the file (current module, go.work modules,
	//    and local replace targets).
	importedPackages := make(map[string][]*Package)
	blankImportedFiles := make(map[string]struct{})
	for _, importSpec := range content.AstFile.Imports {
		importStmt := NewImportStmt(importSpec)

		localDir := l.resolveLocalImportDir(importStmt.ImportPath)
		if localDir == "" {
			continue
		}
		pkgs, err := PackagesInDir(localDir)
		if err != nil {
			result.Errors = append(result.Errors, err)
			continue
		}
		for _, pkg := range pkgs {
			if strings.HasSuffix(pkg.Name, "_test") {
				continue
			}
			if importStmt.ImportName == "_" {
				targets := pkg.InitFiles
				if len(targets) == 0 {
					targets = pkg.NonTestFiles
				}
				for _, target := range targets {
					if _, seen := blankImportedFiles[target.AbsPath]; !seen {
						blankImportedFiles[target.AbsPath] = struct{}{}
						result.Imports = append(result.Imports, language.EmptyImport(target.AbsPath))
					}
				}
				continue
			}
			name := pkg.Name
			if importStmt.ImportName != "" {
				name = importStmt.ImportName
			}
			importedPackages[name] = append(importedPackages[name], pkg)
		}
	}

	refs := collectFileRefs(content.AstFile)

	// 2. Resolve unqualified references against the current package and dot imports.
	nonQualifiedResolutions := map[string]struct{}{}
	pkgLookup := make([]*Package, 0, 1+len(importedPackages["."]))
	pkgLookup = append(pkgLookup, content.Package)
	pkgLookup = append(pkgLookup, importedPackages["."]...)

	for _, name := range refs.unqualified {
		if _, ok := nonQualifiedResolutions[name]; ok {
			continue
		}
		for i, pkg := range pkgLookup {
			if f, ok := pkg.SymbolToFile[name]; ok {
				result.Imports = append(result.Imports, language.SymbolsImport([]string{name}, f.AbsPath))
				nonQualifiedResolutions[name] = struct{}{}
				break
			}
			if i == 0 && content.IsTest {
				if f, ok := pkg.TestSymbolToFile[name]; ok {
					result.Imports = append(result.Imports, language.SymbolsImport([]string{name}, f.AbsPath))
					nonQualifiedResolutions[name] = struct{}{}
					break
				}
			}
		}
	}

	// 3. Resolve qualified references (pkg.Symbol) against local imported packages.
	fullyQualifiedResolutions := map[[2]string]struct{}{}
	for _, ref := range refs.qualified {
		if _, ok := fullyQualifiedResolutions[ref]; ok {
			continue
		}
		pkgs, ok := importedPackages[ref[0]]
		if !ok {
			continue
		}
		var absPath string
		for _, pkg := range pkgs {
			if f, ok := pkg.SymbolToFile[ref[1]]; ok {
				absPath = f.AbsPath
				break
			}
		}
		if absPath == "" {
			continue
		}
		result.Imports = append(result.Imports, language.SymbolsImport([]string{ref[1]}, absPath))
		fullyQualifiedResolutions[ref] = struct{}{}
	}

	return &result, nil
}

type ImportStmt struct {
	ImportPath string
	ImportName string
}

func NewImportStmt(imp *ast.ImportSpec) ImportStmt {
	var importName string
	if imp.Name != nil {
		importName = imp.Name.Name
	}
	return ImportStmt{
		ImportPath: imp.Path.Value[1 : len(imp.Path.Value)-1],
		ImportName: importName,
	}
}

func (i *ImportStmt) IsLocal(moduleName string) bool {
	moduleName = strings.TrimSuffix(moduleName, "/")
	return i.ImportPath == moduleName || strings.HasPrefix(i.ImportPath, moduleName+"/")
}

func (i *ImportStmt) RelPath(moduleName string) string {
	moduleName = strings.TrimSuffix(moduleName, "/")
	rel, ok := strings.CutPrefix(i.ImportPath, moduleName+"/")
	if !ok {
		return ""
	}
	return rel
}
