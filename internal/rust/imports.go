package rust

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/gabotechs/dep-tree/internal/rust/rust_grammar"
)

func (l *Language) ParseImports(file *language.FileInfo) (*language.ImportsResult, error) {
	imports := make([]language.ImportEntry, 0)
	var errors []error

	content := file.Content.(*rust_grammar.File)
	var currentModNode *ModTree
	var currentModLoaded bool
	loadCurrentMod := func() *ModTree {
		if currentModLoaded {
			return currentModNode
		}
		currentModLoaded = true
		cargoToml, err := findClosestCargoToml(filepath.Dir(file.AbsPath))
		if err == nil && cargoToml != nil {
			if mt, _, mtErr := cargoToml.ModTreeForFile(file.AbsPath); mtErr == nil {
				currentModNode = mt.FindByPath(file.AbsPath)
			}
		}
		return currentModNode
	}

	for _, stmt := range content.Statements {
		if stmt.Use != nil {
			useImports, useErrs := parseUseImports(stmt.Use, file.AbsPath)
			imports = append(imports, useImports...)
			errors = append(errors, useErrs...)
		} else if stmt.Mod != nil && !stmt.Mod.Local {
			entry, err := parseExternalModImport(file.AbsPath, stmt.Mod, loadCurrentMod)
			if err != nil {
				errors = append(errors, err)
				continue
			}
			imports = append(imports, entry)
		}
	}

	return &language.ImportsResult{
		Imports: imports,
		Errors:  errors,
	}, nil
}

func parseUseImports(u *rust_grammar.Use, filePath string) ([]language.ImportEntry, []error) {
	var imports []language.ImportEntry
	var errs []error
	for _, use := range u.Flatten() {
		id, isModule, err := resolveUse(use, filePath)
		if err != nil {
			errs = append(errs, fmt.Errorf("error resolving use statement for name %s: %w", use.Name.Original, err))
			continue
		} else if id == "" {
			continue
		}

		switch {
		case use.All:
			imports = append(imports, language.AllImport(id))
		case isModule:
			imports = append(imports, language.EmptyImport(id))
		default:
			imports = append(imports, language.SymbolsImport([]string{string(use.Name.Original)}, id))
		}
	}
	return imports, errs
}

func parseExternalModImport(filePath string, mod *rust_grammar.Mod, loadCurrentMod func() *ModTree) (language.ImportEntry, error) {
	modName := strings.TrimSuffix(filepath.Base(filePath), ".rs")
	isCrateRoot := modName == "lib" || modName == "main"
	if node := loadCurrentMod(); node != nil {
		modName = node.Name
		isCrateRoot = node.Parent == nil
	}

	modPath, searchDir := resolveExternalModPath(filePath, modName, isCrateRoot, mod)
	if modPath == "" {
		return language.ImportEntry{}, fmt.Errorf("could not find mod %s while looking in dir %s", mod.Name, searchDir)
	}
	return language.EmptyImport(modPath), nil
}
