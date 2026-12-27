package js_grammar

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func generateTSFixture(blocks int) string {
	var sb strings.Builder
	sb.WriteString(`// Generated TypeScript fixture for parser benchmarks.
import React, { useEffect, useMemo, useState } from 'react'
import * as utils from './utils'
import type { Config, Result } from '../types'
import './styles.css'

export { helperA, helperB as renamedHelper } from './helpers'
export * from './constants'

/*
 * Block comment with import-like text:
 * import { fake } from './not-an-import'
 * export const nope = 1
 */
`)
	for i := 0; i < blocks; i++ {
		fmt.Fprintf(&sb, `
export interface Item%d {
  id: string
  count: number
  label?: string
}

export const compute%d = (items: Item%d[], cfg: Config): Result => {
  const msg = `+"`"+`processing ${items.length} items for %d`+"`"+`
  // inline comment: import { x } from 'y'
  const filtered = items.filter((it) => it.count > %d && it.label !== "skip")
  return utils.summarize(filtered, cfg, msg)
}

export async function loadDynamic%d(name: string) {
  const mod = await import('./plugins/plugin_%d')
  const legacy = require('./legacy/mod_%d')
  return { mod, legacy, name }
}
`, i, i, i, i, i%5, i, i%4, i%4)
	}
	sb.WriteString("\nexport default compute0\n")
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
		src := generateTSFixture(tc.blocks)
		path := filepath.Join(dir, tc.name+".ts")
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
