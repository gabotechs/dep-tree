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

const DefaultConfigPath = ".dep-tree.yml"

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
	absDir := baseDir
	if absDir == "" {
		absDir, _ = os.Getwd()
	} else if abs, err := filepath.Abs(absDir); err == nil {
		absDir = abs
	}
	return &Config{
		Path:          absDir,
		FilePath:      DefaultConfigPath,
		Source:        "default",
		UnwrapExports: false,
		Check: check.Config{
			Path: absDir,
		},
		Js: js.Config{
			Workspaces:    true,
			TsConfigPaths: true,
		},
		Python: python.Config{
			ExcludeConditionalImports: false,
		},
		Rust: rust.Config{},
	}
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func hasRepoBoundary(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// FindDefaultConfigPath walks upward from startDir looking for a .dep-tree.yml file.
// It stops after checking a directory that contains a .git entry so configs outside
// the repository do not leak into it.
func FindDefaultConfigPath(startDir string) string {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return ""
	}
	for {
		candidate := filepath.Join(dir, DefaultConfigPath)
		if isRegularFile(candidate) {
			return candidate
		}
		if hasRepoBoundary(dir) {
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
// the nearest .dep-tree.yml walking upward from searchDir (defaulting to cwd).
func ParseConfig(cfgPath string, searchDir string) (*Config, error) {
	if cfgPath != "" {
		return ParseConfigFromFile(cfgPath)
	}
	if searchDir == "" {
		searchDir, _ = os.Getwd()
	}
	if found := FindDefaultConfigPath(searchDir); found != "" {
		return ParseConfigFromFile(found)
	}
	return defaultConfig(searchDir), nil
}

func ParseConfigFromFile(cfgPath string) (*Config, error) {
	// Default values.
	cfg := *defaultConfig("")
	cfg.Path = cfgPath

	var isDefault bool
	if cfgPath == "" {
		isDefault = true
		cfgPath = DefaultConfigPath
	}
	absCfgPath, err := filepath.Abs(cfgPath)
	if err != nil {
		return nil, err
	}
	cfg.FilePath = cfgPath
	cfg.Path = filepath.Dir(absCfgPath)
	cfg.Check.Path = cfg.Path

	// If a specific path was requested, and it does not exist, fail
	// If no specific path was requested, and the default config path does not exist, succeed
	content, err := os.ReadFile(cfgPath)
	if os.IsNotExist(err) {
		if isDefault {
			return &cfg, nil
		}
		return nil, err
	} else if err != nil {
		return nil, err
	}
	cfg.Source = "file"

	decoder := yaml.NewDecoder(bytes.NewReader(content))
	decoder.KnownFields(true)
	err = decoder.Decode(&cfg)
	if err != nil {
		return nil, fmt.Errorf(`config file "%s" is not a valid yml file: %w`, cfgPath, err)
	}

	if err := cfg.Check.Init(filepath.Dir(absCfgPath)); err != nil {
		return nil, fmt.Errorf(`config file "%s" is not valid: %w`, cfgPath, err)
	}
	return &cfg, nil
}
