package check

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheck_Components(t *testing.T) {
	const root = "/repo"

	t.Run("passes valid component DAG with common and self deps", func(t *testing.T) {
		a := require.New(t)
		parser := &benchNodeParser{
			deps: map[string][]string{
				"/repo/cmd/main.go":            {"/repo/internal/app/run.go"},
				"/repo/internal/app/run.go":    {"/repo/internal/app/helper.go", "/repo/internal/utils/u.go"},
				"/repo/internal/app/helper.go": {},
				"/repo/internal/utils/u.go":    {},
			},
		}
		cfg := &Config{
			Path:        root,
			Entrypoints: []string{"cmd/main.go"},
			Components: map[string]Component{
				"cli":   {In: StringList{"cmd/**"}, MayDependOn: []string{"app"}},
				"app":   {In: StringList{"internal/app/**"}, MayDependOn: []string{}},
				"utils": {In: StringList{"internal/utils/**"}, Common: true, MayDependOn: []string{}},
			},
		}

		warnings, err := Check[struct{}](parser, cfg, nil)
		a.NoError(err)
		a.Empty(warnings)
	})

	t.Run("rejects unlisted dependency between components", func(t *testing.T) {
		a := require.New(t)
		parser := &benchNodeParser{
			deps: map[string][]string{
				"/repo/src/a/a.ts": {"/repo/src/b/b.ts"},
				"/repo/src/b/b.ts": {},
			},
		}
		cfg := &Config{
			Path:        root,
			Entrypoints: []string{"src/a/a.ts"},
			Components: map[string]Component{
				"a": {In: StringList{"src/a/**"}, MayDependOn: []string{}},
				"b": {In: StringList{"src/b/**"}, MayDependOn: []string{}},
			},
		}

		warnings, err := Check[struct{}](parser, cfg, nil)
		a.Empty(warnings)
		a.Error(err)
		a.Contains(err.Error(), "- [a -> b] src/a/a.ts -> src/b/b.ts")
	})

	t.Run("warns without failing on warnDependOn and flags unused warnings", func(t *testing.T) {
		a := require.New(t)
		parser := &benchNodeParser{
			deps: map[string][]string{
				"/repo/src/app/main.ts":   {"/repo/src/board/cell.ts", "/repo/src/tree/tree.ts"},
				"/repo/src/board/cell.ts": {},
				"/repo/src/tree/tree.ts":  {},
			},
		}
		cfg := &Config{
			Path:        root,
			Entrypoints: []string{"src/app/main.ts"},
			Components: map[string]Component{
				"app": {
					In:           StringList{"src/app/**"},
					MayDependOn:  []string{"tree"},
					WarnDependOn: []WarnDep{{To: "board", Reason: "migrate to tree"}},
				},
				"board": {In: StringList{"src/board/**"}, MayDependOn: []string{}},
				"tree": {
					In:           StringList{"src/tree/**"},
					MayDependOn:  []string{},
					WarnDependOn: []WarnDep{{To: "board", Reason: "already removed"}},
				},
			},
		}

		warnings, err := Check[struct{}](parser, cfg, nil)
		a.NoError(err)
		a.Equal([]string{
			"- [app -> board] src/app/main.ts -> src/board/cell.ts\n  migrate to tree",
			"- [tree -> board] warning dependency is no longer used and can be removed",
		}, warnings)
	})

	t.Run("supports ordered negation in patterns and strict closed-world checks", func(t *testing.T) {
		a := require.New(t)
		parser := &benchNodeParser{
			deps: map[string][]string{
				"/repo/main.go":          {"/repo/src/a/ok.go", "/repo/src/a/legacy.go", "/repo/src/overlap/x.go"},
				"/repo/src/a/ok.go":      {},
				"/repo/src/a/legacy.go":  {},
				"/repo/src/overlap/x.go": {},
			},
		}
		cfg := &Config{
			Path:        root,
			Entrypoints: []string{"main.go"},
			Components: map[string]Component{
				"root":    {In: StringList{"main.go"}, MayDependOn: []string{"a", "overlap", "dup"}},
				"a":       {In: StringList{"src/a/**", "!src/a/legacy.go"}, MayDependOn: []string{}},
				"overlap": {In: StringList{"src/overlap/**"}, MayDependOn: []string{}},
				"dup":     {In: StringList{"src/overlap/**"}, MayDependOn: []string{}},
				"stale":   {In: StringList{"src/deleted/**"}, MayDependOn: []string{}},
			},
		}

		_, err := Check[struct{}](parser, cfg, nil)
		a.Error(err)
		a.Contains(err.Error(), "unclassified files (do not belong to any component):\n- src/a/legacy.go")
		a.Contains(err.Error(), "overlapping components (files must belong to exactly one component):\n- src/overlap/x.go (matches: dup, overlap)")
		a.Contains(err.Error(), "empty components (matched no files):\n- stale")
	})
}

