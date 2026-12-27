package rust

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/gabotechs/dep-tree/internal/utils"
)

const CargoTomlFile = "Cargo.toml"
const cargoTomlFile = "cargo.toml"

type packageDefinition struct {
	Name      string `toml:"name"`
	Workspace string `toml:"workspace"`
}

type targetSpec struct {
	Name string `toml:"name"`
	Path string `toml:"path"`
}

type localDependency struct {
	Path string
}

type CargoToml struct {
	// directory where the Cargo.toml file is located.
	path              string
	PackageDefinition packageDefinition `toml:"package"`
	// Normalized crate name (hyphens replaced with underscores) -> local path dependency.
	Dependencies map[string]localDependency
	Lib          *targetSpec
	Bins         []targetSpec
	// Workspace root directory if this crate is part of a Cargo workspace.
	workspaceRoot string
}

func normalizeCrateName(name string) string {
	return strings.ReplaceAll(name, "-", "_")
}

type rawWorkspace struct {
	Dependencies map[string]any `toml:"dependencies"`
}

type rawTargetSection struct {
	Dependencies      map[string]any `toml:"dependencies"`
	DevDependencies   map[string]any `toml:"dev-dependencies"`
	BuildDependencies map[string]any `toml:"build-dependencies"`
}

type rawCargoToml struct {
	PackageDefinition packageDefinition           `toml:"package"`
	Lib               *targetSpec                 `toml:"lib"`
	Bins              []targetSpec                `toml:"bin"`
	Workspace         *rawWorkspace               `toml:"workspace"`
	Dependencies      map[string]any              `toml:"dependencies"`
	DevDependencies   map[string]any              `toml:"dev-dependencies"`
	BuildDependencies map[string]any              `toml:"build-dependencies"`
	Target            map[string]rawTargetSection `toml:"target"`
}

func resolveCargoTomlPath(path string) (string, string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", "", err
	}
	if filepath.Base(path) != cargoTomlFile && filepath.Base(path) != CargoTomlFile {
		fullPath := filepath.Join(path, CargoTomlFile)
		if !utils.FileExists(fullPath) {
			fullPath = filepath.Join(path, cargoTomlFile)
		}
		return fullPath, path, nil
	}
	return path, filepath.Dir(path), nil
}

// readRawCargoToml decodes a Cargo.toml without resolving workspace inheritance (avoiding cycles).
var readRawCargoToml = utils.Cached1In2Out(func(path string) (*rawCargoToml, error) {
	fullPath, _, err := resolveCargoTomlPath(path)
	if err != nil {
		return nil, err
	}
	var decoded rawCargoToml
	if _, err := toml.DecodeFile(fullPath, &decoded); err != nil {
		return nil, err
	}
	return &decoded, nil
})

