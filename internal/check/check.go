package check

import (
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/gabotechs/dep-tree/internal/utils"
)

func Check[T any](
	parser graph.NodeParser[T],
	display func(node *graph.Node[T]) string,
	cfg *Config,
	callbacks graph.LoadCallbacks[T],
) error {
	// 1. build the graph.
	files := make([]string, len(cfg.Entrypoints))
	for i, file := range cfg.Entrypoints {
		if filepath.IsAbs(file) {
			files[i] = file
		} else {
			files[i] = filepath.Join(cfg.Path, file)
		}
	}

	g := graph.NewGraph[T]()
	err := g.Load(files, parser, callbacks)
	if err != nil {
		return err
	}

	// 2. Check for rule violations in the graph.
	whiteListKeys := slices.Sorted(maps.Keys(cfg.WhiteList))
	blackListKeys := slices.Sorted(maps.Keys(cfg.BlackList))
	sb := strings.Builder{}
	for _, node := range g.AllNodes() {
		for _, dep := range g.FromId(node.Id) {
			from, to := cfg.rel(node.Id), cfg.rel(dep.Id)
			pass, reason, err := cfg.checkWithKeys(from, to, whiteListKeys, blackListKeys)
			if err != nil {
				return err
			} else if !pass {
				sb.WriteString("- ")
				sb.WriteString(from)
				sb.WriteString(" -> ")
				sb.WriteString(to)
				if reason != "" {
					for _, line := range strings.Split(reason, "\n") {
						sb.WriteString("\n  ")
						sb.WriteString(line)
					}
				}
				sb.WriteString("\n")
			}
		}
	}
	// 3. Check for cycles.
	cycles := g.RemoveElementaryCycles()
	if !cfg.AllowCircularDependencies {
		if len(cycles) > 0 {
			sb.WriteString("\n")
			sb.WriteString("detected circular dependencies:")
			sb.WriteString("\n")
		}
		for _, cycle := range cycles {
			formattedCycleStack := make([]string, len(cycle.Stack))
			for i, el := range cycle.Stack {
				if node := g.Get(el); node != nil {
					formattedCycleStack[i] = display(node)
				} else {
					formattedCycleStack[i] = el
				}
			}

			sb.WriteString("- ")
			sb.WriteString(strings.Join(formattedCycleStack, " -> "))
			sb.WriteString("\n")
		}
	}
	errorMsg := sb.String()
	if len(errorMsg) > 0 {
		return errors.New("Check failed, the following dependencies are not allowed:\n" + errorMsg)
	}
	return nil
}

func (c *Config) matchesFrom(key, from string) (bool, error) {
	if patterns, ok := c.Aliases[key]; ok {
		for _, p := range patterns {
			matched, err := utils.GlobstarMatch(p, from)
			if err != nil || matched {
				return matched, err
			}
		}
		return false, nil
	}
	return utils.GlobstarMatch(key, from)
}

func (c *Config) whiteListCheck(from, to string, keys []string) (bool, string, error) {
	for _, k := range keys {
		rule := c.WhiteList[k]
		doesMatch, err := c.matchesFrom(k, from)
		if err != nil {
			return false, "", err
		}
		if !doesMatch {
			continue
		}
		allowed := false
		for _, dest := range rule.To {
			shouldPass, err := utils.GlobstarMatch(dest, to)
			if err != nil {
				return false, "", err
			}
			if shouldPass {
				allowed = true
				break
			}
		}
		if !allowed {
			return false, rule.Reason, nil
		}
	}
	return true, "", nil
}

func (c *Config) blackListCheck(from, to string, keys []string) (bool, string, error) {
	for _, k := range keys {
		v := c.BlackList[k]
		doesMatch, err := c.matchesFrom(k, from)
		if err != nil {
			return false, "", err
		}
		if doesMatch {
			for _, rule := range v {
				shouldReject, err := utils.GlobstarMatch(rule.To, to)
				if err != nil {
					return false, "", err
				}
				if shouldReject {
					return false, rule.Reason, nil
				}
			}
		}
	}

	return true, "", nil
}

func (c *Config) checkWithKeys(from, to string, whiteListKeys, blackListKeys []string) (bool, string, error) {
	pass, reason, err := c.blackListCheck(from, to, blackListKeys)
	if err != nil || !pass {
		return pass, reason, err
	}
	return c.whiteListCheck(from, to, whiteListKeys)
}

func (c *Config) Check(from, to string) (bool, string, error) {
	return c.checkWithKeys(
		from,
		to,
		slices.Sorted(maps.Keys(c.WhiteList)),
		slices.Sorted(maps.Keys(c.BlackList)),
	)
}

func (c *Config) rel(p string) string {
	relPath, err := filepath.Rel(c.Path, p)
	if err != nil {
		return p
	}
	return relPath
}
