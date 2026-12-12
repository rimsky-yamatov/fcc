package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// enumSpec parses an enum specifier. Enumerations are plain int.
func (p *parser) enumSpec() *types.Type {
	p.next()
	if p.tok().Kind == lex.Ident && !p.isP("{") {
		tag := p.next().Text
		if !p.isP("{") {
			return types.IntT
		}
		p.cur().tags[tag] = types.IntT
	}
	p.expect("{")
	var val int64
	for !p.isP("}") {
		nt := p.next()
		if nt.Kind != lex.Ident {
			p.fail(nt, "expected enumerator name")
		}
		if p.accept("=") {
			e := p.condExpr()
			v, ok := ast.EvalInt(e)
			if !ok {
				p.fail(nt, "enumerator value for '%s' is not an integer constant", nt.Text)
			}
			val = v
		}
		p.cur().syms[nt.Text] = &ast.Sym{Name: nt.Text, Kind: ast.SymEnumConst, Type: types.IntT, EnumVal: val}
		val++
		if !p.accept(",") {
			break
		}
	}
	p.expect("}")
	return types.IntT
}
