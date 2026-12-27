package rust

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const cargoTomlTestFolder = ".cargo_toml_test"

func TestCargoToml(t *testing.T) {
	absPath, _ := filepath.Abs(cargoTomlTestFolder)

	tests := []struct {
		Name     string
		Expected CargoToml
		Error    string
	}{
		{
			Name: "normal",
			Expected: CargoToml{
				path: filepath.Join(absPath, "normal"),
				PackageDefinition: packageDefinition{
					Name: "foo",
				},
				Dependencies: map[string]localDependency{
					"bar": {"../bar"},
					"baz": {"../baz"},
					"foo": {"../foo"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			result, err := readCargoToml(filepath.Join(cargoTomlTestFolder, tt.Name))
			if tt.Error != "" {
				a.ErrorContains(err, tt.Error)
			} else {
				a.NoError(err)
				a.Equal(tt.Expected, *result)
			}
		})
	}
}

func TestCargoToml_ExplicitRelativeWorkspace(t *testing.T) {
	root := t.TempDir()
	wsDir := filepath.Join(root, "ws")
	crateDir := filepath.Join(root, "nested", "crates", "app")
	depDir := filepath.Join(wsDir, "crates", "shared")

	for rel, content := range map[string]string{
		filepath.Join(wsDir, "Cargo.toml"):       "[workspace]\n[workspace.dependencies]\nshared = { path = \"crates/shared\" }\n",
		filepath.Join(depDir, "Cargo.toml"):      "[package]\nname = \"shared\"\n",
		filepath.Join(depDir, "src", "lib.rs"):   "pub fn ok() {}\n",
		filepath.Join(crateDir, "Cargo.toml"):    "[package]\nname = \"app\"\nworkspace = \"../../../ws\"\n\n[dependencies]\nshared = { workspace = true }\n",
		filepath.Join(crateDir, "src", "lib.rs"): "use shared::ok;\n",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(rel), 0o700))
		require.NoError(t, os.WriteFile(rel, []byte(content), 0o600))
	}

	parsed, err := readCargoToml(crateDir)
	require.NoError(t, err)
	require.Equal(t, wsDir, parsed.workspaceRoot)
	require.Equal(t, localDependency{Path: depDir}, parsed.Dependencies["shared"])
}
