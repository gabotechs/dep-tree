//nolint:govet
package js_grammar

type AliasedName struct {
	// `type` can also be the name itself, as in `{ type }` or `{ type as kind }`.
	Original string `("type" (?! "," | "}" | "as" (Ident|String) ("," | "}")))? @(Ident|String)`
	Alias    string `("as" @(Ident|String))?`
}

type ExportDeconstruction struct {
	Names []AliasedName `"{" (@@ ("," @@)* ","?)? "}"`
}

type DeclarationExport struct {
	Name string `"export" "declare"? "async"? "abstract"? ("const" "enum"|"function" ALL?|"let"|"const"|"var"|"class"|"type"|"interface"|"enum"|"namespace") @Ident`
}

type ListExport struct {
	ExportDeconstruction *ExportDeconstruction `"export" "type"? @@`
}

type DefaultExport struct {
	Default bool `"export" @"default"`
}

type ProxyExport struct {
	ExportDeconstruction *ExportDeconstruction `"export" "type"? (@@`
	ExportAll            bool                  `                    | (@ALL`
	ExportAllAlias       string                `                            ("as" @(Ident|String))?)) `
	From                 string                `"from" @String`
}
