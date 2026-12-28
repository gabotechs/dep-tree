package explain

import (
	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/gabotechs/dep-tree/internal/utils"
)

type scopedParser[T any] struct {
	inner   graph.NodeParser[T]
	fromSet utils.Set[string]
	toSet   utils.Set[string]
}

func (s *scopedParser[T]) Node(id string) (*graph.Node[T], error) {
	return s.inner.Node(id)
}

func (s *scopedParser[T]) Deps(n *graph.Node[T]) ([]*graph.Node[T], error) {
	if !s.fromSet.Has(n.Id) {
		return nil, nil
	}
	deps, err := s.inner.Deps(n)
	if err != nil {
		return nil, err
	}
	filtered := make([]*graph.Node[T], 0, len(deps))
	for _, dep := range deps {
		if s.toSet.Has(dep.Id) {
			filtered = append(filtered, dep)
		}
	}
	return filtered, nil
}

func Explain[T any](
	parser graph.NodeParser[T],
	fromFiles []string,
	toFiles []string,
	callbacks graph.LoadCallbacks[T],
) ([][2]*graph.Node[T], error) {
	fromSet := utils.SetFromSlice(fromFiles)
	toSet := utils.SetFromSlice(toFiles)

	// 1. Build the graph scoped to direct edges from fromFiles to toFiles.
	g := graph.NewGraph[T]()
	scoped := &scopedParser[T]{inner: parser, fromSet: fromSet, toSet: toSet}
	err := g.Load(fromFiles, scoped, callbacks)
	if err != nil {
		return nil, err
	}

	// 2. Load all the dependencies between the two batches of files.
	nodes := g.AllNodes()
	var deps [][2]*graph.Node[T]
	for _, node := range nodes {
		if fromSet.Has(node.Id) {
			for _, toFile := range toFiles {
				toNode := g.Get(toFile)
				if toNode != nil && g.HasEdgeFromTo(node.ID(), toNode.ID()) {
					deps = append(deps, [2]*graph.Node[T]{node, toNode})
				}
			}
		}
	}

	return deps, nil
}
