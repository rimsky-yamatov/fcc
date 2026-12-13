package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (p *parser) primary() *ast.Expr {
	t := p.tok()
	switch t.Kind {
	case lex.Number:
		p.next()
		return p.numberConst(t)
	case lex.Char:
		p.next()
		return p.num(t.Val, types.IntT)
	case lex.String:
		var buf []byte
		for p.tok().Kind == lex.String {
			buf = append(buf, p.next().Str...)
		}
		return &ast.Expr{Op: ast.EStr, Type: types.ArrayOf(types.CharT, int64(len(buf))+1), Str: buf, Line: t.Line}
	case lex.Ident:
		return p.identExpr()
	case lex.Punct:
		if t.Text == "(" && p.peek(1).Is("{") && p.fn != nil {
			return p.stmtExpr()
		}
		if t.Text == "(" {
			p.next()
			e := p.expr()
			p.expect(")")
			return e
		}
	}
	p.fail(t, "expected expression before '%s'", describe(t))
	return nil
}

func (p *parser) identExpr() *ast.Expr {
	t := p.next()
	if e := p.builtinCall(t); e != nil {
		return e
	}
	s := p.lookup(t.Text)
	if s == nil && p.fn != nil && (t.Text == "__func__" || t.Text == "__FUNCTION__") {
		name := p.fn.fn.Sym.Name
		return &ast.Expr{Op: ast.EStr, Type: types.ArrayOf(types.CharT, int64(len(name))+1), Str: []byte(name), Line: t.Line}
	}
	if s == nil {
		p.fail(t, "'%s' undeclared", t.Text)
	}
	switch s.Kind {
	case ast.SymEnumConst:
		return p.num(s.EnumVal, types.IntT)
	case ast.SymTypedef:
		p.fail(t, "unexpected type name '%s'", t.Text)
	}
	return &ast.Expr{Op: ast.ESym, Type: s.Type, Sym: s, Line: t.Line}
}

func (p *parser) compoundLiteral(t *types.Type, at lex.Token) *ast.Expr {
	init, t := p.parseInit(t)
	sym := &ast.Sym{Name: "(compound)", Kind: ast.SymLocal, Type: t, Init: init}
	if p.fn == nil {
		sym.Kind = ast.SymGlobal
		sym.Static, sym.Defined = true, true
		sym.Link = p.mangle(".compound")
		p.unit.Globals = append(p.unit.Globals, sym)
	}
	return &ast.Expr{Op: ast.ECompound, Type: t, Sym: sym, Line: at.Line}
}

// stmtExpr parses the GNU statement expression ({ ... }).
func (p *parser) stmtExpr() *ast.Expr {
	at := p.next()
	body := p.block()
	p.expect(")")
	typ := types.VoidT
	if n := len(body.List); n > 0 && body.List[n-1].Kind == ast.SExpr {
		typ = p.rv(body.List[n-1].E).Type
	}
	return &ast.Expr{Op: ast.EStmt, Type: typ, Body: body, Line: at.Line}
}
