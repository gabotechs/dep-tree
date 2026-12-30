package js

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gabotechs/dep-tree/internal/utils"
)

const packageJsonFile = "package.json"

type packageJson struct {
	absPath    string
	Main       string         `json:"main,omitempty"`
	Module     string         `json:"module,omitempty"`
	Name       string         `json:"name"`
	Workspaces interface{}    `json:"workspaces"`
	Exports    interface{}    `json:"exports,omitempty"`
	Imports    map[string]any `json:"imports,omitempty"`
}

var readPackageJson = utils.Cached1In2Out(func(path string) (*packageJson, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	fullPath := ""
	dir := ""
	if filepath.Base(path) != packageJsonFile {
		fullPath = filepath.Join(path, packageJsonFile)
		dir = path
	} else {
		fullPath = path
		dir = filepath.Dir(path)
	}
	var result packageJson
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(content, &result)
	if err != nil {
		return nil, fmt.Errorf("error parsing %q: %w", fullPath, err)
	}
	result.absPath = dir
	return &result, nil
})

func castAnyArray[T any](arr []any) []T {
	result := make([]T, len(arr))
	for i, el := range arr {
		result[i] = el.(T)
	}
	return result
}

func (p *packageJson) workspaces() []string {
	switch v := p.Workspaces.(type) {
	case []any:
		return castAnyArray[string](v)
	case map[string]any:
		if packages, ok := v["packages"]; ok {
			if vv, ok := packages.([]any); ok {
				return castAnyArray[string](vv)
			}
		}
	}
	return []string{}
}

var exportConditionPriority = []string{
	"source",
	"development",
	"import",
	"module",
	"default",
	"require",
	"node",
	"browser",
	"types",
}

func resolveConditionalTargets(target any) []string {
	switch v := target.(type) {
	case string:
		if v == "" {
			return nil
		}
		return []string{v}
	case []any:
		var results []string
		for _, item := range v {
			results = append(results, resolveConditionalTargets(item)...)
		}
		return results
	case map[string]any:
		var results []string
		seen := make(map[string]struct{}, len(exportConditionPriority))
		for _, cond := range exportConditionPriority {
			if sub, ok := v[cond]; ok {
				seen[cond] = struct{}{}
				results = append(results, resolveConditionalTargets(sub)...)
			}
		}
		var remaining []string
		for k := range v {
			if _, ok := seen[k]; !ok {
				remaining = append(remaining, k)
			}
		}
		slices.Sort(remaining)
		for _, k := range remaining {
			results = append(results, resolveConditionalTargets(v[k])...)
		}
		return results
	default:
		return nil
	}
}

func matchSubpathPattern(mapping map[string]any, key string) ([]string, bool) {
	if target, ok := mapping[key]; ok {
		return resolveConditionalTargets(target), true
	}

	bestPrefixLen := -1
	bestSuffixLen := -1
	var bestMatch string
	var bestTarget any

	for pattern, target := range mapping {
		prefix, suffix, hasStar := strings.Cut(pattern, "*")
		if !hasStar || len(key) < len(prefix)+len(suffix) {
			continue
		}
		if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, suffix) {
			continue
		}
		if len(prefix) > bestPrefixLen || (len(prefix) == bestPrefixLen && len(suffix) > bestSuffixLen) {
			bestPrefixLen = len(prefix)
			bestSuffixLen = len(suffix)
			bestMatch = key[len(prefix) : len(key)-len(suffix)]
			bestTarget = target
		}
	}

	if bestPrefixLen < 0 {
		return nil, false
	}

	rawTargets := resolveConditionalTargets(bestTarget)
	results := make([]string, 0, len(rawTargets))
	for _, t := range rawTargets {
		results = append(results, strings.ReplaceAll(t, "*", bestMatch))
	}
	return results, true
}

func (p *packageJson) resolveExport(subpath string) []string {
	if p.Exports == nil {
		return nil
	}
	if m, ok := p.Exports.(map[string]any); ok {
		for k := range m {
			if strings.HasPrefix(k, ".") {
				candidates, _ := matchSubpathPattern(m, subpath)
				return candidates
			}
		}
		if subpath == "." {
			return resolveConditionalTargets(m)
		}
		return nil
	}
	if subpath == "." {
		return resolveConditionalTargets(p.Exports)
	}
	return nil
}

func (p *packageJson) resolveExportFile(subpath string) string {
	for _, candidate := range p.resolveExport(subpath) {
		if !filepath.IsAbs(candidate) {
			if resolved := resolveJoined(candidate, filepath.Join(p.absPath, candidate)); resolved != "" {
				return resolved
			}
		}
	}
	return ""
}

func (p *packageJson) fallbackEntry() string {
	for _, field := range []string{p.Module, p.Main} {
		if field != "" {
			if resolved := retrieveWithExt(filepath.Join(p.absPath, field)); resolved != "" {
				return resolved
			}
		}
	}
	return retrieveWithExt(filepath.Join(p.absPath, "index"))
}

func (p *packageJson) index() string {
	// Prefer an explicit root "." export when it resolves to an existing file.
	if fullPath := p.resolveExportFile("."); fullPath != "" {
		return fullPath
	}
	// Try `src/index.*` before `module`/`main` so unbuilt monorepo packages
	// whose `main`/`exports` point to `dist/` still resolve to source files.
	if fullPath := getDirAbsPath(filepath.Join(p.absPath, "src")); fullPath != "" {
		return fullPath
	}
	return p.fallbackEntry()
}
