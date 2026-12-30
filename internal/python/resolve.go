package python

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabotechs/dep-tree/internal/utils"
)

func buildFileMap(pythonFiles []string) map[string]string {
	availableFiles := make(map[string]string, len(pythonFiles))
	for _, pythonFile := range pythonFiles {
		fileName := filepath.Base(pythonFile)
		for _, ext := range Extensions {
			if stem, ok := strings.CutSuffix(fileName, "."+ext); ok {
				if _, exists := availableFiles[stem]; !exists {
					availableFiles[stem] = pythonFile
				}
				break
			}
		}
	}
	return availableFiles
}

func findInitFile(dir string) string {
	for _, name := range []string{"__init__.py", "__init__.pyi"} {
		candidate := filepath.Join(dir, name)
		if utils.FileExists(candidate) {
			abs, err := filepath.Abs(candidate)
			if err == nil {
				return abs
			}
			return candidate
		}
	}
	return ""
}

type InitModuleResult struct {
	Path        string
	PythonFiles []string
}

type DirectoryResult struct {
	Path        string
	PythonFiles []string
}

type FileResult struct {
	Path string
}

type ResolveResult struct {
	InitModule *InitModuleResult
	Directory  *DirectoryResult
	File       *FileResult
}

func _pythonFilesInDir(dir string) []string {
	result, _ := os.ReadDir(dir)
	var pythonFiles []string
	for _, entry := range result {
		if entry.IsDir() {
			continue
		}
		for _, ext := range Extensions {
			if strings.HasSuffix(entry.Name(), "."+ext) {
				pythonFiles = append(pythonFiles, filepath.Join(dir, entry.Name()))
				break
			}
		}
	}
	return pythonFiles
}

var pythonFilesInDir = utils.Cached1In1Out(_pythonFilesInDir)

// resolveFromSlicesAndSearchPath returns a resolved Python file, package __init__, or directory.
func resolveFromSlicesAndSearchPath(searchPath string, slices []string) *ResolveResult {
	fullFileOrDir := filepath.Join(append([]string{searchPath}, slices...)...)

	// If there is a Python file, we are done.
	for _, ext := range Extensions {
		if utils.FileExists(fullFileOrDir + "." + ext) {
			abs, _ := filepath.Abs(fullFileOrDir + "." + ext)
			return &ResolveResult{File: &FileResult{Path: abs}}
		}
	}

	// If there was not a Python file, it should be a dir.
	if !utils.DirExists(fullFileOrDir) {
		return nil
	}

	pythonFiles := pythonFilesInDir(fullFileOrDir)
	// If there is an __init__.py or __init__.pyi file, we must be referring to that one.
	if initFile := findInitFile(fullFileOrDir); initFile != "" {
		return &ResolveResult{InitModule: &InitModuleResult{
			Path:        initFile,
			PythonFiles: pythonFiles,
		}}
	}
	// Otherwise, the whole folder is being imported.
	abs, _ := filepath.Abs(fullFileOrDir)
	return &ResolveResult{Directory: &DirectoryResult{
		PythonFiles: pythonFiles,
		Path:        abs,
	}}
}

// ResolveRelative cannot return nil unless an error happened.
//
// In contrast to ResolveAbsolute, this method can return an error as a relative import is
// always expected to be found.
func ResolveRelative(slices []string, dir string, stepsBack int) (*ResolveResult, error) {
	back := make([]string, 0, stepsBack+1)
	back = append(back, dir)
	for i := 0; i < stepsBack; i++ {
		back = append(back, "..")
	}
	searchPath := filepath.Join(back...)
	result := resolveFromSlicesAndSearchPath(searchPath, slices)
	if result == nil {
		return nil, fmt.Errorf(
			"could not resolve relative import from %s to %s/%s",
			dir,
			searchPath,
			strings.Join(slices, "/"),
		)
	}
	return result, nil
}

var findClosestDirWithRootFile = utils.MakeCachedFindClosestDirWithRootFile([]string{
	"pyproject.toml",
	"uv.lock",
	"pdm.lock",
	"setup.py",
	"setup.cfg",
	"poetry.toml",
	"poetry.lock",
	"Pipfile",
	"requirements.txt",
	".pylintrc",
	".git/index",
})

// ResolveAbsolute never fails; if nothing is found it returns nil (assumed third-party/stdlib).
func (l *Language) ResolveAbsolute(slices []string, currDir string) *ResolveResult {
	ds := newDirSet()
	// Python looks in the folder of the importing file only if that file is run as a script.
	// This is unusual for a file inside a package, so there it is the last place to search.
	inPackage := findInitFile(currDir) != ""
	if !inPackage {
		ds.add(currDir)
	}
	if dirWithRootFile := findClosestDirWithRootFile(currDir); dirWithRootFile != nil {
		ds.add(dirWithRootFile.AbsDir)
		if info := readPyProject(dirWithRootFile.AbsDir); info != nil {
			for _, d := range info.searchDirs {
				ds.add(d)
			}
		}
		if ws := findEnclosingPyWorkspace(dirWithRootFile.AbsDir); ws != nil && ws.rootDir != dirWithRootFile.AbsDir {
			ds.add(ws.rootDir)
			for _, d := range ws.searchDirs {
				ds.add(d)
			}
		}
	}
	if l.cfg != nil {
		for _, p := range l.cfg.PythonPath {
			ds.add(p)
		}
	}
	// `import json` in a package that has its own json.py still means the standard library.
	if inPackage && len(slices) > 0 && !stdlibModules[slices[0]] {
		ds.add(currDir)
	}

	for _, searchPath := range ds.dirs {
		if result := resolveFromSlicesAndSearchPath(searchPath, slices); result != nil {
			return result
		}
	}

	return nil
}
