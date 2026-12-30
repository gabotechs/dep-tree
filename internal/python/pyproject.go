package python

import (
	"maps"
	"path/filepath"
	"slices"

	"github.com/BurntSushi/toml"
	"github.com/gabotechs/dep-tree/internal/utils"
)

const pyProjectFile = "pyproject.toml"

type pyProjectInfo struct {
	rootDir        string
	searchDirs     []string
	hasUvWorkspace bool
}

type rawPyProject struct {
	Tool struct {
		UV struct {
			Workspace *struct {
				Members []string `toml:"members"`
				Exclude []string `toml:"exclude"`
			} `toml:"workspace"`
			Sources map[string]any `toml:"sources"`
		} `toml:"uv"`
		Setuptools struct {
			PackageDir map[string]string `toml:"package-dir"`
			Packages   struct {
				Find struct {
					Where []string `toml:"where"`
				} `toml:"find"`
			} `toml:"packages"`
		} `toml:"setuptools"`
		Poetry struct {
			Packages []struct {
				From string `toml:"from"`
			} `toml:"packages"`
		} `toml:"poetry"`
		PDM struct {
			Build struct {
				PackageDir string `toml:"package-dir"`
			} `toml:"build"`
		} `toml:"pdm"`
		Hatch struct {
			Build struct {
				Targets struct {
					Wheel struct {
						Packages []string `toml:"packages"`
					} `toml:"wheel"`
				} `toml:"targets"`
			} `toml:"build"`
		} `toml:"hatch"`
		Pytest struct {
			IniOptions struct {
				PythonPath []string `toml:"pythonpath"`
			} `toml:"ini_options"`
		} `toml:"pytest"`
		Pyright struct {
			ExtraPaths []string `toml:"extraPaths"`
		} `toml:"pyright"`
	} `toml:"tool"`
}

func isSrcLayoutDir(dir string) bool {
	return utils.DirExists(dir) &&
		!utils.FileExists(filepath.Join(dir, "__init__.py")) &&
		!utils.FileExists(filepath.Join(dir, "__init__.pyi"))
}

type dirSet struct {
	seen map[string]struct{}
	dirs []string
}

func newDirSet() *dirSet {
	return &dirSet{seen: make(map[string]struct{})}
}

func (s *dirSet) add(dir string) {
	if dir == "" {
		return
	}
	clean := filepath.Clean(dir)
	if _, ok := s.seen[clean]; ok || !utils.DirExists(clean) {
		return
	}
	s.seen[clean] = struct{}{}
	s.dirs = append(s.dirs, clean)
}

func (s *dirSet) addRel(rootDir, rel string) {
	if rel == "" {
		return
	}
	if !filepath.IsAbs(rel) {
		rel = filepath.Join(rootDir, rel)
	}
	s.add(rel)
}

func (s *dirSet) addWithSrc(dir string) {
	s.add(dir)
	if srcDir := filepath.Join(dir, "src"); isSrcLayoutDir(srcDir) {
		s.add(srcDir)
	}
}

func collectUVSourcePaths(rootDir string, sources map[string]any, ds *dirSet) {
	addFromMap := func(m map[string]any) {
		if p, ok := m["path"].(string); ok && p != "" {
			if !filepath.IsAbs(p) {
				p = filepath.Join(rootDir, p)
			}
			ds.addWithSrc(p)
		}
	}
	// Go randomizes map iteration order. Go through the keys in sorted order so that
	// the search dirs, and the file an import resolves to, are the same on every run.
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		switch v := sources[name].(type) {
		case map[string]any:
			addFromMap(v)
		case []map[string]any:
			for _, item := range v {
				addFromMap(item)
			}
		case []any:
			for _, item := range v {
				if m, ok := item.(map[string]any); ok {
					addFromMap(m)
				}
			}
		}
	}
}

func expandUVWorkspaceMembers(rootDir string, members, excludes []string) []string {
	excluded := make(map[string]struct{})
	for _, pat := range excludes {
		matches, _ := filepath.Glob(filepath.Join(rootDir, pat))
		for _, m := range matches {
			excluded[filepath.Clean(m)] = struct{}{}
		}
	}

	ds := newDirSet()
	for _, pat := range members {
		matches, _ := filepath.Glob(filepath.Join(rootDir, pat))
		for _, m := range matches {
			if _, isExcl := excluded[filepath.Clean(m)]; !isExcl {
				ds.add(m)
			}
		}
	}
	return ds.dirs
}

func collectSourceDirs(absRoot string, raw *rawPyProject, ds *dirSet) {
	for _, dir := range raw.Tool.Setuptools.Packages.Find.Where {
		ds.addRel(absRoot, dir)
	}
	for _, pkg := range slices.Sorted(maps.Keys(raw.Tool.Setuptools.PackageDir)) {
		ds.addRel(absRoot, raw.Tool.Setuptools.PackageDir[pkg])
	}
	for _, pkg := range raw.Tool.Poetry.Packages {
		ds.addRel(absRoot, pkg.From)
	}
	ds.addRel(absRoot, raw.Tool.PDM.Build.PackageDir)
	for _, pkg := range raw.Tool.Hatch.Build.Targets.Wheel.Packages {
		if parent := filepath.Dir(pkg); parent != "." && parent != "" {
			ds.addRel(absRoot, parent)
		}
	}
	for _, dir := range raw.Tool.Pytest.IniOptions.PythonPath {
		ds.addRel(absRoot, dir)
	}
	for _, dir := range raw.Tool.Pyright.ExtraPaths {
		ds.addRel(absRoot, dir)
	}
	collectUVSourcePaths(absRoot, raw.Tool.UV.Sources, ds)
	if srcDir := filepath.Join(absRoot, "src"); isSrcLayoutDir(srcDir) {
		ds.add(srcDir)
	}
}

func _readPyProject(rootDir string) *pyProjectInfo {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		absRoot = rootDir
	}
	info := &pyProjectInfo{rootDir: absRoot}
	ds := newDirSet()

	tomlPath := filepath.Join(absRoot, pyProjectFile)
	if utils.FileExists(tomlPath) {
		var raw rawPyProject
		if _, err := toml.DecodeFile(tomlPath, &raw); err == nil {
			collectSourceDirs(absRoot, &raw, ds)

			if raw.Tool.UV.Workspace != nil {
				info.hasUvWorkspace = true
				for _, mDir := range expandUVWorkspaceMembers(absRoot, raw.Tool.UV.Workspace.Members, raw.Tool.UV.Workspace.Exclude) {
					ds.addWithSrc(mDir)
					if mDir != absRoot && utils.FileExists(filepath.Join(mDir, pyProjectFile)) {
						var memberRaw rawPyProject
						if _, err := toml.DecodeFile(filepath.Join(mDir, pyProjectFile), &memberRaw); err == nil {
							collectSourceDirs(mDir, &memberRaw, ds)
						}
					}
				}
			}
			info.searchDirs = ds.dirs
			return info
		}
	}

	if srcDir := filepath.Join(absRoot, "src"); isSrcLayoutDir(srcDir) {
		ds.add(srcDir)
	}
	info.searchDirs = ds.dirs
	return info
}

var readPyProject = utils.Cached1In1Out(_readPyProject)

func _findEnclosingPyWorkspace(startDir string) *pyProjectInfo {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		dir = startDir
	}
	for {
		if utils.FileExists(filepath.Join(dir, pyProjectFile)) {
			if info := readPyProject(dir); info != nil && info.hasUvWorkspace {
				return info
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

var findEnclosingPyWorkspace = utils.Cached1In1Out(_findEnclosingPyWorkspace)
