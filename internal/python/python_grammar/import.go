//nolint:govet
package python_grammar

type ImportedName struct {
	Name  string `@Ident`
	Alias string `(Space "as" Space @Ident)?`
}

type ImportTarget struct {
	Path  []string `@Ident (Space? "." Space? @Ident)*`
	Alias string   `(Space "as" Space @Ident)?`
}

type FromImport struct {
	Indented bool           `@Space?`
	Lazy     bool           `(@"lazy" Space)?`
	Relative []bool         `"from" (Space | @".") @"."*`
	Path     []string       `@Ident? (Space? "." Space? @Ident)* Space`
	All      bool           `"import" ( (Space | "\\" NewLine)+ @ALL |`
	Names    []ImportedName `( (Space | "\\" NewLine)+ @@ (Space? "," (Space | "\\" NewLine)* @@)* | Space? "(" (Space|NewLine)* @@ ( (Space|NewLine)* "," (Space|NewLine)* @@ )* (Space|NewLine)* ","? (Space|NewLine)* ")" ) )`
}

type Import struct {
	Indented bool           `@Space?`
	Lazy     bool           `(@"lazy" Space)?`
	Path     []string       `"import" (Space | "\\" NewLine)+ @Ident (Space? "." Space? @Ident)*`
	Alias    string         `(Space "as" Space @Ident)?`
	Extra    []ImportTarget `(Space? "," (Space | "\\" NewLine)* @@)*`
}

func (i *Import) AllTargets() []ImportTarget {
	targets := make([]ImportTarget, 0, 1+len(i.Extra))
	targets = append(targets, ImportTarget{Path: i.Path, Alias: i.Alias})
	targets = append(targets, i.Extra...)
	return targets
}