func findEnclosingWorkspace(crateDir string, explicitWorkspace string) (string, *rawWorkspace) {
	if explicitWorkspace != "" {
		wsDir := explicitWorkspace
		if !filepath.IsAbs(wsDir) {
			wsDir = filepath.Join(crateDir, wsDir)
		}
		wsDir = filepath.Clean(wsDir)
		if raw, err := readRawCargoToml(wsDir); err == nil && raw.Workspace != nil {
			return wsDir, raw.Workspace
		}
	}

	dir := filepath.Dir(crateDir)
	if dir == crateDir {
		return "", nil
	}
	for {
		for _, name := range []string{CargoTomlFile, cargoTomlFile} {
			candidate := filepath.Join(dir, name)
			if utils.FileExists(candidate) {
				if raw, err := readRawCargoToml(candidate); err == nil && raw.Workspace != nil {
					return dir, raw.Workspace
				}
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}

func extractDepTables(decoded *rawCargoToml) []map[string]any {
	tables := make([]map[string]any, 0, 3+3*len(decoded.Target))
	tables = append(tables, decoded.DevDependencies, decoded.BuildDependencies, decoded.Dependencies)
	for _, targetName := range slices.Sorted(maps.Keys(decoded.Target)) {
		target := decoded.Target[targetName]
		tables = append(tables, target.DevDependencies, target.BuildDependencies, target.Dependencies)
	}
	return tables
}

func lookupWorkspaceDepPath(wsDir string, ws *rawWorkspace, key string) (string, bool) {
	if ws == nil || ws.Dependencies == nil {
		return "", false
	}
	if entry, ok := ws.Dependencies[key].(map[string]any); ok {
		if p, ok := entry["path"].(string); ok && p != "" {
			if filepath.IsAbs(p) {
				return p, true
			}
			return filepath.Join(wsDir, p), true
		}
	}
	return "", false
}

// readCargoToml parses a Cargo.toml file given its path or the folder where it's placed.
var readCargoToml = utils.Cached1In2Out(func(path string) (*CargoToml, error) {
	fullPath, dir, err := resolveCargoTomlPath(path)
	if err != nil {
		return nil, err
	}
	decoded, err := readRawCargoToml(fullPath)
	if err != nil {
		return nil, err
	}

	var wsDir string
	var ws *rawWorkspace
	if decoded.Workspace != nil {
		wsDir = dir
		ws = decoded.Workspace
	} else {
		wsDir, ws = findEnclosingWorkspace(dir, decoded.PackageDefinition.Workspace)
	}

	result := CargoToml{
		path:              dir,
		PackageDefinition: decoded.PackageDefinition,
		Dependencies:      map[string]localDependency{},
		Lib:               decoded.Lib,
		Bins:              decoded.Bins,
		workspaceRoot:     wsDir,
	}

	for _, deps := range extractDepTables(decoded) {
		for _, k := range slices.Sorted(maps.Keys(deps)) {
			v := deps[k]
			tbl, ok := v.(map[string]any)
			if !ok {
				continue
			}
			crateKey := normalizeCrateName(k)
			if p, ok := tbl["path"].(string); ok && p != "" {
				result.Dependencies[crateKey] = localDependency{Path: p}
				continue
			}
			if wsFlag, ok := tbl["workspace"].(bool); ok && wsFlag {
				lookupKey := k
				if pkgName, ok := tbl["package"].(string); ok && pkgName != "" {
					lookupKey = pkgName
				}
				if resolvedPath, ok := lookupWorkspaceDepPath(wsDir, ws, lookupKey); ok {
					result.Dependencies[crateKey] = localDependency{Path: resolvedPath}
				}
			}
		}
	}
	return &result, nil
})

// findClosestCargoToml starts from a search path and goes up dir by dir
// until a Cargo.toml file is found. If one is found, it returns the
// parsed Cargo.toml file, if none is found, returns nil.
func _findClosestCargoToml(searchPath string) (*CargoToml, error) {
	for _, name := range []string{cargoTomlFile, CargoTomlFile} {
		cargoTomlPath := filepath.Join(searchPath, name)
		if utils.FileExists(cargoTomlPath) {
			return readCargoToml(cargoTomlPath)
		}
	}
	nextSearchPath := filepath.Dir(searchPath)
	if nextSearchPath != searchPath {
		return _findClosestCargoToml(nextSearchPath)
	}
	return nil, nil
}

var findClosestCargoToml = utils.Cached1In1OutErr(_findClosestCargoToml)

var binFallbackPaths = []string{
	filepath.Join("src", "main.rs"),
	"main.rs",
}

func (c *CargoToml) OwnLibName() string {
	if c.Lib != nil && c.Lib.Name != "" {
		return normalizeCrateName(c.Lib.Name)
	}
	if c.PackageDefinition.Name != "" {
		return normalizeCrateName(c.PackageDefinition.Name)
	}
	return ""
}

// LibFile returns the library root file of this crate (if one exists).
func (c *CargoToml) LibFile() string {
	if c.Lib != nil && c.Lib.Path != "" {
		if p := filepath.Join(c.path, c.Lib.Path); utils.FileExists(p) {
			return p
		}
	}
	for _, rel := range []string{filepath.Join("src", "lib.rs"), "lib.rs"} {
		if p := filepath.Join(c.path, rel); utils.FileExists(p) {
			return p
		}
	}
	return ""
}

// TargetRoots returns all known crate root files (lib + bins) for this package.
func (c *CargoToml) TargetRoots() []string {
	seen := make(map[string]struct{})
	var roots []string
	add := func(p string) {
		if p == "" {
			return
		}
		p = filepath.Clean(p)
		if _, ok := seen[p]; !ok && utils.FileExists(p) {
			seen[p] = struct{}{}
			roots = append(roots, p)
		}
	}

	add(c.LibFile())
	for _, rel := range binFallbackPaths {
		add(filepath.Join(c.path, rel))
	}
	for _, bin := range c.Bins {
		if bin.Path != "" {
			add(filepath.Join(c.path, bin.Path))
		}
	}
	binDir := filepath.Join(c.path, "src", "bin")
	if entries, err := os.ReadDir(binDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				add(filepath.Join(binDir, entry.Name(), "main.rs"))
			} else if strings.HasSuffix(entry.Name(), ".rs") {
				add(filepath.Join(binDir, entry.Name()))
			}
		}
	}
	return roots
}

// ModTree lazily builds the ModTree for this specific CargoToml.
//
// First call to this function needs to parse the ModTree, subsequent calls are cached.
func (c *CargoToml) ModTree() (*ModTree, error) {
	mainFile, err := c.MainFile()
	if err != nil {
		return nil, err
	}
	return MakeModTree(mainFile)
}

// ModTreeForFile returns the ModTree and crate root file that owns filePath.
func (c *CargoToml) ModTreeForFile(filePath string) (*ModTree, string, error) {
	absFile, err := filepath.Abs(filePath)
	if err != nil {
		return nil, "", err
	}

	roots := c.TargetRoots()
	for _, root := range roots {
		if root == absFile {
			mt, err := MakeModTree(root)
			return mt, root, err
		}
	}
	for _, root := range roots {
		mt, err := MakeModTree(root)
		if err != nil {
			continue
		}
		if mt.FindByPath(absFile) != nil {
			return mt, root, nil
		}
	}

	// Fallback: if filePath is a standalone target (e.g. tests/*.rs, examples/*.rs, build.rs)
	// not reachable from lib/bin roots, treat it or the default MainFile as root.
	rel, relErr := filepath.Rel(c.path, absFile)
	if relErr == nil {
		first, _, _ := strings.Cut(rel, string(os.PathSeparator))
		if first == "tests" || first == "examples" || first == "benches" || rel == "build.rs" {
			mt, err := MakeModTree(absFile)
			return mt, absFile, err
		}
	}

	mainFile, err := c.MainFile()
	if err != nil {
		return nil, "", err
	}
	mt, err := MakeModTree(mainFile)
	return mt, mainFile, err
}

// MainFile retrieves the main file of the crate (preferring [lib], then src/lib.rs, src/main.rs, [[bin]]).
func (c *CargoToml) MainFile() (string, error) {
	if lib := c.LibFile(); lib != "" {
		return lib, nil
	}
	for _, rel := range binFallbackPaths {
		if p := filepath.Join(c.path, rel); utils.FileExists(p) {
			return p, nil
		}
	}
	for _, bin := range c.Bins {
		if bin.Path != "" {
			if p := filepath.Join(c.path, bin.Path); utils.FileExists(p) {
				return p, nil
			}
		}
	}
	return "", fmt.Errorf("main executable/library Rust file not found for cargo workspace in %s", c.path)
}
