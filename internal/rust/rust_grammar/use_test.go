package rust_grammar

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUse(t *testing.T) {
	tests := []struct {
		Name        string
		ExpectedUse []FlattenUse
	}{
		{
			Name: "use something::something;",
			ExpectedUse: []FlattenUse{{
				PathSlices: []string{"something"},
				Name:       Name{Original: Ident("something")},
			}},
		},
		{
			Name: "use something::something as another;",
			ExpectedUse: []FlattenUse{{
				PathSlices: []string{"something"},
				Name:       Name{Original: Ident("something"), Alias: Ident("another")},
			}},
		},
		{
			Name: "pub use something::something;",
			ExpectedUse: []FlattenUse{{
				Pub:        true,
				PathSlices: []string{"something"},
				Name:       Name{Original: Ident("something")},
			}},
		},
		{
			Name: "pub (   crate) use something  ::something  ;",
			ExpectedUse: []FlattenUse{{
				Pub:        true,
				PathSlices: []string{"something"},
				Name:       Name{Original: Ident("something")},
			}},
		},
		{
			Name: "use something::{something};",
			ExpectedUse: []FlattenUse{{
				PathSlices: []string{"something"},
				Name:       Name{Original: Ident("something")},
			}},
		},
		{
			Name: "use something::{one, OrAnother};",
			ExpectedUse: []FlattenUse{
				{
					PathSlices: []string{"something"},
					Name:       Name{Original: Ident("one")},
				},
				{
					PathSlices: []string{"something"},
					Name:       Name{Original: Ident("OrAnother")},
				},
			},
		},
		{
			Name: "use something::{one as two, OrAnother};",
			ExpectedUse: []FlattenUse{
				{
					PathSlices: []string{"something"},
					Name:       Name{Original: Ident("one"), Alias: Ident("two")},
				},
				{
					PathSlices: []string{"something"},
					Name:       Name{Original: Ident("OrAnother")},
				},
			},
		},
		{
			Name: "use one::very_long::veeery_long::path::something;",
			ExpectedUse: []FlattenUse{{
				PathSlices: []string{"one", "very_long", "veeery_long", "path"},
				Name:       Name{Original: Ident("something")},
			}},
		},
		{
			Name: "use one::very_long::veeery_long::path::*;",
			ExpectedUse: []FlattenUse{{
				PathSlices: []string{"one", "very_long", "veeery_long", "path"},
				All:        true,
			}},
		},
		{
			Name: "pub use crate::ast::{Node, Operator};\n",
			ExpectedUse: []FlattenUse{
				{
					Pub:        true,
					PathSlices: []string{"crate", "ast"},
					Name:       Name{Original: Ident("Node")},
				},
				{
					Pub:        true,
					PathSlices: []string{"crate", "ast"},
					Name:       Name{Original: Ident("Operator")},
				},
			},
		},
		{
			Name: "use crate::{one::One, another::*};",
			ExpectedUse: []FlattenUse{
				{
					PathSlices: []string{"crate", "one"},
					Name:       Name{Original: Ident("One")},
				},
				{
					PathSlices: []string{"crate", "another"},
					All:        true,
				},
			},
		},
		{
			Name: "use crate::ast::{\n\tExpr,\n\tStmt,\n};",
			ExpectedUse: []FlattenUse{
				{
					PathSlices: []string{"crate", "ast"},
					Name:       Name{Original: Ident("Expr")},
				},
				{
					PathSlices: []string{"crate", "ast"},
					Name:       Name{Original: Ident("Stmt")},
				},
			},
		},
		{
			Name: "use ::my_crate::sub::{Item,};",
			ExpectedUse: []FlattenUse{
				{
					PathSlices: []string{"my_crate", "sub"},
					Name:       Name{Original: Ident("Item")},
				},
			},
		},
		{
			Name:        "use crate::empty::{};",
			ExpectedUse: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)

			content := []byte(tt.Name)
			parsed, err := parseBytes("", content)
			a.NoError(err)

			var uses []FlattenUse
			for _, stmt := range parsed.Statements {
				if stmt.Use != nil {
					uses = append(uses, stmt.Use.Flatten()...)
				}
			}

			a.Equal(tt.ExpectedUse, uses)
		})
	}
}

func TestUse_InlineModScopes(t *testing.T) {
	src := `
use crate::top;
mod tests {
	fn helper() { let _ = '{'; }
	use super::*;
	mod nested {
		use super::super::other;
	}
}
use super::after;
`
	parsed, err := parseBytes("", []byte(src))
	require.NoError(t, err)

	var uses []FlattenUse
	for _, stmt := range parsed.Statements {
		if stmt.Use != nil {
			uses = append(uses, stmt.Use.Flatten()...)
		}
	}
	require.Equal(t, []FlattenUse{
		{PathSlices: []string{"crate"}, Name: Name{Original: "top"}},
		{PathSlices: []string{"super"}, All: true, InlineMods: []string{"tests"}},
		{PathSlices: []string{"super", "super"}, Name: Name{Original: "other"}, InlineMods: []string{"tests", "nested"}},
		{PathSlices: []string{"super"}, Name: Name{Original: "after"}},
	}, uses)
}
