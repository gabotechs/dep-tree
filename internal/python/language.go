package python

import (
	"os"
	"path/filepath"
	"slices"

	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/gabotechs/dep-tree/internal/python/python_grammar"
)

var Extensions = []string{
	"py",
	"pyi",
	"pyx",
}

type Language struct {
	cfg *Config
}

var _ language.Language = &Language{}

func MakePythonLanguage(cfg *Config) (language.Language, error) {
	cfgCopy := Config{}
	if cfg != nil {
		cfgCopy = *cfg
		cfgCopy.PythonPath = slices.Clone(cfg.PythonPath)
	}

	// Add anything present on PYTHONPATH using the OS-specific path list separator.
	if pp := os.Getenv("PYTHONPATH"); pp != "" {
		cfgCopy.PythonPath = append(cfgCopy.PythonPath, filepath.SplitList(pp)...)
	}
	return &Language{cfg: &cfgCopy}, nil
}

func (l *Language) ParseFile(id string) (*language.FileInfo, error) {
	file, err := python_grammar.Parse(id)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(id)
	if ws := findEnclosingPyWorkspace(dir); ws != nil {
		file.RelPath, _ = filepath.Rel(ws.rootDir, id)
	} else if basePath := findClosestDirWithRootFile(dir); basePath != nil {
		file.RelPath, _ = filepath.Rel(basePath.AbsDir, id)
	}
	// NOTE: Python has no sense of packages
	return file, nil
}
