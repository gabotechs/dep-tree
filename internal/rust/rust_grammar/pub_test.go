package rust_grammar

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPub(t *testing.T) {
	tests := []struct {
		Name        string
		File        string
		ExpectedPub []Pub
	}{
		{
			Name: "pub fn my_function",
			ExpectedPub: []Pub{{
				Name: Ident("my_function"),
			}},
		},
		{
			Name: "pub unsafe fn my_function",
			ExpectedPub: []Pub{{
				Name: Ident("my_function"),
			}},
		},
		{
			Name: "pub trait my_trait",
			ExpectedPub: []Pub{{
				Name: Ident("my_trait"),
			}},
		},
		{
			Name: "pub struct my_struct",
			ExpectedPub: []Pub{{
				Name: Ident("my_struct"),
			}},
		},
		{
			Name: "pub enum my_enum",
			ExpectedPub: []Pub{{
				Name: Ident("my_enum"),
			}},
		},
		{
			Name: "pub type my_type",
			ExpectedPub: []Pub{{
				Name: Ident("my_type"),
			}},
		},
		{
			Name: "pub(crate) fn my_function and a lot of shit after",
			ExpectedPub: []Pub{{
				Name: Ident("my_function"),
			}},
		},
		{
			Name: "pub async fn my_function ",
			ExpectedPub: []Pub{{
				Name: Ident("my_function"),
			}},
		},
		{
			Name: "pub static VAR",
			ExpectedPub: []Pub{{
				Name: Ident("VAR"),
			}},
		},
		{
			Name: "pub const VAR",
			ExpectedPub: []Pub{{
				Name: Ident("VAR"),
			}},
		},
		{
			Name:        "\"pub type my_type\"",
			ExpectedPub: nil,
		},
		{
			Name: "' pub struct MyStruct '",
			ExpectedPub: []Pub{{
				Name: Ident("MyStruct"),
			}},
		},
		{
			Name: "pub const fn make_val() {}",
			ExpectedPub: []Pub{{
				Name: Ident("make_val"),
			}},
		},
		{
			Name: `pub const unsafe extern "C" fn ffi_fn() {}`,
			ExpectedPub: []Pub{{
				Name: Ident("ffi_fn"),
			}},
		},
		{
			Name: "pub async gen fn stream_items() {}",
			ExpectedPub: []Pub{{
				Name: Ident("stream_items"),
			}},
		},
		{
			Name: "pub union RawData { a: u32 }",
			ExpectedPub: []Pub{{
				Name: Ident("RawData"),
			}},
		},
		{
			Name: "pub static mut GLOBAL: usize = 0;",
			ExpectedPub: []Pub{{
				Name: Ident("GLOBAL"),
			}},
		},
		{
			Name: "pub unsafe auto trait Marker {}",
			ExpectedPub: []Pub{{
				Name: Ident("Marker"),
			}},
		},
		{
			Name: `let _ = r#"pub fn fake_raw() {}"#; let _ = c"pub struct FakeC {}"; let _ = '"'; /* outer /* inner */ pub fn fake_comment() {} */ pub fn real_fn() {}`,
			ExpectedPub: []Pub{{
				Name: Ident("real_fn"),
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			a := require.New(t)
			var content []byte
			if tt.File != "" {
				var err error
				content, err = os.ReadFile(filepath.Join(".test_files", tt.File))
				a.NoError(err)
			} else {
				content = []byte(tt.Name)
			}
			parsed, err := parser.ParseBytes("", content)
			a.NoError(err)

			var pubs []Pub
			for _, stmt := range parsed.Statements {
				if stmt.Pub != nil {
					pubs = append(pubs, *stmt.Pub)
				}
			}

			a.Equal(tt.ExpectedPub, pubs)
		})
	}
}
