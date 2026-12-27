package graph

import (
	"fmt"
	"testing"
)

// makeSyntheticSpec creates a deterministic directed graph spec with n nodes.
// Each node i connects to up to 4 higher-indexed nodes (DAG backbone) plus
// occasional back-edges when withCycles is true.
func makeSyntheticSpec(n int, withCycles bool) [][]int {
	spec := make([][]int, n)
	for i := 0; i < n; i++ {
		var deps []int
		for _, step := range []int{1, 2, 5, 13} {
			if i+step < n {
				deps = append(deps, i+step)
			}
		}
		if withCycles && i > 0 && i%15 == 0 {
			back := max(i-7, 0)
			deps = append(deps, back)
		}
		spec[i] = deps
	}
	return spec
}

func BenchmarkGraphLoad(b *testing.B) {
	for _, n := range []int{100, 500, 1000} {
		spec := makeSyntheticSpec(n, true)
		parser := &TestParser{Spec: spec}

		b.Run(fmt.Sprintf("Nodes_%d", n), func(b *testing.B) {
			b.ResetTimer()
			for b.Loop() {
				g := NewGraph[[]int]()
				if err := g.Load([]string{"0"}, parser, nil); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkRemoveCyclesStartingFromNode(b *testing.B) {
	for _, n := range []int{200, 1000} {
		spec := makeSyntheticSpec(n, true)

		b.Run(fmt.Sprintf("Nodes_%d", n), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				g := MakeTestGraph(spec)
				root := g.Get("0")
				b.StartTimer()

				cycles := g.RemoveCyclesStartingFromNode(root)
				if len(cycles) == 0 {
					b.Fatal("expected cycles to be found")
				}
			}
		})
	}
}

func BenchmarkRemoveElementaryCycles(b *testing.B) {
	// Keep cycle count small and disjoint so Johnson's algorithm runs deterministically
	// without hitting the 3s timeout.
	n := 100
	spec := make([][]int, n)
	for i := 0; i < n; i++ {
		if i+1 < n {
			spec[i] = append(spec[i], i+1)
		}
		if i > 0 && i%20 == 0 {
			spec[i] = append(spec[i], i-3)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		g := MakeTestGraph(spec)
		b.StartTimer()

		cycles := g.RemoveElementaryCycles()
		if len(cycles) == 0 {
			b.Fatal("expected elementary cycles to be found")
		}
	}
}