func TestConfig_ValidateComponents(t *testing.T) {
	tests := []struct {
		Name       string
		Components map[string]Component
		Expected   string
	}{
		{
			Name: "missing in pattern",
			Components: map[string]Component{
				"a": {MayDependOn: []string{}},
			},
			Expected: "must define at least one 'in' pattern",
		},
		{
			Name: "missing mayDependOn",
			Components: map[string]Component{
				"a": {In: StringList{"src/**"}},
			},
			Expected: "must define 'mayDependOn'",
		},
		{
			Name: "invalid in glob",
			Components: map[string]Component{
				"a": {In: StringList{"src/[bad/**"}, MayDependOn: []string{}},
			},
			Expected: "is not correctly formatted",
		},
		{
			Name: "invalid negated glob",
			Components: map[string]Component{
				"a": {In: StringList{"src/**", "!"}, MayDependOn: []string{}},
			},
			Expected: "is not correctly formatted",
		},
		{
			Name: "empty mayDependOn entry",
			Components: map[string]Component{
				"a": {In: StringList{"src/**"}, MayDependOn: []string{""}},
			},
			Expected: "empty entry in mayDependOn",
		},
		{
			Name: "unknown component in mayDependOn",
			Components: map[string]Component{
				"a": {In: StringList{"src/**"}, MayDependOn: []string{"missing"}},
			},
			Expected: "unknown component 'missing'",
		},
		{
			Name: "duplicate component in mayDependOn",
			Components: map[string]Component{
				"a": {In: StringList{"src/a/**"}, MayDependOn: []string{"b", "b"}},
				"b": {In: StringList{"src/b/**"}, MayDependOn: []string{}},
			},
			Expected: "more than once in mayDependOn",
		},
		{
			Name: "empty warnDependOn to",
			Components: map[string]Component{
				"a": {In: StringList{"src/**"}, MayDependOn: []string{}, WarnDependOn: []WarnDep{{Reason: "oops"}}},
			},
			Expected: "empty 'to' field",
		},
		{
			Name: "unknown component in warnDependOn",
			Components: map[string]Component{
				"a": {In: StringList{"src/**"}, MayDependOn: []string{}, WarnDependOn: []WarnDep{{To: "missing"}}},
			},
			Expected: "unknown component 'missing' in warnDependOn",
		},
		{
			Name: "component in both mayDependOn and warnDependOn",
			Components: map[string]Component{
				"a": {In: StringList{"src/a/**"}, MayDependOn: []string{"b"}, WarnDependOn: []WarnDep{{To: "b"}}},
				"b": {In: StringList{"src/b/**"}, MayDependOn: []string{}},
			},
			Expected: "both mayDependOn and warnDependOn",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			cfg := Config{Components: tt.Components}
			require.ErrorContains(t, cfg.ValidatePatterns(), tt.Expected)
		})
	}
}
