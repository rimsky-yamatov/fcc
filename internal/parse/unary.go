package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (p *parser) castExpr() *ast.Expr {
	if p.isP("(") && p.isTypeStartAt(1) {
		start := p.next()
		t := p.typeName()
		p.expect(")")
		if p.isP("{") {
			return p.postfixTail(p.compoundLiteral(t, start))
		}
		e := p.castExpr()
		if t.Kind == types.Void {
			return &ast.Expr{Op: ast.ECast, Type: t, L: p.rv(e), Line: start.Line}
		}
		if t.Kind == types.Array || t.Kind == types.Func {
			p.fail(start, "cast specifies an array or function type")
		}
		return p.conv(e, t)
	}
	return p.unary()
}

func (p *parser) deref(e *ast.Expr, at lex.Token) *ast.Expr {
	e = p.rv(e)
	if !e.Type.IsPtr() {
		p.fail(at, "invalid type argument of unary '*'")
	}
	if e.Type.Elem.Kind == types.Void {
		p.fail(at, "dereferencing 'void *' pointer")
	}
	return &ast.Expr{Op: ast.EDeref, Type: e.Type.Elem, L: e, Line: at.Line}
}

func (p *parser) unary() *ast.Expr {
	t := p.tok()
	if t.Kind == lex.Ident {
		switch t.Text {
		case "sizeof":
			return p.sizeofExpr()
		case "_Alignof", "__alignof__", "__alignof":
			p.next()
			p.expect("(")
			ty := p.typeName()
			p.expect(")")
			return p.num(ty.Align(), types.ULongT)
		}
		return p.postfix()
	}
	if t.Kind != lex.Punct {
		return p.postfix()
	}
	switch t.Text {
	case "+", "-", "~":
		p.next()
		e := p.rv(p.castExpr())
		if e.Type.IsFloat() && t.Text != "~" {
			if t.Text == "-" {
				if e.Op == ast.ENum {
					return p.floatConst(-floatOf(e), e.Type, t.Line)
				}
				return &ast.Expr{Op: ast.ENeg, Type: e.Type, L: e, Line: t.Line}
			}
			return e
		}
		if !e.Type.IsInteger() {
			p.fail(t, "wrong type argument to unary '%s'", t.Text)
		}
		pt := types.Promote(e.Type)
		e = p.conv(e, pt)
		switch t.Text {
		case "-":
			return &ast.Expr{Op: ast.ENeg, Type: pt, L: e, Line: t.Line}
		case "~":
			return &ast.Expr{Op: ast.ENot, Type: pt, L: e, Line: t.Line}
		}
		return e
	case "!":
		p.next()
		e := p.scalar(p.castExpr(), t)
		return &ast.Expr{Op: ast.ELNot, Type: types.IntT, L: e, Line: t.Line}
	case "*":
		p.next()
		return p.deref(p.castExpr(), t)
	case "&":
		p.next()
		e := p.castExpr()
		if !e.IsLvalue() && e.Type.Kind != types.Func {
			p.fail(t, "lvalue required as unary '&' operand")
		}
		if e.Op == ast.EMember && e.BitWidth > 0 {
			p.fail(t, "cannot take the address of a bit-field")
		}
		return &ast.Expr{Op: ast.EAddr, Type: types.PtrTo(e.Type), L: e, Line: t.Line}
	case "++", "--":
		p.next()
		op := ast.EPreInc
		if t.Text == "--" {
			op = ast.EPreDec
		}
		return p.incDec(op, p.unary(), t)
	}
	return p.postfix()
}

func (p *parser) sizeofExpr() *ast.Expr {
	t := p.next()
	var ty *types.Type
	if p.isP("(") && p.isTypeStartAt(1) {
		p.next()
		ty = p.typeName()
		p.expect(")")
	} else {
		e := p.unary()
		if e.Op == ast.ESym && e.Sym.VLALen != nil {
			n := &ast.Expr{Op: ast.ESym, Type: types.LongT, Sym: e.Sym.VLALen, Line: t.Line}
			return p.conv(&ast.Expr{Op: ast.EMul, Type: types.LongT, L: n, R: p.num(e.Type.Elem.Size(), types.LongT), Line: t.Line}, types.ULongT)
		}
		ty = e.Type
	}
	if ty.Kind == types.Array && ty.Len == types.DynLen {
		p.fail(t, "sizeof of a variable length array type is only supported on the variable itself")
	}
	if ty.IsRecord() && !ty.Complete || ty.Kind == types.Array && ty.Len < 0 {
		p.fail(t, "invalid application of 'sizeof' to an incomplete type")
	}
	return p.num(ty.Size(), types.ULongT)
}
