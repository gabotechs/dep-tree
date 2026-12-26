package rust_grammar

import (
	"testing"

	"github.com/alecthomas/participle/v2/lexer"
	"github.com/stretchr/testify/require"
)

type lexedTok struct {
	typ lexer.TokenType
	val string
}

func lexAll(t *testing.T, src string) []lexedTok {
	t.Helper()
	l := newRustLexer("test.rs", []byte(src))
	var out []lexedTok
	for {
		tok, err := l.Next()
		require.NoError(t, err)
		if tok.EOF() {
			break
		}
		out = append(out, lexedTok{typ: tok.Type, val: tok.Value})
	}
	return out
}

func TestRustLexer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []lexedTok
	}{
		{
			name:  "raw, byte, and c strings with hashes and embedded quotes",
			input: `r"a" r##"x "y" "# z"## b"hi\n" br#"raw "b""# c"nul" cr#"raw "c""#`,
			expected: []lexedTok{
				{tokString, `r"a"`},
				{tokString, `r##"x "y" "# z"##`},
				{tokString, `b"hi\n"`},
				{tokString, `br#"raw "b""#`},
				{tokString, `c"nul"`},
				{tokString, `cr#"raw "c""#`},
			},
		},
		{
			name:  "char and byte-char literals with escapes vs lifetimes",
			input: `'a' '"' '\'' '\x41' '\u{1F600}' b'"' &'static str &'a T`,
			expected: []lexedTok{
				{tokString, `'a'`},
				{tokString, `'"'`},
				{tokString, `'\''`},
				{tokString, `'\x41'`},
				{tokString, `'\u{1F600}'`},
				{tokString, `b'"'`},
				{tokANY, `&`},
				{tokANY, `'`},
				{tokIdent, `static`},
				{tokIdent, `str`},
				{tokANY, `&`},
				{tokANY, `'`},
				{tokIdent, `a`},
				{tokIdent, `T`},
			},
		},
		{
			name:  "deeply nested block comments and line comments are elided",
			input: "a /* outer /* mid /* inner */ mid */ outer */ // line comment\nb",
			expected: []lexedTok{
				{tokIdent, "a"},
				{tokIdent, "b"},
			},
		},
		{
			name:  "raw identifiers and plain prefix identifiers",
			input: `r#async r#match r b c br cr`,
			expected: []lexedTok{
				{tokIdent, `r#async`},
				{tokIdent, `r#match`},
				{tokIdent, `r`},
				{tokIdent, `b`},
				{tokIdent, `c`},
				{tokIdent, `br`},
				{tokIdent, `cr`},
			},
		},
		{
			name:  "macro metavariable dollar is ANY not Ident",
			input: `$crate::foo::*`,
			expected: []lexedTok{
				{tokANY, `$`},
				{tokIdent, `crate`},
				{tokPathSep, `::`},
				{tokIdent, `foo`},
				{tokPathSep, `::`},
				{tokALL, `*`},
			},
		},
		{
			name:  "unterminated block comment and raw string do not loop",
			input: `a /* outer /* inner */`,
			expected: []lexedTok{
				{tokIdent, `a`},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, lexAll(t, tt.input))
		})
	}
}
