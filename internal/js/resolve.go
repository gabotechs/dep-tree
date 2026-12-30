package js

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gabotechs/dep-tree/internal/utils"
)

// ResolvePath resolves an unresolved import based on the dir where the import was executed.
//
//nolint:gocyclo
func (l *Language) ResolvePath(unresolved string, dir string) (string, error) {
	absPath := ""
	var err error

	if len(unresolved) == 0 {
		return "", errors.New("import path cannot be empty")
	}

	// 1. If import is relative (".", "./...", "..", "../...").
	if unresolved == "." || unresolved == ".." || strings.HasPrefix(unresolved, "./") || strings.HasPrefix(unresolved, "../") {
		absPath = resolveJoined(unresolved, filepath.Join(dir, unresolved))
		if absPath == "" {
			return "", fmt.Errorf("could not perform relative import for '%s' because the file or dir was not found", unresolved)
		}
		return absPath, nil
	}

	// 2. If import is a package.json subpath import (starting with '#').
	if unresolved[0] == '#' {
		packageJsonPath := findClosestPackageJsonPath(dir)
		if packageJsonPath == "" {
			return "", nil
		}
		pkgJson, err := readPackageJson(packageJsonPath)
		if err != nil {
			return "", err
		}
		candidates, matched := matchSubpathPattern(pkgJson.Imports, unresolved)
		if !matched {
			return "", nil
		}
		for _, candidate := range candidates {
			if strings.HasPrefix(candidate, "./") || candidate == "." {
				if resolved := resolveJoined(candidate, filepath.Join(pkgJson.absPath, candidate)); resolved != "" {
					return resolved, nil
				}
			} else if l.Cfg == nil || l.Cfg.Workspaces {
				workspaces, wsErr := NewWorkspaces(dir)
				if wsErr == nil && workspaces != nil {
					if resolved, _ := workspaces.ResolveFromWorkspaces(candidate); resolved != "" {
						return resolved, nil
					}
				}
			}
		}
		return "", nil
	}

	// 3. If imported from a workspace.
	if l.Cfg == nil || l.Cfg.Workspaces {
		workspaces, err := NewWorkspaces(dir)
		if err != nil {
			return "", err
		}
		absPath, err = workspaces.ResolveFromWorkspaces(unresolved)
		if absPath != "" || err != nil {
			return absPath, err
		}
	}

	// 4. Load the closest tsconfig.json / jsconfig.json file.
	tsConfigRoot := findClosestTsConfigDir(dir)
	if tsConfigRoot == nil {
		return "", nil
	}
	tsConfigPath := filepath.Join(tsConfigRoot.AbsDir, tsConfigRoot.FoundFile)
	tsConfig, err := ParseTsConfig(tsConfigPath)
	if err != nil {
		return "", fmt.Errorf("found TypeScript config file in %s but there was an error reading it: %w", tsConfigPath, err)
	}

	// 4.1 Resolve from baseUrl (when explicitly configured).
	if resolved := tsConfig.ResolveFromBaseUrl(unresolved); resolved != "" {
		absPath = resolveJoined(unresolved, resolved)
		if absPath != "" {
			return absPath, nil
		}
	}

	// 4.2 Resolve from paths override.
	if l.Cfg == nil || l.Cfg.TsConfigPaths {
		candidates := tsConfig.ResolveFromPaths(unresolved)

		for _, candidate := range candidates {
			absPath = resolveJoined(unresolved, candidate)
			if absPath != "" {
				break
			}
		}
		if absPath == "" && len(candidates) > 0 {
			return "", fmt.Errorf("import '%s' was matched to path '%s' in tscofing's paths option, but the resolved path did not match an existing file", unresolved, strings.Join(candidates, "', '"))
		}
		return absPath, nil
	}
	return "", nil
}

// knownExtsLongestFirst checks compound extensions (.d.mts, .d.cts, .d.ts) before single extensions.
var knownExtsLongestFirst = func() []string {
	exts := make([]string, len(Extensions))
	for i, ext := range Extensions {
		exts[i] = "." + ext
	}
	slices.SortFunc(exts, func(a, b string) int {
		return cmp.Compare(len(b), len(a))
	})
	return exts
}()

var tsExtSubstitutions = map[string][]string{
	".js":  {".ts", ".tsx", ".d.ts"},
	".jsx": {".tsx"},
	".mjs": {".mts", ".d.mts"},
	".cjs": {".cts", ".d.cts"},
}

func retrieveWithExt(absPath string) string {
	for _, ext := range knownExtsLongestFirst {
		if strings.HasSuffix(absPath, ext) {
			if utils.FileExists(absPath) {
				return absPath
			}
			if subs, ok := tsExtSubstitutions[ext]; ok {
				base := strings.TrimSuffix(absPath, ext)
				for _, sub := range subs {
					if utils.FileExists(base + sub) {
						return base + sub
					}
				}
			}
			return ""
		}
	}
	for _, ext := range Extensions {
		withExtPath := absPath + "." + ext
		if utils.FileExists(withExtPath) {
			return withExtPath
		}
	}
	return ""
}

// resolveJoined resolves an import path that was already joined to the folder it is relative to.
// The import path itself is still needed, because `./foo/`, `.` and `..` can only be a folder and
// joining drops the trailing slash and the dots.
func resolveJoined(importPath string, joined string) string {
	switch importPath[strings.LastIndex(importPath, "/")+1:] {
	case "", ".", "..":
		return getDirAbsPath(joined)
	default:
		return getFileAbsPath(joined)
	}
}

// getFileAbsPath looks for a file first and only then for a folder, like Node and TypeScript do:
// with both `foo.ts` and `foo/` next to each other, `./foo` is `foo.ts`.
func getFileAbsPath(id string) string {
	absPath, err := filepath.Abs(id)
	if err != nil {
		return ""
	}
	if file := retrieveWithExt(absPath); file != "" {
		return file
	}
	return getDirAbsPath(absPath)
}

func getDirAbsPath(id string) string {
	absPath, err := filepath.Abs(id)
	if err != nil || !utils.DirExists(absPath) {
		return ""
	}
	if pckJson, err := readPackageJson(absPath); err == nil {
		if exported := pckJson.resolveExportFile("."); exported != "" {
			return exported
		}
		return pckJson.fallbackEntry()
	}
	return retrieveWithExt(filepath.Join(absPath, "index"))
}

var findClosestTsConfigDir = utils.MakeCachedFindClosestDirWithRootFile([]string{
	tsConfigFile,
	jsConfigFile,
})

// findPackageJson starts from a search path and goes up dir by dir
// until a package.json file is found. If one is found, it returns the
// dir where it was found and a parsed TsConfig object in case that there
// was also a tsconfig.json file.
func _findClosestPackageJsonPath(searchPath string) string {
	packageJsonPath := filepath.Join(searchPath, packageJsonFile)
	if utils.FileExists(packageJsonPath) {
		return packageJsonPath
	}
	nextSearchPath := filepath.Dir(searchPath)
	if nextSearchPath != searchPath {
		return _findClosestPackageJsonPath(nextSearchPath)
	} else {
		return ""
	}
}

var findClosestPackageJsonPath = utils.Cached1In1Out(_findClosestPackageJsonPath)
