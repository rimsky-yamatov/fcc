// Package parse turns preprocessed tokens into a typed syntax tree.
package parse

import (
	"fmt"

	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// Options configures a parse.
type Options struct {
	// ID distinguishes translation units when mangling internal symbols.
	ID int
}

type scope struct {
	syms map[string]*ast.Sym
	tags map[string]*types.Type
}

type funcCtx struct {
	fn       *ast.Func
	ret      *types.Type
	switches []*ast.Stmt
	statics  int
}

type parser struct {
	toks   []lex.Token
	pos    int
	unit   *ast.Unit
	scopes []*scope
	fn     *funcCtx
	id     int
	nlocal int
	// vlaLen is the length expression of a variable length array that
	// the declarator being parsed introduced.
	vlaLen *ast.Expr
	// pack is the current #pragma pack value and packStack its saved values.
	pack      int64
	packStack []int64
}

// Parse builds the syntax tree for the tokens of one translation unit.
func Parse(name string, toks []lex.Token, opt Options) (u *ast.Unit, err error) {
	p := &parser{toks: toks, unit: &ast.Unit{Name: name}, id: opt.ID}
	defer func() {
		if r := recover(); r != nil {
			if le, ok := r.(*lex.Error); ok {
				u, err = nil, le
				return
			}
			panic(r)
		}
	}()
	p.push()
	for p.tok().Kind != lex.EOF {
		p.externalDecl()
	}
	return p.unit, nil
}

func (p *parser) fail(t lex.Token, format string, args ...any) {
	panic(&lex.Error{File: t.File, Line: t.Line, Msg: fmt.Sprintf(format, args...)})
}

func (p *parser) tok() lex.Token { return p.toks[p.pos] }

func (p *parser) peek(n int) lex.Token {
	if p.pos+n >= len(p.toks) {
		return p.toks[len(p.toks)-1]
	}
	return p.toks[p.pos+n]
}

func (p *parser) next() lex.Token {
	t := p.toks[p.pos]
	if t.Kind != lex.EOF {
		p.pos++
	}
	return t
}

func (p *parser) isP(s string) bool { return p.tok().Is(s) }

func (p *parser) isKw(s string) bool {
	t := p.tok()
	return t.Kind == lex.Ident && t.Text == s
}

func (p *parser) accept(s string) bool {
	if p.isP(s) {
		p.pos++
		return true
	}
	return false
}

func (p *parser) acceptKw(s string) bool {
	if p.isKw(s) {
		p.pos++
		return true
	}
	return false
}

func (p *parser) expect(s string) lex.Token {
	t := p.tok()
	if !t.Is(s) {
		p.fail(t, "expected '%s' before '%s'", s, describe(t))
	}
	p.pos++
	return t
}

func describe(t lex.Token) string {
	if t.Kind == lex.EOF {
		return "end of file"
	}
	return t.Text
}
