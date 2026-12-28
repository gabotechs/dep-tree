package check

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gabotechs/dep-tree/internal/graph"
)

type componentCheckResult struct {
	unclassified []string
	overlapping  []string
	empty        []string
	violations   []string
	warnings     []string
}

func Check[T any](
	parser graph.NodeParser[T],
	cfg *Config,
	callbacks graph.LoadCallbacks[T],
) ([]string, error) {
	// 1. Build the graph.
	files := make([]string, len(cfg.Entrypoints))
	for i, file := range cfg.Entrypoints {
		if filepath.IsAbs(file) {
			files[i] = file
		} else {
			files[i] = filepath.Join(cfg.Path, file)
		}
	}

	g := graph.NewGraph[T]()
	if err := g.Load(files, parser, callbacks); err != nil {
		return nil, err
	}

	// 2. Check component architecture boundaries.
	compRes, err := checkComponents(cfg, g)
	if err != nil {
		return nil, err
	}

	var sb strings.Builder
	for _, v := range compRes.violations {
		sb.WriteString(v)
		sb.WriteString("\n")
	}
	writeSection(&sb, "unclassified files (do not belong to any component):", compRes.unclassified)
	writeSection(&sb, "overlapping components (files must belong to exactly one component):", compRes.overlapping)
	writeSection(&sb, "empty components (matched no files):", compRes.empty)

	// 3. Check for cycles.
	if !cfg.AllowCircularDependencies {
		writeCycles(cfg, g, &sb)
	}

	if sb.Len() > 0 {
		return compRes.warnings, errors.New("Check failed, the following dependencies are not allowed:\n" + sb.String())
	}
	return compRes.warnings, nil
}

func checkComponents[T any](cfg *Config, g *graph.Graph[T]) (*componentCheckResult, error) {
	res := &componentCheckResult{}
	if len(cfg.Components) == 0 {
		return res, nil
	}
	idx, err := cfg.resolveComponents()
	if err != nil {
		return nil, err
	}
	fileComp, err := classifyFiles(cfg, g, idx, res)
	if err != nil {
		return nil, err
	}
	checkComponentEdges(cfg, g, idx, fileComp, res)
	return res, nil
}

func classifyFiles[T any](cfg *Config, g *graph.Graph[T], idx *componentIndex, res *componentCheckResult) (map[string]string, error) {
	fileComp := make(map[string]string, len(g.AllNodes()))
	usedComps := make(map[string]bool, len(idx.order))

	for _, node := range g.AllNodes() {
		relPath := cfg.rel(node.Id)
		var matched []string
		for _, id := range idx.order {
			ok, err := idx.byID[id].comp.matches(relPath)
			if err != nil {
				return nil, err
			}
			if ok {
				matched = append(matched, id)
			}
		}
		effective := filterShadowedAncestors(matched)
		for _, id := range effective {
			usedComps[id] = true
		}
		switch len(effective) {
		case 0:
			res.unclassified = append(res.unclassified, "- "+relPath)
		case 1:
			fileComp[node.Id] = effective[0]
		default:
			res.overlapping = append(res.overlapping, fmt.Sprintf("- %s (matches: %s)", relPath, strings.Join(effective, ", ")))
		}
	}

	for _, id := range idx.order {
		if !usedComps[id] {
			res.empty = append(res.empty, "- "+id)
		}
	}
	return fileComp, nil
}

func filterShadowedAncestors(matched []string) []string {
	if len(matched) <= 1 {
		return matched
	}
	effective := make([]string, 0, len(matched))
	for _, candidate := range matched {
		prefix := candidate + "/"
		shadowed := false
		for _, other := range matched {
			if strings.HasPrefix(other, prefix) {
				shadowed = true
				break
			}
		}
		if !shadowed {
			effective = append(effective, candidate)
		}
	}
	return effective
}

func checkComponentEdges[T any](cfg *Config, g *graph.Graph[T], idx *componentIndex, fileComp map[string]string, res *componentCheckResult) {
	usedWarnDeps := make(map[[2]string]bool)
	for _, node := range g.AllNodes() {
		fromID, okFrom := fileComp[node.Id]
		if !okFrom {
			continue
		}
		fromComp := idx.byID[fromID]
		for _, dep := range g.FromId(node.Id) {
			toID, okTo := fileComp[dep.Id]
			if !okTo || fromID == toID {
				continue
			}
			toComp := idx.byID[toID]
			from, to := cfg.rel(node.Id), cfg.rel(dep.Id)

			if warnRule, ok := fromComp.warnDependOn[toID]; ok {
				usedWarnDeps[[2]string{fromID, toID}] = true
				res.warnings = append(res.warnings, formatEdgeMessage(fromID, toID, from, to, warnRule.Reason))
			} else if _, allowed := fromComp.mayDependOn[toID]; !allowed && !(toComp.comp.Common && isVisible(fromID, toComp.parent)) {
				res.violations = append(res.violations, formatEdgeMessage(fromID, toID, from, to, ""))
			}
		}
	}

	for _, id := range idx.order {
		for _, targetID := range idx.byID[id].warnTargets {
			if !usedWarnDeps[[2]string{id, targetID}] {
				res.warnings = append(res.warnings, fmt.Sprintf("- [%s -> %s] warning dependency is no longer used and can be removed", id, targetID))
			}
		}
	}
}

func formatEdgeMessage(fromComp, toComp, from, to, reason string) string {
	var sb strings.Builder
	sb.WriteString("- [")
	sb.WriteString(fromComp)
	sb.WriteString(" -> ")
	sb.WriteString(toComp)
	sb.WriteString("] ")
	sb.WriteString(from)
	sb.WriteString(" -> ")
	sb.WriteString(to)
	if reason != "" {
		for _, line := range strings.Split(reason, "\n") {
			sb.WriteString("\n  ")
			sb.WriteString(line)
		}
	}
	return sb.String()
}

func writeSection(sb *strings.Builder, header string, lines []string) {
	if len(lines) == 0 {
		return
	}
	if sb.Len() > 0 {
		sb.WriteString("\n")
	}
	sb.WriteString(header)
	sb.WriteString("\n")
	for _, line := range lines {
		sb.WriteString(line)
		sb.WriteString("\n")
	}
}

func writeCycles[T any](cfg *Config, g *graph.Graph[T], sb *strings.Builder) {
	cycles := g.RemoveCycles(nil)
	if len(cycles) == 0 {
		return
	}
	if sb.Len() > 0 {
		sb.WriteString("\n")
	}
	sb.WriteString("detected circular dependencies:\n")
	for _, cycle := range cycles {
		formattedCycleStack := make([]string, len(cycle.Stack))
		for i, el := range cycle.Stack {
			formattedCycleStack[i] = cfg.rel(el)
		}
		sb.WriteString("- ")
		sb.WriteString(strings.Join(formattedCycleStack, " -> "))
		sb.WriteString("\n")
	}
}

func (c *Config) rel(p string) string {
	relPath, err := filepath.Rel(c.Path, p)
	if err != nil {
		return p
	}
	return relPath
}
