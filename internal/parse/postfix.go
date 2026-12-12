package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (p *parser) postfix() *ast.Expr { return p.postfixTail(p.primary()) }

func (p *parser) postfixTail(e *ast.Expr) *ast.Expr {
	for {
		t := p.tok()
		if t.Kind != lex.Punct {
			return e
		}
		switch t.Text {
		case "[":
			p.next()
			idx := p.expr()
			p.expect("]")
			e = p.deref(p.binary(ast.EAdd, e, idx, t), t)
		case "(":
			p.next()
			e = p.call(e, t)
		case ".":
			p.next()
			e = p.member(e, t)
		case "->":
			p.next()
			e = p.member(p.deref(e, t), t)
		case "++":
			p.next()
			e = p.incDec(ast.EPostInc, e, t)
		case "--":
			p.next()
			e = p.incDec(ast.EPostDec, e, t)
		default:
			return e
		}
	}
}

func (p *parser) member(e *ast.Expr, at lex.Token) *ast.Expr {
	nt := p.next()
	if nt.Kind != lex.Ident {
		p.fail(nt, "expected member name")
	}
	if !e.Type.IsRecord() {
		p.fail(nt, "request for member '%s' in something not a structure or union", nt.Text)
	}
	f, off := e.Type.FindField(nt.Text)
	if f == nil {
		p.fail(nt, "no member named '%s'", nt.Text)
	}
	return &ast.Expr{Op: ast.EMember, Type: f.Type, L: e, Val: off, BitWidth: f.BitWidth, BitOff: f.BitOff, Line: nt.Line}
}

func (p *parser) call(callee *ast.Expr, at lex.Token) *ast.Expr {
	var args []*ast.Expr
	if !p.isP(")") {
		for {
			args = append(args, p.assignExpr())
			if !p.accept(",") {
				break
			}
		}
	}
	p.expect(")")
	ce := p.rv(callee)
	if !ce.Type.IsPtr() || ce.Type.Elem.Kind != types.Func {
		p.fail(at, "called object is not a function")
	}
	ft := ce.Type.Elem
	if len(args) < len(ft.Params) {
		p.fail(at, "too few arguments to function")
	}
	if len(args) > len(ft.Params) && !ft.Variadic {
		p.fail(at, "too many arguments to function")
	}
	for i, a := range args {
		if i < len(ft.Params) {
			pt := ft.Params[i]
			if pt.IsRecord() {
				if a.Type.Kind != pt.Kind || a.Type.Size() != pt.Size() {
					p.fail(at, "incompatible argument type")
				}
				continue
			}
			args[i] = p.conv(a, pt)
		} else {
			args[i] = p.promoteArg(a)
		}
	}
	return &ast.Expr{Op: ast.ECall, Type: ft.Elem, L: ce, Args: args, Line: at.Line}
}
