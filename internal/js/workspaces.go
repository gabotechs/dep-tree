package js

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabotechs/dep-tree/internal/utils"
	"gopkg.in/yaml.v3"
)

const pnpmWorkspaceFile = "pnpm-workspace.yaml"

type pnpmWorkspace struct {
	Packages []string `yaml:"packages"`
}

var readPnpmWorkspace = utils.Cached1In2Out(func(path string) (*pnpmWorkspace, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var result pnpmWorkspace
	if err := yaml.Unmarshal(content, &result); err != nil {
		return nil, fmt.Errorf("error parsing %q: %w", path, err)
	}
	return &result, nil
})

type Workspaces struct {
	// ws is a map from packageJson name to absolute path.
	ws map[string]*packageJson
}

func allDirsWithAPackageJson(start string) ([]string, error) {
	dir, err := os.ReadDir(start)
	if err != nil {
		return nil, err
	}
	var result []string
	for _, entry := range dir {
		if entry.IsDir() {
			if entry.Name() == "node_modules" || entry.Name() == ".git" {
				continue
			}
			more, err := allDirsWithAPackageJson(filepath.Join(start, entry.Name()))
			if err != nil {
				return nil, err
			}
			result = append(result, more...)
		} else if entry.Name() == packageJsonFile {
			result = append(result, start)
		}
	}
	return result, nil
}

func searchWorkspaceRoot(searchPath string) (string, []string, error) {
	pnpmPath := filepath.Join(searchPath, pnpmWorkspaceFile)
	if utils.FileExists(pnpmPath) {
		ws, err := readPnpmWorkspace(pnpmPath)
		if err != nil {
			return "", nil, err
		}
		if len(ws.Packages) > 0 {
			return searchPath, ws.Packages, nil
		}
	}
	packageJsonPath := filepath.Join(searchPath, packageJsonFile)
	if utils.FileExists(packageJsonPath) {
		result, err := readPackageJson(packageJsonPath)
		if err != nil {
			return "", nil, err
		}
		if ws := result.workspaces(); len(ws) > 0 {
			return result.absPath, ws, nil
		}
	}
	nextSearchPath := filepath.Dir(searchPath)
	if nextSearchPath != searchPath {
		return searchWorkspaceRoot(nextSearchPath)
	}
	return "", nil, nil
}

func matchesWorkspacePatterns(rel string, patterns []string) (bool, error) {
	matched := false
	for _, pattern := range patterns {
		pattern, negated := strings.CutPrefix(pattern, "!")
		pattern = strings.TrimSuffix(pattern, "/")
		ok, err := utils.GlobstarMatch(pattern, rel)
		if err != nil {
			return false, err
		}
		if ok {
			matched = !negated
		}
	}
	return matched, nil
}

var NewWorkspaces = utils.Cached1In1OutErr(func(searchPath string) (*Workspaces, error) {
	searchPath, err := filepath.Abs(searchPath)
	if err != nil {
		return nil, err
	}
	rootDir, patterns, err := searchWorkspaceRoot(searchPath)
	if err != nil {
		return nil, err
	}
	if rootDir == "" {
		return nil, nil
	}
	dirsWithAPackageJson, err := allDirsWithAPackageJson(rootDir)
	if err != nil {
		return nil, err
	}
	workspacesMap := map[string]*packageJson{}

	for _, dir := range dirsWithAPackageJson {
		rel, _ := filepath.Rel(rootDir, dir)
		match, err := matchesWorkspacePatterns(rel, patterns)
		if err != nil {
			return nil, err
		}
		if match {
			pkgJson, err := readPackageJson(dir)
			if err != nil {
				return nil, err
			}
			if pkgJson.Name != "" {
				workspacesMap[pkgJson.Name] = pkgJson
			}
		}
	}
	return &Workspaces{ws: workspacesMap}, nil
})

func (w *Workspaces) ResolveFromWorkspaces(unresolved string) (string, error) {
	if w == nil {
		return "", nil
	}
	slices := strings.SplitN(unresolved, "/", 2)
	firstSlice := slices[0]
	rest := ""
	if len(slices) > 1 {
		rest = slices[1]
	}
	var pkgJson *packageJson
	for {
		entry, ok := w.ws[firstSlice]
		if ok {
			pkgJson = entry
			break
		} else if rest == "" {
			return "", nil
		} else {
			slices = strings.SplitN(rest, "/", 2)
			firstSlice += "/" + slices[0]
			rest = ""
			if len(slices) > 1 {
				rest = slices[1]
			}
		}
	}
	var fullPath string
	if rest == "" {
		fullPath = pkgJson.index()
		if fullPath == "" {
			return "", fmt.Errorf("workspace '%s' has no index file", pkgJson.absPath)
		}
		return fullPath, nil
	}
	if exported := pkgJson.resolveExportFile("./" + rest); exported != "" {
		return exported, nil
	}
	fullPath = filepath.Join(pkgJson.absPath, rest)
	result := resolveJoined(rest, fullPath)
	if result == "" {
		return "", fmt.Errorf("path '%s' matched workspace '%s', but no file '%s' does not exist", unresolved, firstSlice, fullPath)
	}
	return result, nil
}
