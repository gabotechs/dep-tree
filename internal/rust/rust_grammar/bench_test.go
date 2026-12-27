package rust_grammar

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func generateRustFixture(blocks int) string {
	var sb strings.Builder
	sb.WriteString(`//! Generated Rust module for parser benchmarks.

use std::collections::{BTreeMap, HashMap};
use crate::core::{Config, Engine as CoreEngine};
use super::helpers::{alpha, beta};

pub mod submod;
pub use crate::core::Result;

/*
 * Block comment:
 * use fake::module;
 * pub mod not_a_mod;
 */
`)
	for i := 0; i < blocks; i++ {
		fmt.Fprintf(&sb, `
pub enum State%d {
    Idle,
    Running(usize),
    Done(String),
}

pub struct Worker%d {
    pub id: usize,
    name: String,
    cache: HashMap<String, usize>,
}

impl Worker%d {
    pub fn new(id: usize) -> Self {
        let _raw = r#"use not_imported::item;"#;
        Self {
            id,
            name: format!("worker_{}", id),
            cache: HashMap::new(),
        }
    }

    pub fn execute(&mut self, cfg: &Config) -> State%d {
        let v = alpha(self.id) + beta(cfg.limit());
        self.cache.insert(self.name.clone(), v);
        State%d::Running(v)
    }
}
`, i, i, i, i, i)
	}
	sb.WriteString(`
#[cfg(test)]
mod tests {
    use super::*;
    use crate::core::Config;

    #[test]
    fn smoke() {
        let mut w = Worker0::new(1);
        let _ = w.execute(&Config::default());
    }
}
`)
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
		src := generateRustFixture(tc.blocks)
		path := filepath.Join(dir, tc.name+".rs")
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
