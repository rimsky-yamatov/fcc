package parse

import (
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
	var isChar, isBool, isVoid, isFloat, isDouble, sawInt, signed, unsigned, seen bool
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
			isVoid, seen = true, true
		case "char":
			isChar, seen = true, true
		case "short":
			nshort++
			seen = true
		case "long":
			nlong++
			seen = true
		case "int":
			sawInt, seen = true, true
		case "signed":
			signed, seen = true, true
		case "unsigned":
			unsigned, seen = true, true
		case "float":
			isFloat, seen = true, true
		case "double":
			isDouble, seen = true, true
		case "_Bool":
			isBool, seen = true, true
		case "struct", "union":
			base, seen = p.recordSpec(), true
			continue
		case "enum":
			base, seen = p.enumSpec(), true
			continue
		case "typeof", "__typeof__", "__typeof":
			p.next()
			p.expect("(")
			if p.isTypeStart() {
				base = p.typeName()
			} else {
				base = p.expr().Type
			}
			p.expect(")")
			seen = true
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
			if !seen && base == nil && p.isTypedefName(t.Text) {
				base, seen = p.lookup(t.Text).Type, true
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
	case isFloat:
		ds.typ = types.FloatT
	case isDouble:
		ds.typ = types.DoubleT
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
		if !seen && (ds.typedef || ds.static || ds.extern) {
			p.fail(p.tok(), "expected a type specifier")
		}
		if !seen {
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
