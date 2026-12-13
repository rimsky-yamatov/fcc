package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// recordSpec parses a struct or union specifier.
func (p *parser) recordSpec() *types.Type {
	kw := p.next()
	kind := types.Struct
	if kw.Text == "union" {
		kind = types.Union
	}
	packed := false
	for p.isKw("__attribute__") {
		packed = p.skipAttribute() || packed
	}
	var tag string
	if p.tok().Kind == lex.Ident {
		tag = p.next().Text
	}
	if !p.isP("{") {
		if tag == "" {
			p.fail(p.tok(), "expected tag or '{' after %s", kw.Text)
		}
		if t := p.lookupTag(tag); t != nil && t.Kind == kind {
			return t
		}
		t := &types.Type{Kind: kind, Tag: tag}
		p.cur().tags[tag] = t
		return t
	}
	var t *types.Type
	if tag != "" {
		if old, ok := p.cur().tags[tag]; ok && old.Kind == kind && !old.Complete {
			t = old
		}
	}
	if t == nil {
		t = &types.Type{Kind: kind, Tag: tag}
		if tag != "" {
			p.cur().tags[tag] = t
		}
	}
	p.expect("{")
	var fields []*types.Field
	for !p.isP("}") {
		if p.tok().Kind == lex.EOF {
			p.fail(p.tok(), "unterminated %s definition", kw.Text)
		}
		ds := p.declSpecs()
		if p.accept(";") {
			if ds.typ.IsRecord() {
				fields = append(fields, &types.Field{Type: ds.typ})
			}
			continue
		}
		for {
			name, ft := p.declarator(ds.typ)
			if p.isP(":") {
				p.next()
				at := p.tok()
				w, ok := ast.EvalInt(p.condExpr())
				if !ok || w < 0 || !ft.IsInteger() || w > ft.Size()*8 || (w == 0 && name != "") {
					p.fail(at, "invalid bit-field")
				}
				fields = append(fields, &types.Field{Name: name, Type: ft, IsBit: true, BitWidth: int(w)})
				if !p.accept(",") {
					break
				}
				continue
			}
			p.noVLA(ft, p.tok())
			if ft.Kind == types.Func {
				p.fail(p.tok(), "field '%s' declared as a function", name)
			}
			if ft.IsRecord() && !ft.Complete {
				p.fail(p.tok(), "field '%s' has incomplete type", name)
			}
			fields = append(fields, &types.Field{Name: name, Type: ft})
			if !p.accept(",") {
				break
			}
		}
		p.expect(";")
	}
	p.expect("}")
	for p.isKw("__attribute__") {
		packed = p.skipAttribute() || packed
	}
	t.Pack = p.pack
	if packed {
		t.Pack = 1
	}
	t.Fields = fields
	t.Layout()
	return t
}
