package utils

import (
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

func GlobstarMatch(pattern string, check string) (bool, error) {
	return doublestar.Match(filepath.ToSlash(pattern), filepath.ToSlash(check))
}

func ValidateGlobstar(pattern string) bool {
	return doublestar.ValidatePattern(filepath.ToSlash(pattern))
}

// GlobstarMatchOrdered evaluates an ordered list of glob patterns where a leading '!'
// negates earlier matches (last matching pattern wins, like .gitignore).
// If the first pattern starts with '!', matching starts as true so exclusion-only
// lists (e.g. ['!**/generated/**']) include everything else.
func GlobstarMatchOrdered(patterns []string, check string) (bool, error) {
	if len(patterns) == 0 {
		return false, nil
	}
	matched := strings.HasPrefix(patterns[0], "!")
	for _, p := range patterns {
		pattern, negate := strings.CutPrefix(p, "!")
		ok, err := GlobstarMatch(pattern, check)
		if err != nil {
			return false, err
		}
		if ok {
			matched = !negate
		}
	}
	return matched, nil
}

func ValidateOrderedGlobstar(pattern string) bool {
	p, _ := strings.CutPrefix(pattern, "!")
	return p != "" && ValidateGlobstar(p)
}
