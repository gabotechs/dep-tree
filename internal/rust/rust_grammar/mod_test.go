package rust_grammar

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMod(t *testing.T) {
	tests := []struct {
		Name         string
		ExpectedMods []Mod
	}{
		{
			Name: "mod mod",
			ExpectedMods: []Mod{{
				Name: Ident("mod"),
			}},
		},
		{
			Name: "pub mod mod",
			ExpectedMods: []Mod{{
				Pub:  true,
				Name: Ident("mod"),
			}},
		},
		{
			Name: "pub mod r#async",
			ExpectedMods: []Mod{{
				Pub:  true,
				Name: Ident("async"),
			}},
		},
		{
			Name: "pub(in crate::this) mod mod",
			ExpectedMods: []Mod{{
				Pub:  true,
				Name: Ident("mod"),
			}},
		},
		{
			Name: "mod mod {}",
			ExpectedMods: []Mod{{
				Name:  Ident("mod"),
				Local: true,
			}},
		},
		{
			Name: `#[path = "unix/imp.rs"] pub mod imp;`,
			ExpectedMods: []Mod{{
				PathAttr: &PathAttr{Path: PathString("unix/imp.rs")},
				Pub:      true,
				Name:     Ident("imp"),
			}},
		},
		{
			Name: `#[path = "custom.rs"] #[cfg(unix)] mod custom;`,
			ExpectedMods: []Mod{{
				PathAttr: &PathAttr{Path: PathString("custom.rs")},
				Name:     Ident("custom"),
			}},
		},
		{
			Name:         `macro_rules! def { ($m:ident) => { mod $m; }; }`,
			ExpectedMods: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)

			content := []byte(tt.Name)
			parsed, err := parseBytes("", content)
			a.NoError(err)

			var mods []Mod
			for _, stmt := range parsed.Statements {
				if stmt.Mod != nil {
					mods = append(mods, *stmt.Mod)
				}
			}

			a.Equal(tt.ExpectedMods, mods)
		})
	}
}
