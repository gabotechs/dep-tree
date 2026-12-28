package config

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gabotechs/dep-tree/internal/utils"
	"gopkg.in/yaml.v3"

	"github.com/gabotechs/dep-tree/internal/check"
	golang "github.com/gabotechs/dep-tree/internal/go"
	"github.com/gabotechs/dep-tree/internal/js"
	"github.com/gabotechs/dep-tree/internal/python"
	"github.com/gabotechs/dep-tree/internal/rust"
)

var DefaultConfigPaths = []string{".dep-tree.yml", ".dep-tree.yaml"}

//go:embed sample-config.yml
var SampleConfig string

type Config struct {
	Path          string
	FilePath      string
	Source        string
	Exclude       []string      `yaml:"exclude"`
	Only          []string      `yaml:"only"`
	UnwrapExports bool          `yaml:"unwrapExports"`
	Check         check.Config  `yaml:"check"`
	Js            js.Config     `yaml:"js"`
	Rust          rust.Config   `yaml:"rust"`
	Python        python.Config `yaml:"python"`
	Golang        golang.Config `yaml:"golang"`
}

func NewConfigCwd() Config {
	var cwd, _ = os.Getwd()
	return Config{Path: cwd}
}

func (c *Config) EnsureAbsPaths() {
	for i, file := range c.Exclude {
		if !filepath.IsAbs(file) {
			c.Exclude[i] = filepath.Join(c.Path, file)
		}
	}

	for i, file := range c.Only {
		if !filepath.IsAbs(file) {
			c.Only[i] = filepath.Join(c.Path, file)
		}
	}

	for i, dir := range c.Python.PythonPath {
		if dir != "" && !filepath.IsAbs(dir) {
			c.Python.PythonPath[i] = filepath.Join(c.Path, dir)
		}
	}
}

func (c *Config) ValidatePatterns() error {
	for _, pattern := range c.Exclude {
		if !utils.ValidateGlobstar(pattern) {
			return fmt.Errorf("exclude pattern '%s' is not correctly formatted", pattern)
		}
	}

	for _, pattern := range c.Only {
		if !utils.ValidateGlobstar(pattern) {
			return fmt.Errorf("only pattern '%s' is not correctly formatted", pattern)
		}
	}

	return c.Check.ValidatePatterns()
}

func defaultConfig(baseDir string) *Config {
	if baseDir == "" {
		baseDir, _ = os.Getwd()
	} else if abs, err := filepath.Abs(baseDir); err == nil {
		baseDir = abs
	}
	return &Config{
		Path:     baseDir,
		FilePath: DefaultConfigPaths[0],
		Source:   "default",
		Check:    check.Config{Path: baseDir},
		Js: js.Config{
			Workspaces:    true,
			TsConfigPaths: true,
		},
	}
}

func findDefaultConfigPath(startDir string) string {
	if startDir == "" {
		startDir, _ = os.Getwd()
	}
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return ""
	}
	for {
		for _, name := range DefaultConfigPaths {
			candidate := filepath.Join(dir, name)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate
			}
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// ParseConfig loads an explicit config file if cfgPath is non-empty, or discovers
// the nearest .dep-tree.yml / .dep-tree.yaml walking upward from searchDir (defaulting to cwd).
func ParseConfig(cfgPath string, searchDir string) (*Config, error) {
	if cfgPath == "" {
		cfgPath = findDefaultConfigPath(searchDir)
		if cfgPath == "" {
			return defaultConfig(searchDir), nil
		}
	}
	return parseConfigFile(cfgPath)
}

func parseConfigFile(cfgPath string) (*Config, error) {
	absCfgPath, err := filepath.Abs(cfgPath)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}

	cfg := defaultConfig(filepath.Dir(absCfgPath))
	cfg.FilePath = cfgPath
	cfg.Source = "file"

	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	if err := decoder.Decode(cfg); err != nil {
		return nil, fmt.Errorf(`config file "%s" is not a valid yml file: %w`, cfgPath, err)
	}
	if err := cfg.Check.Init(cfg.Path); err != nil {
		return nil, fmt.Errorf(`config file "%s" is not valid: %w`, cfgPath, err)
	}
	return cfg, nil
}
