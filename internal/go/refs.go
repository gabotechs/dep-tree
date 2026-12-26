package golang

import (
	"go/ast"
	"go/token"
)

type fileRefs struct {
	unqualified []string
	qualified   [][2]string
}

func collectFileRefs(f *ast.File) fileRefs {
	c := &refCollector{
		scopes: []map[string]struct{}{{}},
	}
	for _, sym := range declaredSymbols(f) {
		c.bind(sym)
	}
	for _, decl := range f.Decls {
		ast.Walk(c, decl)
	}
	return c.refs
}

func walkNonZero[T interface {
	ast.Node
	comparable
}](v ast.Visitor, n T) {
	var zero T
	if n != zero {
		ast.Walk(v, n)
	}
}

func walkAll[T ast.Node](v ast.Visitor, nodes []T) {
	for _, n := range nodes {
		ast.Walk(v, n)
	}
}

type refCollector struct {
	scopes []map[string]struct{}
	refs   fileRefs
}

func (c *refCollector) scoped(fn func()) {
	c.scopes = append(c.scopes, make(map[string]struct{}))
	fn()
	c.scopes = c.scopes[:len(c.scopes)-1]
}

func (c *refCollector) bind(name string) {
	if name == "" || name == "_" {
		return
	}
	c.scopes[len(c.scopes)-1][name] = struct{}{}
}

func (c *refCollector) isBound(name string) bool {
	for i := len(c.scopes) - 1; i >= 0; i-- {
		if _, ok := c.scopes[i][name]; ok {
			return true
		}
	}
	return false
}

func (c *refCollector) bindFieldNames(fl *ast.FieldList) {
	if fl == nil {
		return
	}
	for _, field := range fl.List {
		for _, name := range field.Names {
			c.bind(name.Name)
		}
	}
}

func (c *refCollector) bindOrWalk(tok token.Token, exprs ...ast.Expr) {
	for _, expr := range exprs {
		if tok == token.DEFINE {
			if id, ok := expr.(*ast.Ident); ok {
				c.bind(id.Name)
				continue
			}
		}
		walkNonZero(c, expr)
	}
}

func (c *refCollector) walkFuncType(ft *ast.FuncType, bindParams bool) {
	if ft.TypeParams != nil {
		c.bindFieldNames(ft.TypeParams)
		ast.Walk(c, ft.TypeParams)
	}
	walkNonZero(c, ft.Params)
	walkNonZero(c, ft.Results)
	if bindParams {
		c.bindFieldNames(ft.Params)
		c.bindFieldNames(ft.Results)
	}
}

func (c *refCollector) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}
	if stmt, ok := node.(ast.Stmt); ok {
		return c.visitStmt(stmt)
	}
	switch n := node.(type) {
	case *ast.FuncDecl:
		c.scoped(func() {
			walkNonZero(c, n.Recv)
			c.bindFieldNames(n.Recv)
			c.walkFuncType(n.Type, true)
			walkNonZero(c, n.Body)
		})
		return nil
	case *ast.FuncLit:
		c.scoped(func() {
			c.walkFuncType(n.Type, true)
			walkNonZero(c, n.Body)
		})
		return nil
	case *ast.FuncType:
		c.scoped(func() { c.walkFuncType(n, false) })
		return nil
	case *ast.GenDecl:
		c.visitGenDecl(n)
		return nil
	case *ast.SelectorExpr:
		if id, ok := n.X.(*ast.Ident); ok {
			if !c.isBound(id.Name) {
				c.refs.qualified = append(c.refs.qualified, [2]string{id.Name, n.Sel.Name})
				c.refs.unqualified = append(c.refs.unqualified, id.Name)
			}
		} else {
			ast.Walk(c, n.X)
		}
		return nil
	case *ast.CompositeLit:
		c.visitCompositeLit(n)
		return nil
	case *ast.Field:
		walkNonZero(c, n.Type)
		return nil
	case *ast.Ident:
		if n.Name != "_" && !c.isBound(n.Name) {
			c.refs.unqualified = append(c.refs.unqualified, n.Name)
		}
		return nil
	default:
		return c
	}
}

func (c *refCollector) visitStmt(stmt ast.Stmt) ast.Visitor {
	switch n := stmt.(type) {
	case *ast.BlockStmt:
		c.scoped(func() { walkAll(c, n.List) })
		return nil
	case *ast.IfStmt:
		c.scoped(func() {
			walkNonZero(c, n.Init)
			walkNonZero(c, n.Cond)
			walkNonZero(c, n.Body)
			walkNonZero(c, n.Else)
		})
		return nil
	case *ast.ForStmt:
		c.scoped(func() {
			walkNonZero(c, n.Init)
			walkNonZero(c, n.Cond)
			walkNonZero(c, n.Post)
			walkNonZero(c, n.Body)
		})
		return nil
	case *ast.RangeStmt:
		c.scoped(func() {
			walkNonZero(c, n.X)
			c.bindOrWalk(n.Tok, n.Key, n.Value)
			walkNonZero(c, n.Body)
		})
		return nil
	case *ast.SwitchStmt:
		c.scoped(func() {
			walkNonZero(c, n.Init)
			walkNonZero(c, n.Tag)
			walkNonZero(c, n.Body)
		})
		return nil
	case *ast.TypeSwitchStmt:
		c.scoped(func() {
			walkNonZero(c, n.Init)
			walkNonZero(c, n.Assign)
			walkNonZero(c, n.Body)
		})
		return nil
	case *ast.CaseClause:
		c.scoped(func() {
			walkAll(c, n.List)
			walkAll(c, n.Body)
		})
		return nil
	case *ast.CommClause:
		c.scoped(func() {
			walkNonZero(c, n.Comm)
			walkAll(c, n.Body)
		})
		return nil
	case *ast.AssignStmt:
		walkAll(c, n.Rhs)
		c.bindOrWalk(n.Tok, n.Lhs...)
		return nil
	case *ast.LabeledStmt:
		walkNonZero(c, n.Stmt)
		return nil
	case *ast.BranchStmt:
		return nil
	default:
		return c
	}
}

func (c *refCollector) visitGenDecl(n *ast.GenDecl) {
	for _, spec := range n.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			c.bind(s.Name.Name)
			if s.TypeParams != nil {
				c.scoped(func() {
					c.bindFieldNames(s.TypeParams)
					ast.Walk(c, s.TypeParams)
					walkNonZero(c, s.Type)
				})
			} else {
				walkNonZero(c, s.Type)
			}
		case *ast.ValueSpec:
			walkNonZero(c, s.Type)
			for _, v := range s.Values {
				ast.Walk(c, v)
			}
			for _, name := range s.Names {
				c.bind(name.Name)
			}
		}
	}
}

func (c *refCollector) visitCompositeLit(n *ast.CompositeLit) {
	walkNonZero(c, n.Type)
	_, isMap := n.Type.(*ast.MapType)
	_, isArray := n.Type.(*ast.ArrayType)
	skipIdentKeys := !isMap && !isArray

	for _, elt := range n.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok && skipIdentKeys {
			if _, isIdent := kv.Key.(*ast.Ident); !isIdent {
				ast.Walk(c, kv.Key)
			}
			ast.Walk(c, kv.Value)
		} else {
			ast.Walk(c, elt)
		}
	}
}
