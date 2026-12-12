package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// expr parses a comma expression.
func (p *parser) expr() *ast.Expr {
	e := p.assignExpr()
	for p.isP(",") {
		p.next()
		r := p.rv(p.assignExpr())
		e = &ast.Expr{Op: ast.EComma, Type: r.Type, L: e, R: r, Line: e.Line}
	}
	return e
}

var assignOps = map[string]ast.ExprOp{
	"+=": ast.EAdd, "-=": ast.ESub, "*=": ast.EMul, "/=": ast.EDiv, "%=": ast.EMod,
	"&=": ast.EAnd, "|=": ast.EOr, "^=": ast.EXor, "<<=": ast.EShl, ">>=": ast.EShr,
}

func (p *parser) assignExpr() *ast.Expr {
	lhs := p.condExpr()
	t := p.tok()
	if t.Kind != lex.Punct {
		return lhs
	}
	if t.Text == "=" {
		p.next()
		return p.assign(lhs, p.assignExpr(), t)
	}
	if op, ok := assignOps[t.Text]; ok {
		p.next()
		return p.opAssign(op, lhs, p.assignExpr(), t)
	}
	return lhs
}

func (p *parser) condExpr() *ast.Expr {
	c := p.binaryExpr(0)
	if !p.isP("?") {
		return c
	}
	at := p.next()
	c = p.scalar(c, at)
	a := p.rv(p.expr())
	p.expect(":")
	b := p.rv(p.condExpr())
	var t *types.Type
	switch {
	case a.Type.IsInteger() && b.Type.IsInteger():
		t = types.Common(a.Type, b.Type)
	case a.Type.IsPtr() && b.Type.IsPtr():
		t = a.Type
		if a.Type.Elem.Kind != types.Void && b.Type.Elem.Kind == types.Void {
			t = b.Type
		}
	case a.Type.IsPtr() && b.Type.IsInteger():
		t = a.Type
	case a.Type.IsInteger() && b.Type.IsPtr():
		t = b.Type
	case a.Type.Kind == types.Void && b.Type.Kind == types.Void:
		t = types.VoidT
	case a.Type.IsRecord() && a.Type == b.Type:
		t = a.Type
	default:
		p.fail(at, "type mismatch in conditional expression")
	}
	if t.Kind != types.Void && !t.IsRecord() {
		a, b = p.conv(a, t), p.conv(b, t)
	}
	return &ast.Expr{Op: ast.ECond, Type: t, C: c, L: a, R: b, Line: at.Line}
}

type binInfo struct {
	op   ast.ExprOp
	prec int
	swap bool
}

var binOps = map[string]binInfo{
	"||": {ast.ELOr, 1, false}, "&&": {ast.ELAnd, 2, false},
	"|": {ast.EOr, 3, false}, "^": {ast.EXor, 4, false}, "&": {ast.EAnd, 5, false},
	"==": {ast.EEq, 6, false}, "!=": {ast.ENe, 6, false},
	"<": {ast.ELt, 7, false}, ">": {ast.ELt, 7, true},
	"<=": {ast.ELe, 7, false}, ">=": {ast.ELe, 7, true},
	"<<": {ast.EShl, 8, false}, ">>": {ast.EShr, 8, false},
	"+": {ast.EAdd, 9, false}, "-": {ast.ESub, 9, false},
	"*": {ast.EMul, 10, false}, "/": {ast.EDiv, 10, false}, "%": {ast.EMod, 10, false},
}

func (p *parser) binaryExpr(minPrec int) *ast.Expr {
	l := p.castExpr()
	for {
		t := p.tok()
		if t.Kind != lex.Punct {
			return l
		}
		info, ok := binOps[t.Text]
		if !ok || info.prec <= minPrec {
			return l
		}
		p.next()
		r := p.binaryExpr(info.prec)
		if info.swap {
			l, r = r, l
		}
		l = p.binary(info.op, l, r, t)
	}
}
