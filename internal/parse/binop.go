package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (p *parser) elemSize(t *types.Type, at lex.Token) int64 {
	e := t.Elem
	if e.Kind == types.Void || e.Kind == types.Func {
		return 1
	}
	if e.IsRecord() && !e.Complete {
		p.fail(at, "arithmetic on pointer to incomplete type")
	}
	return e.Size()
}

// binary builds a typed binary expression for the non-assignment operators.
func (p *parser) binary(op ast.ExprOp, l, r *ast.Expr, at lex.Token) *ast.Expr {
	l, r = p.rv(l), p.rv(r)
	switch op {
	case ast.ELAnd, ast.ELOr:
		l, r = p.scalar(l, at), p.scalar(r, at)
		return &ast.Expr{Op: op, Type: types.IntT, L: l, R: r, Line: at.Line}
	case ast.EEq, ast.ENe, ast.ELt, ast.ELe:
		return p.compare(op, l, r, at)
	case ast.EAdd, ast.ESub:
		if l.Type.IsPtr() || r.Type.IsPtr() {
			return p.pointerAddSub(op, l, r, at)
		}
	}
	if l.Type.IsFloat() || r.Type.IsFloat() {
		return p.floatBinary(op, l, r, at)
	}
	if !l.Type.IsInteger() || !r.Type.IsInteger() {
		p.fail(at, "invalid operands to binary operator")
	}
	if op == ast.EShl || op == ast.EShr {
		lt := types.Promote(l.Type)
		return &ast.Expr{Op: op, Type: lt, L: p.conv(l, lt), R: p.conv(r, types.Promote(r.Type)), Line: at.Line}
	}
	ct := types.Common(l.Type, r.Type)
	return &ast.Expr{Op: op, Type: ct, L: p.conv(l, ct), R: p.conv(r, ct), Line: at.Line}
}

func (p *parser) pointerAddSub(op ast.ExprOp, l, r *ast.Expr, at lex.Token) *ast.Expr {
	switch {
	case l.Type.IsPtr() && r.Type.IsInteger():
		return &ast.Expr{Op: op, Type: l.Type, L: l, R: p.scale(r, p.elemSize(l.Type, at)), Line: at.Line}
	case op == ast.EAdd && l.Type.IsInteger() && r.Type.IsPtr():
		return &ast.Expr{Op: op, Type: r.Type, L: r, R: p.scale(l, p.elemSize(r.Type, at)), Line: at.Line}
	case op == ast.ESub && l.Type.IsPtr() && r.Type.IsPtr():
		sz := p.elemSize(l.Type, at)
		d := &ast.Expr{Op: ast.ESub, Type: types.LongT, L: p.conv(l, types.LongT), R: p.conv(r, types.LongT), Line: at.Line}
		if sz == 1 {
			return d
		}
		return &ast.Expr{Op: ast.EDiv, Type: types.LongT, L: d, R: p.num(sz, types.LongT), Line: at.Line}
	}
	p.fail(at, "invalid operands to pointer arithmetic")
	return nil
}

func (p *parser) compare(op ast.ExprOp, l, r *ast.Expr, at lex.Token) *ast.Expr {
	if l.Type.IsPtr() || r.Type.IsPtr() {
		if !l.Type.IsScalar() || !r.Type.IsScalar() {
			p.fail(at, "invalid operands to comparison")
		}
		l, r = p.conv(l, types.ULongT), p.conv(r, types.ULongT)
	} else {
		if !l.Type.IsArith() || !r.Type.IsArith() {
			p.fail(at, "invalid operands to comparison")
		}
		ct := types.Common(l.Type, r.Type)
		l, r = p.conv(l, ct), p.conv(r, ct)
	}
	return &ast.Expr{Op: op, Type: types.IntT, L: l, R: r, Line: at.Line}
}

func (p *parser) floatBinary(op ast.ExprOp, l, r *ast.Expr, at lex.Token) *ast.Expr {
	switch op {
	case ast.EAdd, ast.ESub, ast.EMul, ast.EDiv:
	default:
		p.fail(at, "invalid operands to binary operator (floating point)")
	}
	if !l.Type.IsArith() || !r.Type.IsArith() {
		p.fail(at, "invalid operands to binary operator")
	}
	ct := types.Common(l.Type, r.Type)
	l, r = p.conv(l, ct), p.conv(r, ct)
	if f := p.foldFloatBinary(op, l, r, ct); f != nil {
		return f
	}
	return &ast.Expr{Op: op, Type: ct, L: l, R: r, Line: at.Line}
}
