package python_grammar

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func generatePythonFixture(blocks int) string {
	var sb strings.Builder
	sb.WriteString(`"""Generated Python module for parser benchmarks.

Includes docstrings, relative and absolute imports, classes, functions,
type aliases, and assignments.
"""

from __future__ import annotations

import os
import sys as system
from typing import Any, Optional
from .helpers import (
    alpha,
    beta as beta_fn,
)
from ..core import BaseService

DEFAULT_LIMIT: int = 100
`)
	for i := 0; i < blocks; i++ {
		fmt.Fprintf(&sb, `
type Record%d = dict[str, Any]

class Handler%d(BaseService):
    """Handler number %d with a multiline docstring.

    from fake import ignored
    """

    def __init__(self, limit: int = DEFAULT_LIMIT) -> None:
        self.limit = limit
        self.label = "handler_%d"

    def run(self, items: list[Record%d]) -> Optional[int]:
        # Comment with import foo
        total = 0
        for item in items:
            if item.get("active"):
                total += 1
        return total if total <= self.limit else None


def process_%d(values: list[int]) -> int:
    acc = sum(v for v in values if v > %d)
    return alpha(acc) + beta_fn(acc)
`, i, i, i, i, i, i, i%5)
	}
	return sb.String()
}

func BenchmarkParse(b *testing.B) {
	cases := []struct {
		name   string
		blocks int
	}{
		{name: "Small", blocks: 2},
		{name: "Medium", blocks: 20},
		{name: "Large", blocks: 100},
	}

	dir := b.TempDir()
	for _, tc := range cases {
		src := generatePythonFixture(tc.blocks)
		path := filepath.Join(dir, tc.name+".py")
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			b.Fatal(err)
		}

		b.Run(tc.name, func(b *testing.B) {
			b.SetBytes(int64(len(src)))
			b.ResetTimer()
			for b.Loop() {
				fi, err := Parse(path)
				if err != nil {
					b.Fatal(err)
				}
				if fi.Content == nil {
					b.Fatal("expected parsed content")
				}
			}
		})
	}
}
