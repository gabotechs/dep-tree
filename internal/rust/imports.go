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
			for _, use := range stmt.Use.Flatten() {
				id, err := resolve(use.PathSlices, file.AbsPath, use.InlineMods...)
				if err != nil {
					errors = append(errors, fmt.Errorf("error resolving use statement for name %s: %w", use.Name.Original, err))
					continue
				} else if id == "" {
					continue
				}

				if use.All {
					imports = append(imports, language.ImportEntry{
						All:     use.All,
						AbsPath: id,
					})
				} else {
					imports = append(imports, language.ImportEntry{
						Symbols: []string{string(use.Name.Original)},
						AbsPath: id,
					})
				}
			}
		} else if stmt.Mod != nil && !stmt.Mod.Local {
			names := []string{string(stmt.Mod.Name)}

			modName := strings.TrimSuffix(filepath.Base(file.AbsPath), ".rs")
			isCrateRoot := modName == "lib" || modName == "main"
			if node := loadCurrentMod(); node != nil {
				modName = node.Name
				isCrateRoot = node.Parent == nil
			}

			modPath, searchDir := resolveExternalModPath(file.AbsPath, modName, isCrateRoot, stmt.Mod)
			if modPath == "" {
				errors = append(errors, fmt.Errorf("could not find mod %s while looking in dir %s", stmt.Mod.Name, searchDir))
				continue
			}

			imports = append(imports, language.ImportEntry{
				All:     true,
				Symbols: names,
				AbsPath: modPath,
			})
		}
	}

	return &language.ImportsResult{
		Imports: imports,
		Errors:  errors,
	}, nil
}
