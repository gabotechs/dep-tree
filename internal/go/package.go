package golang

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gabotechs/dep-tree/internal/utils"
)

type File struct {
	AstFile   *ast.File
	TokenFile *token.File
	Package   *Package
	AbsPath   string
	IsTest    bool
}

func declaredSymbols(f *ast.File) []string {
	var symbols []string
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil && d.Name != nil && d.Name.Name != "_" {
				symbols = append(symbols, d.Name.Name)
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name != nil && s.Name.Name != "_" {
						symbols = append(symbols, s.Name.Name)
					}
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if name != nil && name.Name != "_" {
							symbols = append(symbols, name.Name)
						}
					}
				}
			}
		}
	}
	return symbols
}

func newPackage(name string) *Package {
	return &Package{
		Name:             name,
		SymbolToFile:     make(map[string]*File),
		TestSymbolToFile: make(map[string]*File),
		AbsPathToFile:    make(map[string]*File),
	}
}

func _newFile(path string) (*File, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	absDir := filepath.Dir(absPath)
	pkgs, err := PackagesInDir(absDir)
	if err != nil {
		return nil, err
	}

	for _, pkg := range pkgs {
		if file, ok := pkg.AbsPathToFile[absPath]; ok {
			return file, nil
		}
	}

	// Fallback for an explicitly requested file excluded by host build tags (e.g. foo_linux.go on macOS).
	if info, statErr := os.Stat(absPath); statErr == nil && !info.IsDir() && strings.HasSuffix(absPath, ".go") {
		fset := token.NewFileSet()
		astFile, parseErr := parser.ParseFile(fset, absPath, nil, 0)
		if parseErr != nil {
			return nil, parseErr
		}
		var targetPkg *Package
		for _, pkg := range pkgs {
			if pkg.Name == astFile.Name.Name {
				targetPkg = pkg
				break
			}
		}
		if targetPkg == nil {
			targetPkg = newPackage(astFile.Name.Name)
		}
		return &File{
			AstFile:   astFile,
			TokenFile: fset.File(astFile.Pos()),
			AbsPath:   absPath,
			Package:   targetPkg,
			IsTest:    strings.HasSuffix(absPath, "_test.go"),
		}, nil
	}

	return nil, fmt.Errorf("could not find file %s in any of the loaded packages", absPath)
}

var NewFile = utils.Cached1In1OutErr(_newFile)

type Package struct {
	Name             string
	SymbolToFile     map[string]*File
	TestSymbolToFile map[string]*File
	AbsPathToFile    map[string]*File
	NonTestFiles     []*File
	InitFiles        []*File
}

func _packagesInDir(dir string) ([]*Package, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return nil, err
	}

	fset := token.NewFileSet()
	pkgsByName := make(map[string]*Package)
	var pkgOrder []string

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		matched, matchErr := build.Default.MatchFile(absDir, entry.Name())
		if matchErr != nil || !matched {
			continue
		}

		absFilePath := filepath.Join(absDir, entry.Name())
		astFile, parseErr := parser.ParseFile(fset, absFilePath, nil, 0)
		if parseErr != nil {
			return nil, parseErr
		}

		pkgName := astFile.Name.Name
		pkg, exists := pkgsByName[pkgName]
		if !exists {
			pkg = newPackage(pkgName)
			pkgsByName[pkgName] = pkg
			pkgOrder = append(pkgOrder, pkgName)
		}

		isTest := strings.HasSuffix(entry.Name(), "_test.go")
		f := &File{
			AstFile:   astFile,
			TokenFile: fset.File(astFile.Pos()),
			AbsPath:   absFilePath,
			Package:   pkg,
			IsTest:    isTest,
		}
		pkg.AbsPathToFile[absFilePath] = f

		symbols := declaredSymbols(astFile)
		if isTest {
			for _, name := range symbols {
				pkg.TestSymbolToFile[name] = f
			}
		} else {
			pkg.NonTestFiles = append(pkg.NonTestFiles, f)
			if slices.Contains(symbols, "init") {
				pkg.InitFiles = append(pkg.InitFiles, f)
			}
			for _, name := range symbols {
				pkg.SymbolToFile[name] = f
			}
		}
	}

	slices.Sort(pkgOrder)
	result := make([]*Package, len(pkgOrder))
	for i, name := range pkgOrder {
		result[i] = pkgsByName[name]
	}
	return result, nil
}

var PackagesInDir = utils.Cached1In1OutErr(_packagesInDir)
