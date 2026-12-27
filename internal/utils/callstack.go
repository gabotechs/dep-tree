package utils

import (
	"errors"
	"strings"
)

type CallStack struct {
	items []string
	index map[string]int
}

func NewCallStack() *CallStack {
	return &CallStack{
		index: make(map[string]int),
	}
}

// Push only errors if a cycle is detected.
func (cs *CallStack) Push(entry string) error {
	if _, ok := cs.index[entry]; ok {
		var sb strings.Builder
		sb.WriteString("cycle detected:\n")
		for _, el := range cs.items {
			sb.WriteString(el)
			sb.WriteByte('\n')
		}
		sb.WriteString(entry)
		return errors.New(sb.String())
	}
	cs.index[entry] = len(cs.items)
	cs.items = append(cs.items, entry)
	return nil
}

// CycleFrom returns the cycle slice starting and ending at entry if entry is
// already on the stack, without formatting an error string.
func (cs *CallStack) CycleFrom(entry string) ([]string, bool) {
	idx, ok := cs.index[entry]
	if !ok {
		return nil, false
	}
	n := len(cs.items) - idx
	cycle := make([]string, n+1)
	copy(cycle, cs.items[idx:])
	cycle[n] = entry
	return cycle, true
}

func (cs *CallStack) Pop() {
	n := len(cs.items)
	if n == 0 {
		return
	}
	last := cs.items[n-1]
	cs.items = cs.items[:n-1]
	delete(cs.index, last)
}

func (cs *CallStack) Back() (string, bool) {
	n := len(cs.items)
	if n == 0 {
		return "", false
	}
	return cs.items[n-1], true
}

func (cs *CallStack) Stack() []string {
	return cs.items
}

func (cs *CallStack) Hash() string {
	return strings.Join(cs.items, "-")
}
