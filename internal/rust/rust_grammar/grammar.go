//nolint:govet
package rust_grammar

import (
	"bytes"
	"os"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
	"github.com/gabotechs/dep-tree/internal/language"
)

type Enum struct {
	Name Ident `"enum" @Ident`
}

type Statement struct {
	Pos  lexer.Position
	Mod  *Mod  `@@`
	Use  *Use  `| @@`
	Pub  *Pub  `| @@`
	Enum *Enum `| @@`
}

type File struct {
	Statements []*Statement `(@@ | ANY | ALL | String | Punct | PathSep | Ident)*`
	Path       string
	loc        int
	size       int
}

func (f File) Loc() int {
	return f.loc
}

func (f File) Size() int {
	return f.size
}

var parser = participle.MustBuild[File](
	participle.Lexer(rustLexerDef{}),
	participle.UseLookahead(1024),
)

func parseBytes(filePath string, content []byte) (*File, error) {
	file, err := parser.ParseBytes(filePath, content)
	if err != nil {
		return nil, err
	}
	assignInlineModScopes(filePath, content, file)
	return file, nil
}

type inlineModFrame struct {
	name  string
	depth int
}

func hasLocalMod(stmts []*Statement) bool {
	for _, stmt := range stmts {
		if stmt.Mod != nil && stmt.Mod.Local {
			return true
		}
	}
	return false
}

func attachInlineScope(stmt *Statement, active []inlineModFrame) {
	if len(active) == 0 {
		return
	}
	scope := make([]string, len(active))
	for i, frame := range active {
		scope[i] = frame.name
	}
	if stmt.Use != nil {
		stmt.Use.InlineMods = scope
	} else if stmt.Mod != nil {
		stmt.Mod.InlineMods = scope
	}
}

// assignInlineModScopes attaches enclosing inline `mod name { ... }` scopes to every
// `use` and `mod` statement in the parsed file so `super::` inside inline modules
// (e.g. `#[cfg(test)] mod tests { use super::*; }`) resolves relative to that module.
func assignInlineModScopes(filePath string, content []byte, file *File) {
	if !hasLocalMod(file.Statements) {
		return
	}

	l := newRustLexer(filePath, content)
	stmtIdx := 0
	braceDepth := 0
	pendingModName := ""
	var active []inlineModFrame

	for {
		tok, err := l.Next()
		if err != nil || tok.EOF() {
			break
		}
		for stmtIdx < len(file.Statements) && file.Statements[stmtIdx].Pos.Offset <= tok.Pos.Offset {
			stmt := file.Statements[stmtIdx]
			stmtIdx++
			attachInlineScope(stmt, active)
			if stmt.Mod != nil && stmt.Mod.Local {
				pendingModName = string(stmt.Mod.Name)
			}
		}
		if tok.Type != tokPunct {
			continue
		}
		if tok.Value == "{" {
			braceDepth++
			if pendingModName != "" {
				active = append(active, inlineModFrame{name: pendingModName, depth: braceDepth})
				pendingModName = ""
			}
		} else if tok.Value == "}" {
			braceDepth--
			for len(active) > 0 && braceDepth < active[len(active)-1].depth {
				active = active[:len(active)-1]
			}
		}
	}
}

func Parse(filePath string) (*language.FileInfo, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	file, err := parseBytes(filePath, content)
	if err != nil {
		return nil, err
	}
	return &language.FileInfo{
		Content: file,
		Loc:     bytes.Count(content, []byte("\n")),
		Size:    len(content),
		AbsPath: filePath,
	}, nil
}
