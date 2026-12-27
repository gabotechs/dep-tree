package rust

import (
	"path/filepath"

	"github.com/gabotechs/dep-tree/internal/rust/rust_grammar"
	"github.com/gabotechs/dep-tree/internal/utils"
)

type ModTree struct {
	Name      string
	Path      string
	Parent    *ModTree
	Children  map[string]*ModTree
	pathIndex map[string]*ModTree
}

const self = "self"
const crate = "crate"
const super = "super"

var CachedRustFile = utils.Cached1In1OutErr(rust_grammar.Parse)

// MakeModTree builds the ModTree given the main library/executable file path (src/lib.rs or src/main.rs).
var MakeModTree = utils.Cached1In1OutErr(func(mainPath string) (*ModTree, error) {
	absMain, err := filepath.Abs(mainPath)
	if err != nil {
		return nil, err
	}
	index := make(map[string]*ModTree)
	// "crate" always refers to the root mod of the crate target.
	tree, err := makeModTree(absMain, crate, nil, true, index)
	if err != nil {
		return nil, err
	}
	tree.pathIndex = index
	return tree, nil
})

func modSearchDir(filePath string, modName string, isCrateRoot bool, inlineMods []string) string {
	var base string
	if !isCrateRoot && filepath.Base(filePath) == modName+".rs" {
		base = filepath.Join(filepath.Dir(filePath), modName)
	} else {
		base = filepath.Dir(filePath)
	}
	if len(inlineMods) > 0 {
		parts := append([]string{base}, inlineMods...)
		return filepath.Join(parts...)
	}
	return base
}

func resolveExternalModPath(filePath string, modName string, isCrateRoot bool, mod *rust_grammar.Mod) (string, string) {
	searchDir := modSearchDir(filePath, modName, isCrateRoot, mod.InlineMods)
	if custom := mod.CustomPath(); custom != "" {
		if filepath.IsAbs(custom) && utils.FileExists(custom) {
			return custom, searchDir
		}
		if p := filepath.Join(searchDir, custom); utils.FileExists(p) {
			return filepath.Clean(p), searchDir
		}
		if p := filepath.Join(filepath.Dir(filePath), custom); utils.FileExists(p) {
			return filepath.Clean(p), searchDir
		}
		return "", searchDir
	}
	name := string(mod.Name)
	if p := filepath.Join(searchDir, name+".rs"); utils.FileExists(p) {
		return p, searchDir
	}
	if p := filepath.Join(searchDir, name, "mod.rs"); utils.FileExists(p) {
		return p, searchDir
	}
	return "", searchDir
}

func makeModTree(mainPath string, name string, parent *ModTree, isCrateRoot bool, index map[string]*ModTree) (*ModTree, error) {
	file, err := CachedRustFile(mainPath)
	if err != nil {
		return nil, err
	}

	modTree := &ModTree{
		Name:     name,
		Path:     mainPath,
		Parent:   parent,
		Children: make(map[string]*ModTree),
	}
	if _, exists := index[mainPath]; !exists {
		index[mainPath] = modTree
	}

	content := file.Content.(*rust_grammar.File)
	for _, stmt := range content.Statements {
		if stmt.Mod == nil {
			continue
		}
		owner := modTree
		if len(stmt.Mod.InlineMods) > 0 {
			if nested := modTree.Search(stmt.Mod.InlineMods); nested != nil {
				owner = nested
			}
		}

		childName := string(stmt.Mod.Name)
		if stmt.Mod.Local {
			owner.Children[childName] = &ModTree{
				Name:     childName,
				Path:     mainPath,
				Parent:   owner,
				Children: make(map[string]*ModTree),
			}
			continue
		}

		modFile, _ := resolveExternalModPath(mainPath, name, isCrateRoot, stmt.Mod)
		if modFile == "" {
			// Skip missing cfg-gated / build.rs-generated modules rather than failing the whole crate tree.
			continue
		}
		node, err := makeModTree(modFile, childName, owner, false, index)
		if err != nil {
			return nil, err
		}
		owner.Children[childName] = node
	}

	return modTree, nil
}

func (m *ModTree) FindByPath(absPath string) *ModTree {
	if m == nil || m.pathIndex == nil {
		return nil
	}
	return m.pathIndex[filepath.Clean(absPath)]
}

func (m *ModTree) Search(modChain []string) *ModTree {
	current := m
	for _, mod := range modChain {
		if mod == self {
			continue
		} else if mod == super {
			if current.Parent == nil {
				return nil
			}
			current = current.Parent
		} else if child, ok := current.Children[mod]; ok {
			current = child
		} else {
			return nil
		}
	}
	return current
}
