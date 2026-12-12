package irgen

import "github.com/rimsky-yamatov/fcc/internal/ast"

// constAddr evaluates an address or integer constant expression of the form
// symbol + offset (symbol may be empty).
func (g *gen) constExpr(e *ast.Expr) (string, int64, bool) {
	if v, ok := ast.EvalInt(e); ok {
		return "", v, true
	}
	switch e.Op {
	case ast.ECast:
		if e.Type.Size() == 8 {
			return g.constExpr(e.L)
		}
	case ast.EAddr:
		return g.constAddr(e.L)
	case ast.EAdd, ast.ESub:
		s, a, ok := g.constExpr(e.L)
		if !ok {
			return "", 0, false
		}
		v, ok := ast.EvalInt(e.R)
		if !ok {
			return "", 0, false
		}
		if e.Op == ast.ESub {
			v = -v
		}
		return s, a + v, true
	case ast.ECond:
		c, ok := ast.EvalInt(e.C)
		if !ok {
			return "", 0, false
		}
		if c != 0 {
			return g.constExpr(e.L)
		}
		return g.constExpr(e.R)
	case ast.EStr:
		return g.strGlobal(e.Str), 0, true
	}
	return "", 0, false
}

func (g *gen) constAddr(e *ast.Expr) (string, int64, bool) {
	switch e.Op {
	case ast.ESym:
		switch e.Sym.Kind {
		case ast.SymGlobal, ast.SymFunc:
			return e.Sym.Link, 0, true
		}
	case ast.EStr:
		return g.strGlobal(e.Str), 0, true
	case ast.ECompound:
		if e.Sym.Kind == ast.SymGlobal {
			return e.Sym.Link, 0, true
		}
	case ast.EMember:
		s, a, ok := g.constAddr(e.L)
		return s, a + e.Val, ok
	case ast.EDeref:
		return g.constExpr(e.L)
	}
	return "", 0, false
}
