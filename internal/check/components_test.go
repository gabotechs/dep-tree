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

	t.Run("supports nested components with file carve-out, sibling deps, and scoped common", func(t *testing.T) {
		a := require.New(t)
		parser := &benchNodeParser{
			deps: map[string][]string{
				"/repo/src/app/main.ts":            {"/repo/src/domain/service.ts"},
				"/repo/src/domain/service.ts":      {"/repo/src/domain/pricing/calc.ts"},
				"/repo/src/domain/pricing/calc.ts": {"/repo/src/domain/rates/rates.ts", "/repo/src/domain/shared/math.ts", "/repo/src/utils/u.ts"},
				"/repo/src/domain/rates/rates.ts":  {"/repo/src/domain/shared/math.ts"},
				"/repo/src/domain/shared/math.ts":  {},
				"/repo/src/utils/u.ts":             {},
			},
		}
		cfg := &Config{
			Path:        root,
			Entrypoints: []string{"src/app/main.ts"},
			Components: map[string]Component{
				"app": {In: StringList{"src/app/**"}, MayDependOn: []string{"domain"}},
				"domain": {
					In:          StringList{"src/domain/**"},
					MayDependOn: []string{"pricing"},
					Components: map[string]Component{
						"pricing": {In: StringList{"src/domain/pricing/**"}, MayDependOn: []string{"rates"}},
						"rates":   {In: StringList{"src/domain/rates/**"}, MayDependOn: []string{}},
						"shared":  {In: StringList{"src/domain/shared/**"}, Common: true, MayDependOn: []string{}},
					},
				},
				"utils": {In: StringList{"src/utils/**"}, Common: true, MayDependOn: []string{}},
			},
		}

		warnings, err := Check[struct{}](parser, cfg, nil)
		a.NoError(err)
		a.Empty(warnings)
	})

	t.Run("allows warnDependOn to target a private nested component", func(t *testing.T) {
		a := require.New(t)
		parser := &benchNodeParser{
			deps: map[string][]string{
				"/repo/src/tui/render.go": {"/repo/src/tree/tree.go", "/repo/src/board/cell.go"},
				"/repo/src/tree/tree.go":  {"/repo/src/board/cell.go"},
				"/repo/src/board/cell.go": {},
			},
		}
		cfg := &Config{
			Path:        root,
			Entrypoints: []string{"src/tui/render.go"},
			Components: map[string]Component{
				"tui": {
					In:           StringList{"src/tui/**"},
					MayDependOn:  []string{"tree"},
					WarnDependOn: []WarnDep{{To: "tree/board", Reason: "go through tree"}},
				},
				"tree": {
					In:          StringList{"src/tree/**"},
					MayDependOn: []string{"board"},
					Components: map[string]Component{
						"board": {In: StringList{"src/board/**"}, MayDependOn: []string{}},
					},
				},
			},
		}

		warnings, err := Check[struct{}](parser, cfg, nil)
		a.NoError(err)
		a.Equal([]string{
			"- [tui -> tree/board] src/tui/render.go -> src/board/cell.go\n  go through tree",
		}, warnings)
	})

	t.Run("rejects outside dependency on nested common component", func(t *testing.T) {
		a := require.New(t)
		parser := &benchNodeParser{
			deps: map[string][]string{
				"/repo/src/other/main.ts":         {"/repo/src/domain/index.ts", "/repo/src/domain/shared/math.ts"},
				"/repo/src/domain/index.ts":       {"/repo/src/domain/shared/math.ts"},
				"/repo/src/domain/shared/math.ts": {},
			},
		}
		cfg := &Config{
			Path:        root,
			Entrypoints: []string{"src/other/main.ts"},
			Components: map[string]Component{
				"other": {In: StringList{"src/other/**"}, MayDependOn: []string{"domain"}},
				"domain": {
					In:          StringList{"src/domain/**"},
					MayDependOn: []string{},
					Components: map[string]Component{
						"shared": {In: StringList{"src/domain/shared/**"}, Common: true, MayDependOn: []string{}},
					},
				},
			},
		}

		_, err := Check[struct{}](parser, cfg, nil)
		a.Error(err)
		a.Contains(err.Error(), "- [other -> domain/shared] src/other/main.ts -> src/domain/shared/math.ts")
	})

	t.Run("flags carved-out parent as empty and still rejects sibling overlaps", func(t *testing.T) {
		a := require.New(t)
		parser := &benchNodeParser{
			deps: map[string][]string{
				"/repo/src/p/x.ts": {},
			},
		}
		cfg := &Config{
			Path:        root,
			Entrypoints: []string{"src/p/x.ts"},
			Components: map[string]Component{
				"p": {
					In:          StringList{"src/p/**"},
					MayDependOn: []string{},
					Components: map[string]Component{
						"a": {In: StringList{"src/p/**"}, MayDependOn: []string{}},
						"b": {In: StringList{"src/p/x.ts"}, MayDependOn: []string{}},
					},
				},
			},
		}

		_, err := Check[struct{}](parser, cfg, nil)
		a.Error(err)
		a.Contains(err.Error(), "overlapping components (files must belong to exactly one component):\n- src/p/x.ts (matches: p/a, p/b)")
		a.Contains(err.Error(), "empty components (matched no files):\n- p")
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
		{
			Name: "component name containing slash",
			Components: map[string]Component{
				"a/b": {In: StringList{"src/**"}, MayDependOn: []string{}},
			},
			Expected: "cannot be empty or contain '/'",
		},
		{
			Name: "nested component missing mayDependOn",
			Components: map[string]Component{
				"a": {
					In:          StringList{"src/a/**"},
					MayDependOn: []string{},
					Components: map[string]Component{
						"b": {In: StringList{"src/b/**"}},
					},
				},
			},
			Expected: "component 'a/b' must define 'mayDependOn'",
		},
		{
			Name: "mayDependOn targeting private child from outside",
			Components: map[string]Component{
				"tui": {In: StringList{"src/tui/**"}, MayDependOn: []string{"tree/board"}},
				"tree": {
					In:          StringList{"src/tree/**"},
					MayDependOn: []string{"board"},
					Components: map[string]Component{
						"board": {In: StringList{"src/board/**"}, MayDependOn: []string{}},
					},
				},
			},
			Expected: "cannot depend on private component 'tree/board' in mayDependOn",
		},
		{
			Name: "mayDependOn targeting grandchild from grandparent",
			Components: map[string]Component{
				"a": {
					In:          StringList{"src/a/**"},
					MayDependOn: []string{"a/b/c"},
					Components: map[string]Component{
						"b": {
							In:          StringList{"src/b/**"},
							MayDependOn: []string{"c"},
							Components: map[string]Component{
								"c": {In: StringList{"src/c/**"}, MayDependOn: []string{}},
							},
						},
					},
				},
			},
			Expected: "cannot depend on private component 'a/b/c' in mayDependOn",
		},
		{
			Name: "duplicate mayDependOn across short and canonical names",
			Components: map[string]Component{
				"tree": {
					In:          StringList{"src/tree/**"},
					MayDependOn: []string{"board", "tree/board"},
					Components: map[string]Component{
						"board": {In: StringList{"src/board/**"}, MayDependOn: []string{}},
					},
				},
			},
			Expected: "lists 'tree/board' more than once in mayDependOn",
		},
		{
			Name: "mayDependOn and warnDependOn conflict across short and canonical names",
			Components: map[string]Component{
				"tree": {
					In:           StringList{"src/tree/**"},
					MayDependOn:  []string{"board"},
					WarnDependOn: []WarnDep{{To: "tree/board"}},
					Components: map[string]Component{
						"board": {In: StringList{"src/board/**"}, MayDependOn: []string{}},
					},
				},
			},
			Expected: "cannot list 'tree/board' in both mayDependOn and warnDependOn",
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			cfg := Config{Components: tt.Components}
			require.ErrorContains(t, cfg.ValidatePatterns(), tt.Expected)
		})
	}
}
