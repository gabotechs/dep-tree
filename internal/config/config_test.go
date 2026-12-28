package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gabotechs/dep-tree/internal/check"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testFolder = ".config_test"

func TestParseConfig(t *testing.T) {
	absTestFolder, _ := filepath.Abs(testFolder)

	tests := []struct {
		Name          string
		File          string
		ExpectedFiles []string
	}{
		{
			Name: "default file",
			File: "",
		},
		{
			Name: "Files filter",
			File: ".files.yml",
			ExpectedFiles: []string{
				filepath.Join(absTestFolder, "src/**"),
				"!" + filepath.Join(absTestFolder, "**/foo.js"),
				"!" + filepath.Join(absTestFolder, "*/foo.js"),
				filepath.Join(absTestFolder, "foo/**/foo.js"),
				"!/**/*.js",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			searchDir := ""
			if tt.File != "" {
				tt.File = filepath.Join(testFolder, tt.File)
			} else {
				searchDir = t.TempDir()
				require.NoError(t, os.MkdirAll(filepath.Join(searchDir, ".git"), 0o700))
			}
			cfg, err := ParseConfig(tt.File, searchDir)
			require.NoError(t, err)
			cfg.EnsureAbsPaths()

			assert.Equal(t, tt.ExpectedFiles, cfg.Files)
		})
	}
}

func TestConfig_ErrorHandling(t *testing.T) {
	tests := []struct {
		Name     string
		File     string
		Expected string
	}{
		{
			Name:     "No config file",
			File:     ".non-existing.yml",
			Expected: "no such file or directory",
		},
		{
			Name:     "Invalid yml",
			File:     filepath.Join(testFolder, ".invalid.yml"),
			Expected: "not a valid yml file",
		},
		{
			Name:     "Entrypoints on top level",
			File:     filepath.Join(testFolder, ".top-level-entrypoints.yml"),
			Expected: "not a valid yml file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			_, err := ParseConfig(tt.File, "")
			a.ErrorContains(err, tt.Expected)
		})
	}
}

func TestSampleConfig(t *testing.T) {
	a := require.New(t)
	cfg, err := ParseConfig("sample-config.yml", "")
	a.NoError(err)
	a.NoError(cfg.ValidatePatterns())
}

func TestParseConfig_SchemaKey(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), ".dep-tree.yml")
	content := "$schema: https://raw.githubusercontent.com/gabotechs/dep-tree/main/docs/schema.v1.json\nfiles:\n  - 'src/**'\n"
	require.NoError(t, os.WriteFile(cfgPath, []byte(content), 0o600))

	cfg, err := ParseConfig(cfgPath, "")
	require.NoError(t, err)
	require.NoError(t, cfg.ValidatePatterns())
	require.Equal(t, "https://raw.githubusercontent.com/gabotechs/dep-tree/main/docs/schema.v1.json", cfg.Schema)
}

func TestConfig_ValidatePatterns(t *testing.T) {
	tests := []struct {
		Name     string
		YAML     string
		Expected string
	}{
		{
			Name:     "valid config",
			YAML:     "files:\n  - '!dist/**'\ncheck:\n  components:\n    app:\n      in: 'src/app/**'\n      mayDependOn: [common]\n    common:\n      in: 'src/common/**'\n      common: true\n      mayDependOn: []\n",
			Expected: "",
		},
		{
			Name:     "invalid files pattern",
			YAML:     "files:\n  - 'src/[unclosed/**'\n",
			Expected: "files pattern",
		},
		{
			Name:     "empty negated files pattern",
			YAML:     "files:\n  - '!'\n",
			Expected: "files pattern",
		},
		{
			Name:     "invalid component pattern",
			YAML:     "check:\n  components:\n    app:\n      in: 'src/[unclosed/**'\n      mayDependOn: []\n",
			Expected: "component 'app' pattern",
		},
		{
			Name:     "missing mayDependOn",
			YAML:     "check:\n  components:\n    app:\n      in: 'src/**'\n",
			Expected: "must define 'mayDependOn'",
		},
		{
			Name:     "unknown component in mayDependOn",
			YAML:     "check:\n  components:\n    app:\n      in: 'src/**'\n      mayDependOn: [ghost]\n",
			Expected: "unknown component 'ghost'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			cfgPath := filepath.Join(t.TempDir(), ".dep-tree.yml")
			require.NoError(t, os.WriteFile(cfgPath, []byte(tt.YAML), 0o600))

			cfg, err := ParseConfig(cfgPath, "")
			require.NoError(t, err)

			err = cfg.ValidatePatterns()
			if tt.Expected == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tt.Expected)
			}
		})
	}
}

func TestFindDefaultConfigPath_YamlExtension(t *testing.T) {
	repo := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(repo, ".git"), 0o700))
	sub := filepath.Join(repo, "nested")
	require.NoError(t, os.MkdirAll(sub, 0o700))

	yamlPath := filepath.Join(repo, ".dep-tree.yaml")
	require.NoError(t, os.WriteFile(yamlPath, []byte(""), 0o600))
	require.Equal(t, yamlPath, findDefaultConfigPath(sub))

	ymlPath := filepath.Join(repo, ".dep-tree.yml")
	require.NoError(t, os.WriteFile(ymlPath, []byte(""), 0o600))
	require.Equal(t, ymlPath, findDefaultConfigPath(sub))
}

func TestParseConfig_Components(t *testing.T) {
	t.Run("parses inline components and warnDependOn", func(t *testing.T) {
		cfgPath := filepath.Join(t.TempDir(), ".dep-tree.yaml")
		content := `check:
  entrypoints:
    - main.go
  components:
    cli:
      description: CLI entrypoint
      in: [main.go, cmd/**]
      mayDependOn: [auth]
      warnDependOn:
        - to: legacy
          reason: remove legacy dep
    auth:
      in:
        - internal/auth/**
        - '!internal/auth/legacy/**'
      mayDependOn: []
      warnDependOn:
        - legacy
    legacy:
      in: internal/legacy/**
      mayDependOn: []
    utils:
      in: internal/utils/**
      common: true
      mayDependOn: []
`
		require.NoError(t, os.WriteFile(cfgPath, []byte(content), 0o600))

		cfg, err := ParseConfig(cfgPath, "")
		require.NoError(t, err)
		require.NoError(t, cfg.ValidatePatterns())

		require.Equal(t, check.Component{
			Description:  "CLI entrypoint",
			In:           check.StringList{"main.go", "cmd/**"},
			MayDependOn:  []string{"auth"},
			WarnDependOn: []check.WarnDep{{To: "legacy", Reason: "remove legacy dep"}},
		}, cfg.Check.Components["cli"])
		require.Equal(t, check.Component{
			In:           check.StringList{"internal/auth/**", "!internal/auth/legacy/**"},
			MayDependOn:  []string{},
			WarnDependOn: []check.WarnDep{{To: "legacy"}},
		}, cfg.Check.Components["auth"])
		require.True(t, cfg.Check.Components["utils"].Common)
	})

	t.Run("rejects unknown fields in component or warnDependOn", func(t *testing.T) {
		cfgPath := filepath.Join(t.TempDir(), ".dep-tree.yaml")
		content := "check:\n  components:\n    app:\n      in: src/**\n      mayDependOn: []\n      warnDependOn:\n        - to: app\n          reasons: typo\n"
		require.NoError(t, os.WriteFile(cfgPath, []byte(content), 0o600))

		_, err := ParseConfig(cfgPath, "")
		require.ErrorContains(t, err, "not a valid yml file")
	})
}
