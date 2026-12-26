//nolint:govet
package rust_grammar

import (
	"strings"
)

type Ident string

func (i *Ident) Capture(values []string) error {
	*i = Ident(strings.TrimPrefix(values[0], "r#"))
	return nil
}

type PathString string

func (p *PathString) Capture(values []string) error {
	raw := values[0]
	if first, last := strings.IndexByte(raw, '"'), strings.LastIndexByte(raw, '"'); first != -1 && last > first {
		*p = PathString(raw[first+1 : last])
		return nil
	}
	*p = PathString(raw)
	return nil
}

type PathAttr struct {
	Path PathString `"#" "[" "path" "=" @String "]" ("#" "[" (Ident | String | PathSep | ALL | ANY | "," | "(" | ")" | "=" | "{" | "}" | ";")* "]")*`
}

type Mod struct {
	PathAttr   *PathAttr `@@?`
	Pub        bool      `@"pub"? ("(" (Ident | PathSep)* ")")? "mod"`
	Name       Ident     `@Ident`
	Local      bool      `@"{"?`
	InlineMods []string
}

func (m *Mod) CustomPath() string {
	if m.PathAttr == nil {
		return ""
	}
	return string(m.PathAttr.Path)
}
