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
// When moduleOnly is true, the final segment must resolve directly to a module in the ModTree
// (without following item re-exports or matching non-module declarations).
func searchModOrItem(start *ModTree, modChain []string, depth int, moduleOnly bool) *ModTree {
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

		isLast := i == len(modChain)-1
		if moduleOnly && isLast {
			return nil
		}

		if depth < maxReexportDepth {
			if resolved := resolveReexport(current, modChain, i, depth, moduleOnly); resolved != nil {
				return resolved
			}
		}

		if isLast && fileDeclaresOrReexportsItem(current.Path, seg) {
			return current
		}
		return nil
	}
	return current
}

func resolveReexport(current *ModTree, modChain []string, idx int, depth int, moduleOnly bool) *ModTree {
	reexport, ok := findReexport(current.Path, modChain[idx])
	if !ok {
		return nil
	}
	target := make([]string, 0, len(reexport.PathSlices)+1+len(modChain)-idx-1)
	target = append(target, reexport.PathSlices...)
	if reexport.Name.Original != "" && string(reexport.Name.Original) != self {
		target = append(target, string(reexport.Name.Original))
	}
	target = append(target, modChain[idx+1:]...)

	resolvedPath, err := resolveDepth(target, current.Path, reexport.InlineMods, depth+1, moduleOnly)
	if err != nil {
		return nil
	}
	if resolvedPath != "" {
		return &ModTree{Path: resolvedPath}
	}
	if moduleOnly {
		return nil
	}
	// Re-export of an external crate (e.g. `pub use vte;`): attribute edge to re-exporting file.
	return current
}

func resolve(pathSlices []string, filePath string, inlineMods ...string) (string, error) {
	return resolveDepth(pathSlices, filePath, inlineMods, 0, false)
}

func resolveModule(pathSlices []string, filePath string, inlineMods ...string) string {
	if len(pathSlices) == 0 {
		return ""
	}
	resolved, err := resolveDepth(pathSlices, filePath, inlineMods, 0, true)
	if err != nil {
		return ""
	}
	return resolved
}

func resolveUse(u rust_grammar.FlattenUse, filePath string) (string, bool, error) {
	if u.All {
		id, err := resolve(u.PathSlices, filePath, u.InlineMods...)
		return id, false, err
	}
	if string(u.Name.Original) == self {
		id, err := resolve(u.PathSlices, filePath, u.InlineMods...)
		return id, true, err
	}
	fullPath := make([]string, len(u.PathSlices)+1)
	copy(fullPath, u.PathSlices)
	fullPath[len(u.PathSlices)] = string(u.Name.Original)
	if modPath := resolveModule(fullPath, filePath, u.InlineMods...); modPath != "" {
		return modPath, true, nil
	}
	id, err := resolve(u.PathSlices, filePath, u.InlineMods...)
	return id, false, err
}

func findCurrentMod(cargoToml *CargoToml, filePath string, inlineMods []string) (*ModTree, error) {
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
	return start, nil
}

func resolveRelativeMod(cargoToml *CargoToml, pathSlices []string, filePath string, inlineMods []string, depth int, moduleOnly bool) (*ModTree, error) {
	start, err := findCurrentMod(cargoToml, filePath, inlineMods)
	if err != nil {
		return nil, err
	}
	return searchModOrItem(start, pathSlices, depth, moduleOnly), nil
}

func resolveExternalCrateMod(cargoToml *CargoToml, dep localDependency, subChain []string, depth int, moduleOnly bool) (*ModTree, error) {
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
	return searchModOrItem(depModTree, subChain, depth, moduleOnly), nil
}

func resolveDepth(pathSlices []string, filePath string, inlineMods []string, depth int, moduleOnly bool) (string, error) {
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
		mod = searchModOrItem(modTree, pathSlices[1:], depth, moduleOnly)
	case first == self || first == super:
		mod, err = resolveRelativeMod(cargoToml, pathSlices, filePath, inlineMods, depth, moduleOnly)
		if err != nil {
			return "", err
		}
	default:
		var handled bool
		mod, handled, err = resolveBareModPath(cargoToml, pathSlices, filePath, inlineMods, depth, moduleOnly)
		if err != nil || !handled {
			return "", err
		}
	}

	if mod == nil {
		return "", fmt.Errorf("could not find mod chain %s in the projects mod tree", strings.Join(pathSlices, " -> "))
	}
	return mod.Path, nil
}

func resolveBareModPath(cargoToml *CargoToml, pathSlices []string, filePath string, inlineMods []string, depth int, moduleOnly bool) (*ModTree, bool, error) {
	first := pathSlices[0]
	if dep, ok := cargoToml.Dependencies[first]; ok {
		mod, err := resolveExternalCrateMod(cargoToml, dep, pathSlices[1:], depth, moduleOnly)
		return mod, true, err
	}
	if first == cargoToml.OwnLibName() && cargoToml.LibFile() != "" {
		libModTree, err := MakeModTree(cargoToml.LibFile())
		if err != nil {
			return nil, true, err
		}
		return searchModOrItem(libModTree, pathSlices[1:], depth, moduleOnly), true, nil
	}
	start, err := findCurrentMod(cargoToml, filePath, inlineMods)
	if err != nil || start == nil {
		return nil, false, nil
	}
	if _, isLocalChild := start.Children[first]; !isLocalChild {
		return nil, false, nil
	}
	return searchModOrItem(start, pathSlices, depth, moduleOnly), true, nil
}
