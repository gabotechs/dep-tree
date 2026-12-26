package golang

import (
	"os"
	"path/filepath"

	"github.com/gabotechs/dep-tree/internal/utils"
	"golang.org/x/mod/modfile"
)

type GoMod struct {
	Module   string
	Replaces map[string]string
}

func resolveLocalTarget(baseDir, target string) string {
	if filepath.IsAbs(target) {
		return filepath.Clean(target)
	}
	abs, err := filepath.Abs(filepath.Join(baseDir, target))
	if err != nil {
		return filepath.Join(baseDir, target)
	}
	return abs
}

func collectLocalReplaces(baseDir string, replaces []*modfile.Replace) map[string]string {
	var result map[string]string
	for _, rep := range replaces {
		if rep.New.Version != "" || rep.New.Path == "" {
			continue
		}
		if result == nil {
			result = make(map[string]string)
		}
		result[rep.Old.Path] = resolveLocalTarget(baseDir, rep.New.Path)
	}
	return result
}

func _ParseGoMod(file string) (*GoMod, error) {
	modBytes, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	goMod, err := modfile.Parse(file, modBytes, nil)
	if err != nil {
		return nil, err
	}
	return &GoMod{
		Module:   goMod.Module.Mod.Path,
		Replaces: collectLocalReplaces(filepath.Dir(file), goMod.Replace),
	}, nil
}

var ParseGoMod = utils.Cached1In1OutErr(_ParseGoMod)

type GoWork struct {
	Dir      string
	UseDirs  []string
	Replaces map[string]string
}

func _ParseGoWork(file string) (*GoWork, error) {
	workBytes, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	workFile, err := modfile.ParseWork(file, workBytes, nil)
	if err != nil {
		return nil, err
	}
	workDir, err := filepath.Abs(filepath.Dir(file))
	if err != nil {
		workDir = filepath.Dir(file)
	}
	useDirs := make([]string, 0, len(workFile.Use))
	for _, u := range workFile.Use {
		useDirs = append(useDirs, resolveLocalTarget(workDir, u.Path))
	}
	return &GoWork{
		Dir:      workDir,
		UseDirs:  useDirs,
		Replaces: collectLocalReplaces(workDir, workFile.Replace),
	}, nil
}

var ParseGoWork = utils.Cached1In1OutErr(_ParseGoWork)
