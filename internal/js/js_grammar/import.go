//nolint:govet
package js_grammar

type ImportDeconstruction struct {
	Names []AliasedName `"{" (@@ ("," @@)* ","?)? "}"`
}

type AllImport struct {
	Alias string `ALL ("as" @Ident)?`
}

type SelectionImport struct {
	AllImport      *AllImport            `(@@?`
	Deconstruction *ImportDeconstruction ` @@?)!`
}

type Imported struct {
	Default         bool             `(@Ident? ","?`
	SelectionImport *SelectionImport ` @@?)!`
}

type StaticImport struct {
	// `type`, `defer` and `source` can also be the name of the default import.
	Imported *Imported `"import" (("type" | "defer" | "source") (?! "," | "from" String))? (@@ "from")?`
	Path     string    `@String`
}

type DynamicImport struct {
	Path string `"import" "(" @String (")" | ",")`
}

type Require struct {
	Names []string `(("const"|"let"|"var") ( "{" @Ident (":" Ident)? ("," (@Ident (":" Ident)?)?)* "}"`
	Alias string   `                                                                                 | @Ident ) "=")?`
	Path  string   `"require" "(" @String ")"`
}
