package js

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gabotechs/dep-tree/internal/utils"
	"github.com/tailscale/hujson"
)

const tsConfigFile = "tsconfig.json"
const jsConfigFile = "jsconfig.json"
const configDirPlaceholder = "${configDir}"

type CompilerOptions struct {
	BaseUrl string              `json:"baseUrl,omitempty"`
	Paths   map[string][]string `json:"paths,omitempty"`
}

type TsConfigReference struct {
	Path string `json:"path"`
}

type TsConfig struct {
	path            string
	Extends         any                 `json:"extends,omitempty"`
	References      []TsConfigReference `json:"references,omitempty"`
	CompilerOptions CompilerOptions     `json:"compilerOptions,omitempty"`
}

var ParseTsConfig = utils.Cached1In1OutErr(func(filePath string) (TsConfig, error) {
	return parseTsConfigWithVisited(filePath, map[string]struct{}{})
})

func parseTsConfigWithVisited(filePath string, visited map[string]struct{}) (TsConfig, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return TsConfig{}, err
	}
	if _, seen := visited[absPath]; seen {
		return TsConfig{}, nil
	}
	visited[absPath] = struct{}{}
	defer delete(visited, absPath)

	var tsConfig TsConfig
	data, err := os.ReadFile(filePath)
	if err != nil {
		return TsConfig{}, err
	}
	standard, err := hujson.Standardize(data)
	if err != nil {
		return TsConfig{}, err
	}
	if err = json.Unmarshal(standard, &tsConfig); err != nil {
		return TsConfig{}, err
	}
	tsConfig.path = filepath.Dir(filePath)

	if extendsList := tsConfig.extendsPaths(); len(extendsList) > 0 {
		merged := TsConfig{
			path: tsConfig.path,
			CompilerOptions: CompilerOptions{
				Paths: make(map[string][]string),
			},
		}
		for _, ext := range extendsList {
			parentPath := resolveTsConfigRefPath(tsConfig.path, ext)
			if parentPath == "" {
				continue
			}
			parent, err := parseTsConfigWithVisited(parentPath, visited)
			if err != nil {
				continue
			}
			mergeTsConfigInto(&merged, parent, true)
		}
		mergeTsConfigInto(&merged, tsConfig, true)
		tsConfig.CompilerOptions = merged.CompilerOptions
	}

	// Solution-style tsconfig.json (e.g. Vite templates with "files": [] and "references"):
	// inherit compilerOptions from referenced configs if this config defines neither baseUrl nor paths.
	if tsConfig.CompilerOptions.BaseUrl == "" && len(tsConfig.CompilerOptions.Paths) == 0 && len(tsConfig.References) > 0 {
		for _, ref := range tsConfig.References {
			refPath := resolveTsConfigRefPath(tsConfig.path, ref.Path)
			if refPath == "" {
				continue
			}
			refCfg, err := parseTsConfigWithVisited(refPath, visited)
			if err != nil {
				continue
			}
			mergeTsConfigInto(&tsConfig, refCfg, false)
		}
	}

	return tsConfig, nil
}

