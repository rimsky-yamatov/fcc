package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (p *parser) block() *ast.Stmt {
	p.push()
	s := p.blockBody()
	p.pop()
	return s
}

// blockBody parses '{' ... '}' in the current scope.
func (p *parser) blockBody() *ast.Stmt {
	open := p.expect("{")
	s := &ast.Stmt{Kind: ast.SBlock, Line: open.Line}
	for !p.isP("}") {
		if p.tok().Kind == lex.EOF {
			p.fail(p.tok(), "expected '}' at end of input")
		}
		s.List = append(s.List, p.stmt())
	}
	p.next()
	return s
}

func (p *parser) stmt() *ast.Stmt {
	t := p.tok()
	line := t.Line
	if t.Is("{") {
		return p.block()
	}
	if t.Is(";") {
		p.next()
		return &ast.Stmt{Kind: ast.SEmpty, Line: line}
	}
	if t.Kind == lex.Ident {
		if s := p.keywordStmt(t); s != nil {
			return s
		}
		if p.peek(1).Is(":") && !typeKeywords[t.Text] {
			p.next()
			p.next()
			return &ast.Stmt{Kind: ast.SLabel, Label: t.Text, Body: p.stmt(), Line: line}
		}
		if p.isTypeStart() {
			return p.declStmt()
		}
	}
	e := p.expr()
	p.expect(";")
	return &ast.Stmt{Kind: ast.SExpr, E: e, Line: line}
}

func (p *parser) declStmt() *ast.Stmt {
	line := p.tok().Line
	list := p.localDecl()
	return &ast.Stmt{Kind: ast.SBlock, List: list, Line: line}
}

func (p *parser) cond() *ast.Expr {
	p.expect("(")
	at := p.tok()
	e := p.scalar(p.expr(), at)
	p.expect(")")
	return e
}

func (p *parser) keywordStmt(t lex.Token) *ast.Stmt {
	line := t.Line
	switch t.Text {
	case "if":
		p.next()
		s := &ast.Stmt{Kind: ast.SIf, E: p.cond(), Line: line}
		s.Then = p.stmt()
		if p.acceptKw("else") {
			s.Else = p.stmt()
		}
		return s
	case "while":
		p.next()
		s := &ast.Stmt{Kind: ast.SWhile, E: p.cond(), Line: line}
		s.Body = p.stmt()
		return s
	case "do":
		p.next()
		s := &ast.Stmt{Kind: ast.SDo, Line: line}
		s.Body = p.stmt()
		if !p.acceptKw("while") {
			p.fail(p.tok(), "expected 'while' after do body")
		}
		s.E = p.cond()
		p.expect(";")
		return s
	case "for":
		return p.forStmt()
	case "return":
		p.next()
		s := &ast.Stmt{Kind: ast.SReturn, Line: line}
		if !p.isP(";") {
			e := p.expr()
			ret := p.fn.ret
			switch {
			case ret.Kind == types.Void:
				s.E = e
			case ret.IsRecord():
				if e.Type.Kind != ret.Kind || e.Type.Size() != ret.Size() {
					p.fail(t, "incompatible return type")
				}
				s.E = e
			default:
				s.E = p.conv(e, ret)
			}
		}
		p.expect(";")
		return s
	case "break", "continue":
		p.next()
		p.expect(";")
		k := ast.SBreak
		if t.Text == "continue" {
			k = ast.SContinue
		}
		return &ast.Stmt{Kind: k, Line: line}
	case "goto":
		p.next()
		l := p.next()
		p.expect(";")
		return &ast.Stmt{Kind: ast.SGoto, Label: l.Text, Line: line}
	case "switch":
		return p.switchStmt()
	case "case":
		p.next()
		v, ok := ast.EvalInt(p.condExpr())
		if !ok {
			p.fail(t, "case label does not reduce to an integer constant")
		}
		s := &ast.Stmt{Kind: ast.SCase, Val: v, Line: line}
		if p.accept("...") {
			hi, ok := ast.EvalInt(p.condExpr())
			if !ok || hi < v {
				p.fail(t, "invalid case range")
			}
			s.Hi, s.Range = hi, true
		}
		p.expect(":")
		sw := p.curSwitch(t)
		sw.Cases = append(sw.Cases, s)
		s.Body = p.stmt()
		return s
	case "default":
		p.next()
		p.expect(":")
		s := &ast.Stmt{Kind: ast.SDefault, Line: line}
		sw := p.curSwitch(t)
		sw.Default = s
		s.Body = p.stmt()
		return s
	case "_Static_assert":
		p.staticAssert()
		return &ast.Stmt{Kind: ast.SEmpty, Line: line}
	}
	return nil
}

func (p *parser) curSwitch(t lex.Token) *ast.Stmt {
	if len(p.fn.switches) == 0 {
		p.fail(t, "'%s' label not within a switch statement", t.Text)
	}
	return p.fn.switches[len(p.fn.switches)-1]
}

func (p *parser) forStmt() *ast.Stmt {
	line := p.next().Line
	p.expect("(")
	p.push()
	defer p.pop()
	s := &ast.Stmt{Kind: ast.SFor, Line: line}
	switch {
	case p.accept(";"):
	case p.isTypeStart():
		s.InitStmt = p.declStmt()
	default:
		e := p.expr()
		p.expect(";")
		s.InitStmt = &ast.Stmt{Kind: ast.SExpr, E: e, Line: line}
	}
	if !p.isP(";") {
		at := p.tok()
		s.E = p.scalar(p.expr(), at)
	}
	p.expect(";")
	if !p.isP(")") {
		s.Post = p.expr()
	}
	p.expect(")")
	s.Body = p.stmt()
	return s
}

func (p *parser) switchStmt() *ast.Stmt {
	t := p.next()
	p.expect("(")
	e := p.rv(p.expr())
	p.expect(")")
	if !e.Type.IsInteger() {
		p.fail(t, "switch quantity is not an integer")
	}
	s := &ast.Stmt{Kind: ast.SSwitch, E: p.conv(e, types.Promote(e.Type)), Line: t.Line}
	p.fn.switches = append(p.fn.switches, s)
	s.Body = p.stmt()
	p.fn.switches = p.fn.switches[:len(p.fn.switches)-1]
	return s
}

func (p *parser) staticAssert() {
	t := p.next()
	p.expect("(")
	v, ok := ast.EvalInt(p.condExpr())
	msg := ""
	if p.accept(",") && p.tok().Kind == lex.String {
		msg = string(p.next().Str)
	}
	p.expect(")")
	p.expect(";")
	if !ok {
		p.fail(t, "static assertion expression is not constant")
	}
	if v == 0 {
		p.fail(t, "static assertion failed: %s", msg)
	}
}
