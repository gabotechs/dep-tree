package graph

import (
	"fmt"
	"time"

	"gonum.org/v1/gonum/graph"
	"gonum.org/v1/gonum/graph/topo"

	"github.com/gabotechs/dep-tree/internal/utils"
)

type Cycle struct {
	Cause [2]string
	Stack []string
}

func (g *Graph[T]) removeCyclesStartingFromNode(node *Node[T], callstack *utils.CallStack, done map[string]bool, cycles *[]Cycle) {
	if done[node.Id] {
		return
	}
	if stack, ok := callstack.CycleFrom(node.Id); ok {
		last, _ := callstack.Back()
		g.RemoveFromToEdge(last, node.Id)
		*cycles = append(*cycles, Cycle{
			Cause: [2]string{last, node.Id},
			Stack: stack,
		})
		return
	}
	_ = callstack.Push(node.Id)
	for _, toNode := range g.FromId(node.Id) {
		g.removeCyclesStartingFromNode(toNode, callstack, done, cycles)
	}
	done[node.Id] = true
	callstack.Pop()
}

// RemoveCyclesStartingFromNode removes cycles that appear in order while performing a depth
// first search from a certain node. Note that this may not remove all cycles in the graph.
func (g *Graph[T]) RemoveCyclesStartingFromNode(node *Node[T]) []Cycle {
	var cycles []Cycle
	g.removeCyclesStartingFromNode(node, utils.NewCallStack(), make(map[string]bool), &cycles)
	return cycles
}

// RemoveElementaryCycles removes all the elementary cycles in the graph. The result
// of this can be non-deterministic.
func (g *Graph[T]) RemoveElementaryCycles() []Cycle {
	johnsonCycles, err := utils.ExecuteWithTimeout(
		time.Second*3,
		func() ([][]graph.Node, error) { return topo.DirectedCyclesIn(g), nil },
	)
	// TODO: there's a bug in topo.DirectedCyclesIn. In certain cases, the function can
	//  freeze forever.
	if err != nil {
		fmt.Println("error executing topo.DirectedCyclesIn: ", err)
	}
	cycles := make([]Cycle, len(johnsonCycles))
	for i, c := range johnsonCycles {
		stack := make([]string, len(c))
		for i, n := range c {
			stack[i] = n.(*Node[T]).Id
		}
		g.RemoveFromToEdge(stack[0], stack[1])
		cycles[i] = Cycle{
			Cause: [2]string{stack[0], stack[1]},
			Stack: stack,
		}
	}

	return cycles
}

// RemoveCycles removes all cycles in the graph using deterministic DFS,
// giving preference to cycles reachable from the provided nodes.
func (g *Graph[T]) RemoveCycles(nodes []*Node[T]) []Cycle {
	var cycles []Cycle
	done := make(map[string]bool)
	callstack := utils.NewCallStack()

	for _, node := range nodes {
		if node != nil {
			g.removeCyclesStartingFromNode(node, callstack, done, &cycles)
		}
	}
	for _, node := range g.AllNodes() {
		g.removeCyclesStartingFromNode(node, callstack, done, &cycles)
	}
	return cycles
}
