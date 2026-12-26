package golang

import (
	"fmt"
	"maps"
	"path/filepath"
	"strings"

	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/gabotechs/dep-tree/internal/utils"
)

var Extensions = []string{
	"go",
}

type Language struct {
	Cfg          *Config
	GoMod        GoMod
	Root         utils.SourcesRoot
	RelRoot      string
	LocalModules map[string]string
}

func NewLanguage(dir string, cfg *Config) (*Language, error) {
	absPath, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	sourcesRoot := findClosestDirWithRootFile(absPath)
	if sourcesRoot == nil {
		return nil, fmt.Errorf("no go.mod file found in any parent directory of %s", dir)
	}
	goMod, err := ParseGoMod(filepath.Join(sourcesRoot.AbsDir, sourcesRoot.FoundFile))
	if err != nil {
		return nil, err
	}

	localModules := map[string]string{
		goMod.Module: sourcesRoot.AbsDir,
	}
	maps.Copy(localModules, goMod.Replaces)

	relRoot := sourcesRoot.AbsDir
	if workRoot := findClosestGoWork(sourcesRoot.AbsDir); workRoot != nil {
		if work, workErr := ParseGoWork(filepath.Join(workRoot.AbsDir, workRoot.FoundFile)); workErr == nil {
			relRoot = work.Dir
			for _, useDir := range work.UseDirs {
				if useMod, modErr := ParseGoMod(filepath.Join(useDir, "go.mod")); modErr == nil {
					localModules[useMod.Module] = useDir
					for modPath, targetDir := range useMod.Replaces {
						if _, exists := localModules[modPath]; !exists {
							localModules[modPath] = targetDir
						}
					}
				}
			}
			maps.Copy(localModules, work.Replaces)
		}
	}

	return &Language{
		Cfg:          cfg,
		GoMod:        *goMod,
		Root:         *sourcesRoot,
		RelRoot:      relRoot,
		LocalModules: localModules,
	}, nil
}

func (l *Language) resolveLocalImportDir(importPath string) string {
	bestMod := ""
	bestDir := ""
	for modPath, modDir := range l.LocalModules {
		if importPath == modPath || strings.HasPrefix(importPath, modPath+"/") {
			if len(modPath) > len(bestMod) {
				bestMod = modPath
				bestDir = modDir
			}
		}
	}
	if bestMod == "" {
		return ""
	}
	if rel, ok := strings.CutPrefix(importPath, bestMod+"/"); ok {
		return filepath.Join(bestDir, rel)
	}
	return bestDir
}

func (l *Language) ParseFile(path string) (*language.FileInfo, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	file, err := NewFile(path)
	if err != nil {
		return nil, err
	}

	relBase := l.RelRoot
	if relBase == "" {
		relBase = l.Root.AbsDir
	}
	relPath, _ := filepath.Rel(relBase, absPath)

	return &language.FileInfo{
		Content: file,
		AbsPath: absPath,
		RelPath: relPath,
		Package: file.Package.Name,
		Size:    file.TokenFile.Size(),
		Loc:     file.TokenFile.LineCount(),
	}, nil
}

var findClosestDirWithRootFile = utils.MakeCachedFindClosestDirWithRootFile([]string{
	"go.mod",
})

var findClosestGoWork = utils.MakeCachedFindClosestDirWithRootFile([]string{
	"go.work",
})
