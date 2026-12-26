package golang

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExports(t *testing.T) {
	tests := []struct {
		Name     string
		Expected []string
	}{
		{
			Name:     "exports.go",
			Expected: []string{},
		},
		{
			Name:     "config.go",
			Expected: []string{"Config"},
		},
		{
			Name:     "language.go",
			Expected: []string{"Extensions", "Language", "NewLanguage"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)

			lang, err := NewLanguage(".", &Config{})
			a.NoError(err)
			file, err := lang.ParseFile(tt.Name)
			a.NoError(err)
			exports, err := lang.ParseExports(file)
			a.NoError(err)

			actualExports := make([]string, 0)
			for _, export := range exports.Exports {
				for _, symbol := range export.Symbols {
					actualExports = append(actualExports, symbol.Original)
				}
			}
			sort.Strings(tt.Expected)
			sort.Strings(actualExports)

			a.Equal(tt.Expected, actualExports)
		})
	}
}

func TestExports_IgnoresUnderscoreIdentifiers(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/m\n\ngo 1.26\n"), 0o600))
	filePath := filepath.Join(root, "sample.go")
	src := `package m

var _ = 1
var _private = 2
type Exported[T any] struct{}
type Alias[T any] = Exported[T]
func _helper() {}
func Public() {}
`
	require.NoError(t, os.WriteFile(filePath, []byte(src), 0o600))

	lang, err := NewLanguage(filePath, &Config{})
	require.NoError(t, err)
	fi, err := lang.ParseFile(filePath)
	require.NoError(t, err)
	res, err := lang.ParseExports(fi)
	require.NoError(t, err)

	var got []string
	for _, e := range res.Exports {
		for _, s := range e.Symbols {
			got = append(got, s.Original)
		}
	}
	require.ElementsMatch(t, []string{"Alias", "Exported", "Public"}, got)
}
