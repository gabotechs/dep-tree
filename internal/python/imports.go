package python

import (
	"fmt"
	"path/filepath"

	"github.com/gabotechs/dep-tree/internal/language"
	"github.com/gabotechs/dep-tree/internal/python/python_grammar"
)

// handleImport handles an `import` statement, e.g. `import foo` or `import foo, bar.baz as b`.
func (l *Language) handleImport(imp *python_grammar.Import, currDir string) []language.ImportEntry {
	if l.cfg.ExcludeConditionalImports && imp.Indented {
		return nil
	}
	var imports []language.ImportEntry
	for _, target := range imp.AllTargets() {
		resolved := l.ResolveAbsolute(target.Path, currDir)
		if resolved == nil {
			continue
		}
		switch {
		// `import my_file` -> all names from my_file.py are imported.
		case resolved.File != nil:
			imports = append(imports, language.EmptyImport(resolved.File.Path))

		// `import my_module` -> all names from my_module/__init__.py are imported.
		case resolved.InitModule != nil:
			imports = append(imports, language.EmptyImport(resolved.InitModule.Path))

		// `import my_dir` -> all python files inside dir my_dir/*.py are imported, but no specific name.
		case resolved.Directory != nil && !l.cfg.IgnoreDirectoryImports:
			for _, pythonFile := range resolved.Directory.PythonFiles {
				imports = append(imports, language.EmptyImport(pythonFile))
			}
		}
	}
	return imports
}

// handleFromImportAll handles a `from X import *` statement, e.g. `from foo import *`
func handleFromImportAll(resolved *ResolveResult) []language.ImportEntry {
	switch {
	// `from my_file import *` -> all names from my_file.py are imported.
	case resolved.File != nil:
		return []language.ImportEntry{language.AllImport(resolved.File.Path)}

	// `from my_module import *` -> all names from the my_module/__init__.py file are imported.
	case resolved.InitModule != nil:
		return []language.ImportEntry{language.AllImport(resolved.InitModule.Path)}

	// `from my_folder import *` -> nothing is imported.
	case resolved.Directory != nil:
		return nil
	}
	return nil
}

func resolveChildModule(availableFiles map[string]string, dir, name string) string {
	if pythonFile, ok := availableFiles[name]; ok {
		return pythonFile
	}
	return findInitFile(filepath.Join(dir, name))
}

// handleFromImportNames handles a `from X import a, b, c` statement, e.g. `from foo import bar, baz`
func handleFromImportNames(resolved *ResolveResult, names []string) ([]language.ImportEntry, []error) {
	switch {
	// `from my_file import foo, bar` -> names foo and bar from my_file.py are imported.
	case resolved.File != nil:
		return []language.ImportEntry{language.SymbolsImport(names, resolved.File.Path)}, nil

	// `from my_module import foo, bar` -> names may be submodules (foo.py or foo/__init__.py)
	// or symbols exported by my_module/__init__.py.
	case resolved.InitModule != nil:
		availableFiles := buildFileMap(resolved.InitModule.PythonFiles)
		pkgDir := filepath.Dir(resolved.InitModule.Path)

		var imports []language.ImportEntry
		var namesFromInit []string
		for _, name := range names {
			if child := resolveChildModule(availableFiles, pkgDir, name); child != "" {
				imports = append(imports, language.EmptyImport(child))
			} else {
				namesFromInit = append(namesFromInit, name)
			}
		}
		if namesFromInit != nil {
			imports = append(imports, language.SymbolsImport(namesFromInit, resolved.InitModule.Path))
		}
		return imports, nil

	// `from my_folder import a, b` -> resolve every name against files or subpackages in the namespace directory.
	case resolved.Directory != nil:
		availableFiles := buildFileMap(resolved.Directory.PythonFiles)
		var imports []language.ImportEntry
		var errs []error
		for _, name := range names {
			if child := resolveChildModule(availableFiles, resolved.Directory.Path, name); child != "" {
				imports = append(imports, language.EmptyImport(child))
			} else {
				errs = append(errs, fmt.Errorf(
					"cannot import file %s.py from directory %s",
					name,
					resolved.Directory.Path,
				))
			}
		}
		return imports, errs
	}
	return nil, nil
}

func (l *Language) handleFromImport(imp *python_grammar.FromImport, currDir string) ([]language.ImportEntry, []error) {
	if l.cfg.ExcludeConditionalImports && imp.Indented {
		return nil, nil
	}

	resolved, err := l.resolveFromImportPath(imp, currDir)
	if err != nil {
		return nil, []error{err}
	}
	if resolved == nil {
		return nil, nil
	}

	if imp.All {
		return handleFromImportAll(resolved), nil
	}
	names := make([]string, len(imp.Names))
	for i, name := range imp.Names {
		names[i] = name.Name
	}
	return handleFromImportNames(resolved, names)
}

func (l *Language) ParseImports(file *language.FileInfo) (*language.ImportsResult, error) {
	imports := make([]language.ImportEntry, 0)
	var errors []error

	content := file.Content.(*python_grammar.File)
	for _, stmt := range content.Statements {
		switch {
		case stmt == nil:
			continue
		case stmt.Import != nil:
			imports = append(imports, l.handleImport(stmt.Import, filepath.Dir(file.AbsPath))...)
		case stmt.FromImport != nil:
			newImports, errs := l.handleFromImport(stmt.FromImport, filepath.Dir(file.AbsPath))
			imports = append(imports, newImports...)
			errors = append(errors, errs...)
		}
	}
	return &language.ImportsResult{Imports: imports, Errors: errors}, nil
}

func (l *Language) resolveFromImportPath(imp *python_grammar.FromImport, currDir string) (*ResolveResult, error) {
	if len(imp.Relative) > 0 {
		return ResolveRelative(imp.Path, currDir, len(imp.Relative)-1)
	}
	return l.ResolveAbsolute(imp.Path, currDir), nil
}
