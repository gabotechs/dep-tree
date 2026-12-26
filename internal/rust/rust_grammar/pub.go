//nolint:govet
package rust_grammar

type Pub struct {
	Name Ident `"pub" ("(" (Ident | PathSep)* ")")? ( ( ("const" | "async" | "gen" | "unsafe" | "default")* ("extern" String?)? "fn" ) | ( "unsafe"? "auto"? "trait" ) | "struct" | "union" | "enum" | "type" | ("static" "mut"?) | "const" ) @Ident`
}
