package rust_grammar

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLexerEdgeCasesViaParser(t *testing.T) {
	tests := []struct {
		name         string
		src          string
		expectedPubs []string
		expectedUses []string
	}{
		{
			name: "multi-hash raw, byte, c, and escaped strings do not leak fake statements",
			src: `
let _ = r##" "# pub fn fake_raw_hashes() {} "##;
let _ = "escaped \" pub fn fake_escaped() {}";
let _ = b"byte \" pub fn fake_byte() {}";
let _ = br#"raw byte " pub fn fake_br() {}"#;
let _ = cr#"raw c " pub fn fake_cr() {}"#;
pub fn real_after_strings() {}
`,
			expectedPubs: []string{"real_after_strings"},
		},
		{
			name: "char and byte-char escapes do not swallow subsequent code alongside lifetimes",
			src: `
const CHARS: [char; 4] = ['\'', '"', '\x22', '\u{0022}'];
const BYTE_QUOTE: u8 = b'"';
fn with_lifetimes<'a>(_x: &'static str, _y: &'a str) {}
pub fn real_after_chars() {}
`,
			expectedPubs: []string{"real_after_chars"},
		},
		{
			name: "line comments, deeply nested block comments, and unterminated comment",
			src: `
// pub fn fake_line_comment() {}
/* outer /* mid /* inner */ pub fn fake_nested() {} */ outer */
pub fn real_between_comments() {}
/* unterminated /* comment pub fn fake_eof() {}
`,
			expectedPubs: []string{"real_between_comments"},
		},
		{
			name: "plain r, b, c, br, cr identifiers work in use paths",
			src: `
use r::b::c::br::cr::item;
`,
			expectedUses: []string{"r::b::c::br::cr::item"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := parseBytes("test.rs", []byte(tt.src))
			require.NoError(t, err)

			var pubs []string
			var uses []string
			for _, stmt := range parsed.Statements {
				if stmt.Pub != nil {
					pubs = append(pubs, string(stmt.Pub.Name))
				}
				if stmt.Use != nil {
					for _, u := range stmt.Use.Flatten() {
						path := ""
						for _, s := range u.PathSlices {
							path += s + "::"
						}
						uses = append(uses, path+string(u.Name.Original))
					}
				}
			}
			require.Equal(t, tt.expectedPubs, pubs)
			require.Equal(t, tt.expectedUses, uses)
		})
	}
}
