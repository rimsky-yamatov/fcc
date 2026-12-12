package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func isCharArray(t *types.Type) bool {
	return t.Kind == types.Array && t.Elem.Kind == types.Char
}

// parseInit parses an initialiser for an object of type t. The returned type
// differs from t only when an array of unknown length was completed.
func (p *parser) parseInit(t *types.Type) (*ast.Init, *types.Type) {
	if p.isP("{") {
		p.next()
		in, nt := p.initList(t, true)
		p.accept(",")
		p.expect("}")
		return in, nt
	}
	if isCharArray(t) && p.tok().Kind == lex.String {
		return p.stringInit(t)
	}
	at := p.tok()
	e := p.assignExpr()
	if t.IsRecord() {
		if e.Type.Kind != t.Kind || e.Type.Size() != t.Size() {
			p.fail(at, "incompatible types in initialisation")
		}
		return &ast.Init{Type: t, Expr: e}, t
	}
	if t.Kind == types.Array {
		p.fail(at, "array must be initialised with a brace-enclosed list")
	}
	return &ast.Init{Type: t, Expr: p.conv(e, t)}, t
}

func (p *parser) stringInit(t *types.Type) (*ast.Init, *types.Type) {
	at := p.tok()
	var buf []byte
	for p.tok().Kind == lex.String {
		buf = append(buf, p.next().Str...)
	}
	n := int64(len(buf))
	if t.Len < 0 {
		t = types.ArrayOf(t.Elem, n+1)
	} else if n > t.Len {
		p.fail(at, "initialiser-string for array of chars is too long")
	}
	e := &ast.Expr{Op: ast.EStr, Type: types.ArrayOf(types.CharT, n+1), Str: buf, Line: at.Line}
	return &ast.Init{Type: t, Expr: e}, t
}

// initList parses the contents of a brace list for t. When braced is false
// the list is an elided sub-aggregate that ends as soon as t is full.
func (p *parser) initList(t *types.Type, braced bool) (*ast.Init, *types.Type) {
	switch t.Kind {
	case types.Array:
		return p.arrayInit(t, braced)
	case types.Struct, types.Union:
		return p.recordInit(t, braced)
	}
	at := p.tok()
	if p.isP("}") {
		p.fail(at, "empty scalar initialiser")
	}
	e := p.assignExpr()
	return &ast.Init{Type: t, Expr: p.conv(e, t)}, t
}

func (p *parser) arrayInit(t *types.Type, braced bool) (*ast.Init, *types.Type) {
	if braced && isCharArray(t) && p.tok().Kind == lex.String {
		return p.stringInit(t)
	}
	n := t.Len
	var elems []*ast.Init
	idx, top := 0, 0
	for {
		if p.isP("}") {
			break
		}
		if !braced && n >= 0 && int64(idx) >= n {
			break
		}
		if braced && p.isP("[") {
			p.next()
			v, ok := ast.EvalInt(p.condExpr())
			if !ok || v < 0 {
				p.fail(p.tok(), "array designator is not a constant")
			}
			p.expect("]")
			p.expect("=")
			idx = int(v)
		}
		if n >= 0 && int64(idx) >= n {
			p.fail(p.tok(), "excess elements in array initialiser")
		}
		for len(elems) <= idx {
			elems = append(elems, nil)
		}
		elems[idx] = p.initEntry(t.Elem)
		idx++
		if idx > top {
			top = idx
		}
		if !braced && n >= 0 && int64(idx) >= n {
			break
		}
		if !p.accept(",") {
			break
		}
	}
	if n < 0 {
		t = types.ArrayOf(t.Elem, int64(top))
	}
	return &ast.Init{Type: t, Elems: elems}, t
}

func (p *parser) recordInit(t *types.Type, braced bool) (*ast.Init, *types.Type) {
	in := &ast.Init{Type: t, Elems: make([]*ast.Init, len(t.Fields))}
	idx := 0
	for {
		if p.isP("}") {
			break
		}
		for idx < len(t.Fields) && t.Fields[idx].IsBit && t.Fields[idx].Name == "" {
			idx++
		}
		if !braced && idx >= len(t.Fields) {
			break
		}
		if braced && p.isP(".") {
			p.next()
			nt := p.next()
			found := -1
			for i, f := range t.Fields {
				if f.Name == nt.Text {
					found = i
				}
			}
			if found < 0 {
				p.fail(nt, "unknown field '%s' in initialiser", nt.Text)
			}
			idx = found
			p.expect("=")
		}
		for idx < len(t.Fields) && t.Fields[idx].IsBit && t.Fields[idx].Name == "" {
			idx++
		}
		if idx >= len(t.Fields) {
			p.fail(p.tok(), "excess elements in initialiser")
		}
		in.Elems[idx] = p.initEntry(t.Fields[idx].Type)
		in.UIdx = idx
		idx++
		if t.Kind == types.Union && !braced {
			break
		}
		if !braced && idx >= len(t.Fields) {
			break
		}
		if !p.accept(",") {
			break
		}
		if t.Kind == types.Union && braced && p.isP("}") {
			break
		}
	}
	return in, t
}

func (p *parser) initEntry(et *types.Type) *ast.Init {
	if p.isP("{") {
		p.next()
		in, _ := p.initList(et, true)
		p.accept(",")
		p.expect("}")
		return in
	}
	if isCharArray(et) && p.tok().Kind == lex.String {
		in, _ := p.stringInit(et)
		return in
	}
	if et.IsAggregate() {
		if et.IsRecord() && p.isP("(") && p.isTypeStartAt(1) {
			in, _ := p.parseInit(et)
			return in
		}
		in, _ := p.initList(et, false)
		return in
	}
	at := p.tok()
	e := p.assignExpr()
	_ = at
	return &ast.Init{Type: et, Expr: p.conv(e, et)}
}
