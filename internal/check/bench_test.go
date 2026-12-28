package check

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/gabotechs/dep-tree/internal/graph"
)

type benchNodeParser struct {
	deps map[string][]string
}

func (p *benchNodeParser) Node(id string) (*graph.Node[struct{}], error) {
	return graph.MakeNode(id, struct{}{}), nil
}

func (p *benchNodeParser) Deps(n *graph.Node[struct{}]) ([]*graph.Node[struct{}], error) {
	children := p.deps[n.Id]
	out := make([]*graph.Node[struct{}], len(children))
	for i, c := range children {
		out[i] = graph.MakeNode(c, struct{}{})
	}
	return out, nil
}

func BenchmarkCheck(b *testing.B) {
	root := "/repo"
	layers := []string{"app", "features", "domain", "infra", "shared"}
	const n = 500

	paths := make([]string, n)
	for i := 0; i < n; i++ {
		layer := layers[i*len(layers)/n]
		paths[i] = filepath.Join(root, "src", layer, fmt.Sprintf("pkg_%d", i%10), fmt.Sprintf("file_%d.ts", i))
	}

	deps := make(map[string][]string, n)
	for i := 0; i < n; i++ {
		var children []string
		for _, step := range []int{1, 2, 5, 11} {
			if i+step < n {
				children = append(children, paths[i+step])
			}
		}
		deps[paths[i]] = children
	}

	parser := &benchNodeParser{deps: deps}
	entryRel, err := filepath.Rel(root, paths[0])
	if err != nil {
		b.Fatal(err)
	}

	cfg := &Config{
		Path:                      root,
		Entrypoints:               []string{entryRel},
		AllowCircularDependencies: false,
		Components: map[string]Component{
			"app": {
				In:          StringList{"src/app/**"},
				MayDependOn: []string{"features", "domain", "infra"},
			},
			"features": {
				In:          StringList{"src/features/**"},
				MayDependOn: []string{"domain", "infra"},
			},
			"domain": {
				In:          StringList{"src/domain/**"},
				MayDependOn: []string{"infra"},
			},
			"infra": {
				In:          StringList{"src/infra/**"},
				MayDependOn: []string{},
			},
			"shared": {
				In:          StringList{"src/shared/**"},
				Common:      true,
				MayDependOn: []string{},
			},
		},
	}

	b.ResetTimer()
	for b.Loop() {
		if _, err := Check[struct{}](parser, cfg, nil); err != nil {
			b.Fatal(err)
		}
	}
}
