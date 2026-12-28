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
		Name              string
		File              string
		ExpectedWhiteList map[string]check.WhiteListEntries
		ExpectedBlackList map[string][]check.BlackListEntry
		ExpectedExclude   []string
	}{
		{
			Name: "default file",
			File: "",
		},
		{
			Name: "Simple",
			File: ".parse.yml",
			ExpectedWhiteList: map[string]check.WhiteListEntries{
				"foo": {To: []string{"bar"}},
			},
			ExpectedBlackList: map[string][]check.BlackListEntry{
				"bar": {{To: "baz"}},
			},
		},
		{
			Name: "Aliased",
			File: ".aliases.yml",
			ExpectedWhiteList: map[string]check.WhiteListEntries{
				"src/users/**": {To: []string{
					"src/users/**",
					"src/@*/**",
					"src/config.js",
					"src/common.js",
				}},
			},
			ExpectedBlackList: map[string][]check.BlackListEntry{
				"src/products/**": {
					{To: "src/users/**"},
					{To: "src/@*/**"},
					{To: "src/config.js"},
					{To: "src/common.js"},
					{To: "src/generated/**"},
					{To: "generated/**"},
				},
			},
		},
		{
			Name: "With descriptions",
			File: ".with-descriptions.yml",
			ExpectedWhiteList: map[string]check.WhiteListEntries{
				"src/users/**": {
					To: []string{
						"src/users/**",
						"1.js",
						"2.js",
						"3.js",
					},
					Reason: "only users and common allowed",
				},
			},
			ExpectedBlackList: map[string][]check.BlackListEntry{
				"src/products/**": {
					{To: "src/users/**", Reason: "users not allowed"},
					{To: "src/products/**"},
					{To: "1.js", Reason: "common 1-3 not allowed,\ndouble check your dependencies\n"},
					{To: "2.js", Reason: "common 1-3 not allowed,\ndouble check your dependencies\n"},
					{To: "3.js", Reason: "common 1-3 not allowed,\ndouble check your dependencies\n"},
					{To: "4.js"},
					{To: "5.js"},
				},
			},
		},
		{
			Name: "Exclusion",
			File: ".excludes.yml",
			ExpectedExclude: []string{
				filepath.Join(absTestFolder, "**/foo.js"),
				filepath.Join(absTestFolder, "*/foo.js"),
				filepath.Join(absTestFolder, "foo/**/foo.js"),
				"/**/*.js",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			if tt.File != "" {
				tt.File = filepath.Join(testFolder, tt.File)
			}
			cfg, err := ParseConfig(tt.File, "")
			require.NoError(t, err)
			cfg.EnsureAbsPaths()

			assert.Equal(t, tt.ExpectedWhiteList, cfg.Check.WhiteList)
			assert.Equal(t, tt.ExpectedBlackList, cfg.Check.BlackList)
			assert.Equal(t, tt.ExpectedExclude, cfg.Exclude)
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
	_, err := ParseConfig("sample-config.yml", "")
	a.NoError(err)
}

func TestParseConfig_CircularAlias(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), ".dep-tree.yml")
	content := "check:\n  aliases:\n    a:\n      - b\n    b:\n      - a\n"
	require.NoError(t, os.WriteFile(cfgPath, []byte(content), 0o600))

	_, err := ParseConfig(cfgPath, "")
	require.ErrorContains(t, err, "circular alias reference: a -> b -> a")
}

func TestConfig_ValidatePatterns(t *testing.T) {
	tests := []struct {
		Name     string
		YAML     string
		Expected string
	}{
		{
			Name:     "valid config",
			YAML:     "exclude:\n  - 'dist/**'\ncheck:\n  aliases:\n    common:\n      - 'src/common/**'\n  allow:\n    common:\n      - 'src/common/**'\n  deny:\n    'src/app/**':\n      - 'src/secret/**'\n",
			Expected: "",
		},
		{
			Name:     "invalid exclude pattern",
			YAML:     "exclude:\n  - 'src/[unclosed/**'\n",
			Expected: "exclude pattern",
		},
		{
			Name:     "invalid only pattern",
			YAML:     "only:\n  - 'src/[unclosed/**'\n",
			Expected: "only pattern",
		},
		{
			Name:     "invalid alias pattern",
			YAML:     "check:\n  aliases:\n    bad:\n      - 'src/[unclosed/**'\n",
			Expected: "alias 'bad' pattern",
		},
		{
			Name:     "invalid allow key pattern",
			YAML:     "check:\n  allow:\n    'src/[unclosed/**':\n      - 'src/**'\n",
			Expected: "allow key pattern",
		},
		{
			Name:     "invalid allow target pattern",
			YAML:     "check:\n  allow:\n    'src/**':\n      - 'src/[unclosed/**'\n",
			Expected: "allow pattern",
		},
		{
			Name:     "invalid deny key pattern",
			YAML:     "check:\n  deny:\n    'src/[unclosed/**':\n      - 'src/**'\n",
			Expected: "deny key pattern",
		},
		{
			Name:     "invalid deny target pattern",
			YAML:     "check:\n  deny:\n    'src/**':\n      - 'src/[unclosed/**'\n",
			Expected: "deny pattern",
		},
		{
			Name:     "empty deny target",
			YAML:     "check:\n  deny:\n    'src/**':\n      - reason: forgot to field\n",
			Expected: "empty 'to' pattern",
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
