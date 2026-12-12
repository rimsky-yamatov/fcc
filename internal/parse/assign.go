package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (p *parser) needLvalue(l *ast.Expr, at lex.Token) {
	if !l.IsLvalue() || l.Type.Kind == types.Array || l.Type.Kind == types.Func {
		p.fail(at, "lvalue required as left operand of assignment")
	}
}

func (p *parser) assign(l, r *ast.Expr, at lex.Token) *ast.Expr {
	p.needLvalue(l, at)
	if l.Type.IsRecord() {
		if !r.Type.IsRecord() || r.Type.Size() != l.Type.Size() || r.Type.Kind != l.Type.Kind {
			p.fail(at, "incompatible types in assignment")
		}
		return &ast.Expr{Op: ast.EAssign, Type: l.Type, L: l, R: r, Line: at.Line}
	}
	return &ast.Expr{Op: ast.EAssign, Type: l.Type, L: l, R: p.conv(r, l.Type), Line: at.Line}
}

func (p *parser) opAssign(op ast.ExprOp, l, r *ast.Expr, at lex.Token) *ast.Expr {
	p.needLvalue(l, at)
	r = p.rv(r)
	n := &ast.Expr{Op: ast.EOpAssign, BinOp: op, Type: l.Type, L: l, Line: at.Line}
	switch {
	case l.Type.IsPtr() && (op == ast.EAdd || op == ast.ESub) && r.Type.IsInteger():
		n.CT = l.Type
		n.R = p.scale(r, p.elemSize(l.Type, at))
	case l.Type.IsArith() && r.Type.IsArith() && (l.Type.IsFloat() || r.Type.IsFloat()):
		if op != ast.EAdd && op != ast.ESub && op != ast.EMul && op != ast.EDiv {
			p.fail(at, "invalid operands to compound assignment (floating point)")
		}
		n.CT = types.Common(l.Type, r.Type)
		n.R = p.conv(r, n.CT)
	case l.Type.IsInteger() && r.Type.IsInteger():
		if op == ast.EShl || op == ast.EShr {
			n.CT = types.Promote(l.Type)
			n.R = p.conv(r, types.Promote(r.Type))
		} else {
			n.CT = types.Common(l.Type, r.Type)
			n.R = p.conv(r, n.CT)
		}
	default:
		p.fail(at, "invalid operands to compound assignment")
	}
	return n
}

func (p *parser) incDec(op ast.ExprOp, l *ast.Expr, at lex.Token) *ast.Expr {
	p.needLvalue(l, at)
	step := int64(1)
	switch {
	case l.Type.IsPtr():
		step = p.elemSize(l.Type, at)
	case !l.Type.IsInteger() && !l.Type.IsFloat():
		p.fail(at, "invalid operand to increment or decrement")
	}
	return &ast.Expr{Op: op, Type: l.Type, L: l, Val: step, Line: at.Line}
}