func (t *TsConfig) extendsPaths() []string {
	switch v := t.Extends.(type) {
	case string:
		if v == "" {
			return nil
		}
		return []string{v}
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func resolveTsConfigRefPath(baseDir string, ref string) string {
	if ref == "" {
		return ""
	}
	var candidate string
	if filepath.IsAbs(ref) {
		candidate = ref
	} else if strings.HasPrefix(ref, ".") {
		candidate = filepath.Join(baseDir, ref)
	} else {
		// Non-relative extends (e.g. "@tsconfig/node22/tsconfig.json") point into node_modules.
		return ""
	}
	if utils.DirExists(candidate) {
		nested := filepath.Join(candidate, tsConfigFile)
		if utils.FileExists(nested) {
			return nested
		}
		return ""
	}
	if utils.FileExists(candidate) {
		return candidate
	}
	if !strings.HasSuffix(candidate, ".json") && utils.FileExists(candidate+".json") {
		return candidate + ".json"
	}
	return ""
}

func trimConfigDir(target string) (string, bool) {
	if target == configDirPlaceholder {
		return "", true
	}
	if rest, ok := strings.CutPrefix(target, configDirPlaceholder+"/"); ok {
		return rest, true
	}
	return strings.CutPrefix(target, configDirPlaceholder+string(os.PathSeparator))
}

func expandConfigDir(target string, configDir string) string {
	if rest, ok := trimConfigDir(target); ok {
		return filepath.Join(configDir, rest)
	}
	return target
}

func rebaseTsConfigPath(sourceDir string, sourceBaseUrl string, target string) string {
	if _, hasPlaceholder := trimConfigDir(target); hasPlaceholder || filepath.IsAbs(target) {
		return target
	}
	absSourceDir, err := filepath.Abs(sourceDir)
	if err != nil {
		return filepath.Join(sourceDir, sourceBaseUrl, target)
	}
	base := absSourceDir
	if _, hasPlaceholder := trimConfigDir(sourceBaseUrl); sourceBaseUrl != "" && !hasPlaceholder {
		if filepath.IsAbs(sourceBaseUrl) {
			base = sourceBaseUrl
		} else {
			base = filepath.Join(absSourceDir, sourceBaseUrl)
		}
	}
	return filepath.Join(base, target)
}

func mergeTsConfigInto(dst *TsConfig, src TsConfig, overwrite bool) {
	sameDir := src.path == dst.path
	if src.CompilerOptions.BaseUrl != "" && (overwrite || dst.CompilerOptions.BaseUrl == "") {
		_, hasPlaceholder := trimConfigDir(src.CompilerOptions.BaseUrl)
		if sameDir || hasPlaceholder || filepath.IsAbs(src.CompilerOptions.BaseUrl) {
			dst.CompilerOptions.BaseUrl = src.CompilerOptions.BaseUrl
		} else {
			dst.CompilerOptions.BaseUrl = rebaseTsConfigPath(src.path, "", src.CompilerOptions.BaseUrl)
		}
	}
	if len(src.CompilerOptions.Paths) == 0 {
		return
	}
	if dst.CompilerOptions.Paths == nil {
		dst.CompilerOptions.Paths = make(map[string][]string, len(src.CompilerOptions.Paths))
	}
	for k, targets := range src.CompilerOptions.Paths {
		if !overwrite {
			if _, exists := dst.CompilerOptions.Paths[k]; exists {
				continue
			}
		}
		rebased := make([]string, len(targets))
		for i, target := range targets {
			if sameDir {
				rebased[i] = target
			} else {
				rebased[i] = rebaseTsConfigPath(src.path, src.CompilerOptions.BaseUrl, target)
			}
		}
		dst.CompilerOptions.Paths[k] = rebased
	}
}

func (t *TsConfig) ResolveFromBaseUrl(unresolved string) string {
	if t.CompilerOptions.BaseUrl == "" {
		return ""
	}
	baseUrl := expandConfigDir(t.CompilerOptions.BaseUrl, t.path)
	if filepath.IsAbs(baseUrl) {
		return filepath.Join(baseUrl, unresolved)
	}
	return filepath.Join(t.path, baseUrl, unresolved)
}

type pathMatch struct {
	exact     bool
	prefixLen int
	suffixLen int
	pattern   string
	matched   string
	wildcard  bool
	targets   []string
}

func matchTsConfigPath(pattern, unresolved string, targets []string) (pathMatch, bool) {
	if prefix, suffix, hasStar := strings.Cut(pattern, "*"); hasStar {
		if len(unresolved) >= len(prefix)+len(suffix) &&
			strings.HasPrefix(unresolved, prefix) &&
			strings.HasSuffix(unresolved, suffix) {
			return pathMatch{
				prefixLen: len(prefix),
				suffixLen: len(suffix),
				pattern:   pattern,
				matched:   unresolved[len(prefix) : len(unresolved)-len(suffix)],
				wildcard:  true,
				targets:   targets,
			}, true
		}
		return pathMatch{}, false
	}
	if unresolved == pattern {
		return pathMatch{
			exact:     true,
			prefixLen: len(pattern),
			pattern:   pattern,
			targets:   targets,
		}, true
	}
	if strings.HasPrefix(unresolved, pattern) &&
		(strings.HasSuffix(pattern, "/") || unresolved[len(pattern)] == '/') {
		return pathMatch{
			prefixLen: len(pattern),
			pattern:   pattern,
			matched:   unresolved[len(pattern):],
			targets:   targets,
		}, true
	}
	return pathMatch{}, false
}

func (t *TsConfig) ResolveFromPaths(unresolved string) []string {
	var matches []pathMatch

	for pattern, searchPaths := range t.CompilerOptions.Paths {
		if m, ok := matchTsConfigPath(pattern, unresolved, searchPaths); ok {
			matches = append(matches, m)
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].exact != matches[j].exact {
			return matches[i].exact
		}
		if matches[i].prefixLen != matches[j].prefixLen {
			return matches[i].prefixLen > matches[j].prefixLen
		}
		if matches[i].suffixLen != matches[j].suffixLen {
			return matches[i].suffixLen > matches[j].suffixLen
		}
		return matches[i].pattern < matches[j].pattern
	})

	baseUrl := expandConfigDir(t.CompilerOptions.BaseUrl, t.path)
	var candidates []string
	for _, m := range matches {
		for _, searchPath := range m.targets {
			resolved := searchPath + m.matched
			if m.wildcard {
				resolved = strings.Replace(searchPath, "*", m.matched, 1)
			}
			resolved = expandConfigDir(resolved, t.path)
			switch {
			case filepath.IsAbs(resolved):
				candidates = append(candidates, filepath.Clean(resolved))
			case filepath.IsAbs(baseUrl):
				candidates = append(candidates, filepath.Join(baseUrl, resolved))
			default:
				candidates = append(candidates, filepath.Join(t.path, baseUrl, resolved))
			}
		}
	}
	return candidates
}
