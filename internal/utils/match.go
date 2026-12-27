package utils

import (
	"path/filepath"

	"github.com/bmatcuk/doublestar/v4"
)

func GlobstarMatch(pattern string, check string) (bool, error) {
	return doublestar.Match(filepath.ToSlash(pattern), filepath.ToSlash(check))
}

func ValidateGlobstar(pattern string) bool {
	return doublestar.ValidatePattern(filepath.ToSlash(pattern))
}
