package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (p *parser) line() int { return p.tok().Line }

func (p *parser) num(v int64, t *types.Type) *ast.Expr {
	return &ast.Expr{Op: ast.ENum, Type: t, Val: ast.Wrap(v, t), Line: p.line()}
}

// rv converts an expression to an rvalue: arrays and functions decay to
// pointers.
func (p *parser) rv(e *ast.Expr) *ast.Expr {
	switch e.Type.Kind {
	case types.Array:
		return &ast.Expr{Op: ast.EAddr, Type: types.PtrTo(e.Type.Elem), L: e, Line: e.Line}
	case types.Func:
		return &ast.Expr{Op: ast.EAddr, Type: types.PtrTo(e.Type), L: e, Line: e.Line}
	}
	return e
}

// scalar converts e to an rvalue and requires a scalar type.
func (p *parser) scalar(e *ast.Expr, t lex.Token) *ast.Expr {
	e = p.rv(e)
	if !e.Type.IsScalar() {
		p.fail(t, "scalar type expected")
	}
	if e.Type.IsFloat() {
		zero := p.floatConst(0, e.Type, e.Line)
		return &ast.Expr{Op: ast.ENe, Type: types.IntT, L: e, R: zero, Line: e.Line}
	}
	return e
}

// conv converts e to type t, inserting a cast node when needed.
func (p *parser) conv(e *ast.Expr, t *types.Type) *ast.Expr {
	e = p.rv(e)
	if e.Type == t || types.Same(e.Type, t) {
		return e
	}
	if t.Kind == types.Void {
		return &ast.Expr{Op: ast.ECast, Type: t, L: e, Line: e.Line}
	}
	if f := p.foldConv(e, t); f != nil {
		return f
	}
	if (e.Type.IsFloat() && t.IsPtr()) || (t.IsFloat() && e.Type.IsPtr()) {
		p.fail(lex.Token{Line: e.Line}, "cannot convert between pointer and floating-point types")
	}
	if t.IsRecord() || e.Type.IsRecord() {
		p.fail(lex.Token{File: "", Line: e.Line}, "incompatible types in conversion")
	}
	if e.Op == ast.ENum && t.IsInteger() {
		return &ast.Expr{Op: ast.ENum, Type: t, Val: ast.Wrap(e.Val, t), Line: e.Line}
	}
	return &ast.Expr{Op: ast.ECast, Type: t, L: e, Line: e.Line}
}

// promoteArg applies the default argument promotions.
func (p *parser) promoteArg(e *ast.Expr) *ast.Expr {
	e = p.rv(e)
	if e.Type.IsInteger() && e.Type.Kind < types.Int {
		return p.conv(e, types.IntT)
	}
	if e.Type.Kind == types.Float {
		return p.conv(e, types.DoubleT)
	}
	return e
}

// scale multiplies an integer index by the element size.
func (p *parser) scale(idx *ast.Expr, size int64) *ast.Expr {
	idx = p.conv(idx, types.LongT)
	if size == 1 {
		return idx
	}
	return &ast.Expr{Op: ast.EMul, Type: types.LongT, L: idx, R: p.num(size, types.LongT), Line: idx.Line}
}
