package tree

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"

	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/gabotechs/dep-tree/internal/utils"
)

type StructuredTree struct {
	Tree                 map[string]interface{} `json:"tree" yaml:"tree"`
	CircularDependencies [][]string             `json:"circularDependencies" yaml:"circularDependencies"`
	Errors               map[string][]string    `json:"errors" yaml:"errors"`
}

func (t *Tree[T]) makeStructuredTree(
	from string,
	stack *utils.CallStack,
	expanded map[string]struct{},
) (map[string]interface{}, error) {
	if stack == nil {
		stack = utils.NewCallStack()
	}
	if expanded == nil {
		expanded = make(map[string]struct{})
	}
	if err := stack.Push(from); err != nil {
		return nil, errors.New("cannot create a structured object out of the graph because it contains at least 1 cycle: " + err.Error())
	}
	if _, alreadyExpanded := expanded[from]; alreadyExpanded {
		stack.Pop()
		return nil, nil
	}
	expanded[from] = struct{}{}

	children := t.Graph.FromId(from)
	slices.SortFunc(children, func(a, b *graph.Node[T]) int {
		return cmp.Compare(t.display(a), t.display(b))
	})

	var result map[string]interface{}
	for _, to := range children {
		if result == nil {
			result = make(map[string]interface{}, len(children))
		}
		var err error
		result[t.display(to)], err = t.makeStructuredTree(to.Id, stack, expanded)
		if err != nil {
			return nil, err
		}
	}
	stack.Pop()
	return result, nil
}

func (t *Tree[T]) RenderStructured() (string, error) {
	tree, err := t.makeStructuredTree(t.entrypoint.Id, nil, nil)
	if err != nil {
		return "", err
	}

	structuredTree := StructuredTree{
		Tree: map[string]interface{}{
			t.display(t.entrypoint): tree,
		},
		CircularDependencies: make([][]string, 0),
		Errors:               make(map[string][]string),
	}

	for _, cycle := range t.Cycles {
		renderedCycle := make([]string, len(cycle.Stack))
		for i, cycleDepEntry := range cycle.Stack {
			renderedCycle[i] = t.display(t.Graph.Get(cycleDepEntry))
		}
		structuredTree.CircularDependencies = append(structuredTree.CircularDependencies, renderedCycle)
	}

	for _, node := range t.Nodes {
		if len(node.Node.Errors) > 0 {
			erroredNode := t.display(t.Graph.Get(node.Node.Id))
			nodeErrors := make([]string, len(node.Node.Errors))
			for i, err := range node.Node.Errors {
				nodeErrors[i] = err.Error()
			}
			structuredTree.Errors[erroredNode] = nodeErrors
		}
	}

	result, err := json.MarshalIndent(structuredTree, "", "  ")
	if err != nil {
		return "", err
	}

	return string(result), nil
}
