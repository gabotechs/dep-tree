//nolint:govet
package rust_grammar

type Name struct {
	Original Ident `@Ident`
	Alias    Ident `("as" @Ident)?`
}

type UsePath struct {
	PathSlices []Ident    `(@Ident PathSep)*`
	All        bool       `(@ALL |`
	Name       *Name      `      @@ |`
	UsePaths   []*UsePath `         "{" (@@ ("," @@)* ","?)? "}" )`
}

type Use struct {
	Pub        bool     `@"pub"? ("(" (Ident | PathSep)* ")")?`
	UsePath    *UsePath `"use" PathSep? @@ ";"`
	InlineMods []string
}

type FlattenUse struct {
	Pub        bool
	PathSlices []string
	All        bool
	Name       Name
	InlineMods []string
}

func flatten(node *UsePath, pathSlices []string, isPub bool, inlineMods []string) []FlattenUse {
	currentSlices := make([]string, len(pathSlices), len(pathSlices)+len(node.PathSlices))
	copy(currentSlices, pathSlices)
	for _, pathSlice := range node.PathSlices {
		currentSlices = append(currentSlices, string(pathSlice))
	}
	switch {
	case node.All:
		return []FlattenUse{
			{
				Pub:        isPub,
				PathSlices: currentSlices,
				All:        true,
				InlineMods: inlineMods,
			},
		}
	case node.Name != nil:
		return []FlattenUse{
			{
				Pub:        isPub,
				PathSlices: currentSlices,
				Name:       *node.Name,
				InlineMods: inlineMods,
			},
		}
	default:
		uses := make([]FlattenUse, 0)
		for _, use := range node.UsePaths {
			uses = append(uses, flatten(use, currentSlices, isPub, inlineMods)...)
		}
		return uses
	}
}

func (u *Use) Flatten() []FlattenUse {
	return flatten(u.UsePath, []string{}, u.Pub, u.InlineMods)
}
