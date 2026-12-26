package rust

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabotechs/dep-tree/internal/rust/rust_grammar"
)

const maxReexportDepth = 4

// filePathToModChain builds the mod chain for the file located in the filePath argument
// based on its relative position to the main file (src/lib.rs, src/main.rs...)
func filePathToModChain(filePath string, mainFile string) ([]string, error) {
	mainFile, err := filepath.Abs(mainFile)
	if err != nil {
		return nil, err
	}
	filePath, err = filepath.Abs(filePath)
	if err != nil {
		return nil, err
	}
	if filePath == mainFile {
		return []string{}, nil
	}
	root := filepath.Dir(mainFile)
	rel, err := filepath.Rel(root, filePath)
	if err != nil {
		return nil, err
	}
	slices := strings.Split(rel, string(os.PathSeparator))
	filteredSlices := make([]string, 0)
	for _, slice := range slices {
		switch {
		case slice == ".":
			continue
		case strings.HasSuffix(slice, ".rs"):
			slice = slice[:len(slice)-3]
			if slice != "mod" {
				filteredSlices = append(filteredSlices, slice)
			}
		default:
			filteredSlices = append(filteredSlices, slice)
		}
	}
	return filteredSlices, nil
}

func exportedUseName(u rust_grammar.FlattenUse) string {
	if u.Name.Alias != "" {
		return string(u.Name.Alias)
	}
	return string(u.Name.Original)
}

func findReexport(absPath string, name string) (rust_grammar.FlattenUse, bool) {
	fi, err := CachedRustFile(absPath)
	if err != nil {
		return rust_grammar.FlattenUse{}, false
	}
	content := fi.Content.(*rust_grammar.File)
	for _, stmt := range content.Statements {
		if stmt.Use == nil || !stmt.Use.Pub {
			continue
		}
		for _, u := range stmt.Use.Flatten() {
			if !u.All && exportedUseName(u) == name {
				return u, true
			}
		}
	}
	return rust_grammar.FlattenUse{}, false
}

func fileDeclaresOrReexportsItem(absPath string, item string) bool {
	fi, err := CachedRustFile(absPath)
	if err != nil {
		return false
	}
	content := fi.Content.(*rust_grammar.File)
	for _, stmt := range content.Statements {
		if stmt.Pub != nil && string(stmt.Pub.Name) == item {
			return true
		}
		if stmt.Enum != nil && string(stmt.Enum.Name) == item {
			return true
		}
		if stmt.Use != nil {
			for _, u := range stmt.Use.Flatten() {
				if exportedUseName(u) == item {
					return true
				}
			}
		}
	}
	return false
}

// searchModOrItem traverses modChain in start, following `pub use` module/crate re-exports
// and allowing the final segment to be an enum or declared item in the preceding module.
func searchModOrItem(start *ModTree, modChain []string, depth int) *ModTree {
	if start == nil {
		return nil
	}
	current := start
	for i, seg := range modChain {
		if seg == self {
			continue
		}
		if seg == super {
			if current.Parent == nil {
				return nil
			}
			current = current.Parent
			continue
		}
		if child, ok := current.Children[seg]; ok {
			current = child
			continue
		}

		if depth < maxReexportDepth {
			if reexport, ok := findReexport(current.Path, seg); ok {
				target := make([]string, 0, len(reexport.PathSlices)+1+len(modChain)-i-1)
				target = append(target, reexport.PathSlices...)
				if reexport.Name.Original != "" && string(reexport.Name.Original) != self {
					target = append(target, string(reexport.Name.Original))
				}
				target = append(target, modChain[i+1:]...)

				resolvedPath, err := resolveDepth(target, current.Path, reexport.InlineMods, depth+1)
				if err == nil {
					if resolvedPath != "" {
						return &ModTree{Path: resolvedPath}
					}
					// Re-export of an external crate (e.g. `pub use vte;`): attribute edge to re-exporting file.
					return current
				}
			}
		}

		if i == len(modChain)-1 && fileDeclaresOrReexportsItem(current.Path, seg) {
			return current
		}
		return nil
	}
	return current
}

func resolve(pathSlices []string, filePath string, inlineMods ...string) (string, error) {
	return resolveDepth(pathSlices, filePath, inlineMods, 0)
}

func resolveRelativeMod(cargoToml *CargoToml, pathSlices []string, filePath string, inlineMods []string, depth int) (*ModTree, error) {
	modTree, mainFile, err := cargoToml.ModTreeForFile(filePath)
	if err != nil {
		return nil, err
	}
	start := modTree.FindByPath(filePath)
	if start == nil {
		mods, err := filePathToModChain(filePath, mainFile)
		if err != nil {
			return nil, err
		}
		start = modTree.Search(mods)
	}
	if start != nil && len(inlineMods) > 0 {
		if nested := start.Search(inlineMods); nested != nil {
			start = nested
		}
	}
	return searchModOrItem(start, pathSlices, depth), nil
}

func resolveExternalCrateMod(cargoToml *CargoToml, dep localDependency, subChain []string, depth int) (*ModTree, error) {
	depRoot := dep.Path
	if !filepath.IsAbs(depRoot) {
		var err error
		depRoot, err = filepath.Abs(filepath.Join(cargoToml.path, dep.Path))
		if err != nil {
			return nil, fmt.Errorf("could not find workspace %s relative to %s: %w", dep.Path, cargoToml.path, err)
		}
	}
	depCargoToml, err := readCargoToml(depRoot)
	if err != nil {
		return nil, err
	}
	depModTree, err := depCargoToml.ModTree()
	if err != nil {
		return nil, fmt.Errorf("could not create mod tree for workspace %s: %w", dep.Path, err)
	}
	return searchModOrItem(depModTree, subChain, depth), nil
}

func resolveDepth(pathSlices []string, filePath string, inlineMods []string, depth int) (string, error) {
	if len(pathSlices) == 0 {
		return filePath, nil
	}

	cargoToml, err := findClosestCargoToml(filepath.Dir(filePath))
	if err != nil || cargoToml == nil {
		return "", err
	}

	var mod *ModTree
	first := pathSlices[0]

	switch {
	case first == crate:
		modTree, _, err := cargoToml.ModTreeForFile(filePath)
		if err != nil {
			return "", err
		}
		mod = searchModOrItem(modTree, pathSlices[1:], depth)
	case first == self || first == super:
		mod, err = resolveRelativeMod(cargoToml, pathSlices, filePath, inlineMods, depth)
		if err != nil {
			return "", err
		}
	default:
		if dep, ok := cargoToml.Dependencies[first]; ok {
			mod, err = resolveExternalCrateMod(cargoToml, dep, pathSlices[1:], depth)
			if err != nil {
				return "", err
			}
		} else if first == cargoToml.OwnLibName() && cargoToml.LibFile() != "" {
			libModTree, err := MakeModTree(cargoToml.LibFile())
			if err != nil {
				return "", err
			}
			mod = searchModOrItem(libModTree, pathSlices[1:], depth)
		} else {
			return "", nil
		}
	}

	if mod == nil {
		return "", fmt.Errorf("could not find mod chain %s in the projects mod tree", strings.Join(pathSlices, " -> "))
	}
	return mod.Path, nil
}
