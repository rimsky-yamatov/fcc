package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

type declSpec struct {
	typ     *types.Type
	typedef bool
	static  bool
	extern  bool
	dll     string
}

// declSpecs parses declaration specifiers.
func (p *parser) declSpecs() declSpec {
	var ds declSpec
	var base *types.Type
	var isChar, isBool, isVoid, sawInt, signed, unsigned, any bool
	nlong, nshort := 0, 0
loop:
	for {
		t := p.tok()
		if t.Kind != lex.Ident {
			break
		}
		switch t.Text {
		case "typedef":
			ds.typedef = true
		case "extern":
			ds.extern = true
		case "static":
			ds.static = true
		case "void":
			isVoid, any = true, true
		case "char":
			isChar, any = true, true
		case "short":
			nshort++
			any = true
		case "long":
			nlong++
			any = true
		case "int":
			sawInt, any = true, true
		case "signed":
			signed, any = true, true
		case "unsigned":
			unsigned, any = true, true
		case "_Bool":
			isBool, any = true, true
		case "struct", "union":
			base, any = p.recordSpec(), true
			continue
		case "enum":
			base, any = p.enumSpec(), true
			continue
		case "__attribute__":
			p.skipAttribute()
			continue
		case "__import_dll":
			p.next()
			p.expect("(")
			s := p.next()
			if s.Kind != lex.String {
				p.fail(s, "expected DLL name string")
			}
			ds.dll = string(s.Str)
			p.expect(")")
			continue
		default:
			if qualifierKeywords[t.Text] {
				break
			}
			if !any && base == nil && p.isTypedefName(t.Text) {
				base, any = p.lookup(t.Text).Type, true
				break
			}
			break loop
		}
		p.next()
	}
	switch {
	case base != nil:
		ds.typ = base
	case isVoid:
		ds.typ = types.VoidT
	case isBool:
		ds.typ = types.BoolT
	case isChar:
		ds.typ = types.CharT
		if unsigned {
			ds.typ = types.UCharT
		}
	case nshort > 0:
		ds.typ = types.ShortT
		if unsigned {
			ds.typ = types.UShortT
		}
	case nlong > 0:
		ds.typ = types.LongT
		if unsigned {
			ds.typ = types.ULongT
		}
	case unsigned:
		ds.typ = types.UIntT
	case signed || sawInt:
		ds.typ = types.IntT
	default:
		if !any && (ds.typedef || ds.static || ds.extern) {
			p.fail(p.tok(), "expected a type specifier")
		}
		if !any {
			p.fail(p.tok(), "expected declaration specifiers before '%s'", describe(p.tok()))
		}
	}
	return ds
}

// typeName parses a type-name as used by casts and sizeof.
func (p *parser) typeName() *types.Type {
	ds := p.declSpecs()
	_, t := p.declarator(ds.typ)
	return t
}

var _ = ast.SymTypedef
