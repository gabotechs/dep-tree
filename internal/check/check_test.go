package check

import (
	"strings"
	"testing"

	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/stretchr/testify/require"
)

func TestCheck(t *testing.T) {
	tests := []struct {
		Name    string
		Spec    [][]int
		Config  *Config
		Failure string
	}{
		{
			Name: "Component violations and circular dependencies",
			Spec: [][]int{
				0: {1, 2, 3},
				1: {2, 4},
				2: {3, 4},
				3: {4},
				4: {3},
			},
			Config: &Config{
				Entrypoints: []string{"0"},
				Components: map[string]Component{
					"a": {In: StringList{"0"}, MayDependOn: []string{"b"}},
					"b": {In: StringList{"1", "2"}, MayDependOn: []string{"c", "d"}},
					"c": {In: StringList{"3"}, MayDependOn: []string{"d"}},
					"d": {In: StringList{"4"}, MayDependOn: []string{}},
				},
			},
			Failure: `
Check failed, the following dependencies are not allowed:
- [a -> c] 0 -> 3
- [d -> c] 4 -> 3

detected circular dependencies:
- 3 -> 4 -> 3`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)

			_, err := Check[[]int](
				&graph.TestParser{Spec: tt.Spec},
				tt.Config,
				nil,
			)
			if tt.Failure != "" {
				a.Equal(
					strings.TrimSpace(tt.Failure),
					strings.TrimSpace(err.Error()),
				)
			}
		})
	}
}

func TestCheck_Cycles(t *testing.T) {
	t.Run("detects cycles in dense strongly connected graph without timing out", func(t *testing.T) {
		a := require.New(t)
		// Complete directed graph K_12 has >400M elementary cycles.
		const n = 12
		spec := make([][]int, n)
		for i := range n {
			for j := range n {
				if i != j {
					spec[i] = append(spec[i], j)
				}
			}
		}

		_, err := Check[[]int](
			&graph.TestParser{Spec: spec},
			&Config{Entrypoints: []string{"0"}},
			nil,
		)
		a.Error(err)
		a.Contains(err.Error(), "detected circular dependencies:")
	})

	t.Run("allows circular dependencies when configured", func(t *testing.T) {
		a := require.New(t)
		spec := [][]int{
			0: {1},
			1: {0},
		}

		_, err := Check[[]int](
			&graph.TestParser{Spec: spec},
			&Config{
				Entrypoints:               []string{"0"},
				AllowCircularDependencies: true,
			},
			nil,
		)
		a.NoError(err)
	})

	t.Run("formats cycle paths relative to config path", func(t *testing.T) {
		a := require.New(t)
		root := "/repo"
		aPath := "/repo/src/a.go"
		bPath := "/repo/src/b.go"
		parser := &benchNodeParser{
			deps: map[string][]string{
				aPath: {bPath},
				bPath: {aPath},
			},
		}

		_, err := Check[struct{}](
			parser,
			&Config{
				Path:        root,
				Entrypoints: []string{"src/a.go"},
			},
			nil,
		)
		a.Error(err)
		a.Contains(err.Error(), "- src/a.go -> src/b.go -> src/a.go")
	})
}
