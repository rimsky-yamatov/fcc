package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// declarator parses a (possibly abstract) declarator applied to base. It
// returns the declared name, which is empty for abstract declarators, and the
// resulting type.
func (p *parser) declarator(base *types.Type) (string, *types.Type) {
	for p.isP("*") {
		p.next()
		for p.tok().Kind == lex.Ident && qualifierKeywords[p.tok().Text] {
			p.next()
		}
		base = types.PtrTo(base)
	}
	var name string
	inner := -1
	switch {
	case p.isP("(") && p.nestedDeclaratorAhead():
		p.next()
		inner = p.pos
		p.skipParens()
	case p.tok().Kind == lex.Ident && !typeKeywords[p.tok().Text] && !qualifierKeywords[p.tok().Text] && !storageKeywords[p.tok().Text]:
		name = p.next().Text
	}
	for p.isKw("__attribute__") {
		p.skipAttribute()
	}
	base = p.declaratorSuffix(base)
	if inner >= 0 {
		save := p.pos
		p.pos = inner
		name, base = p.declarator(base)
		p.expect(")")
		p.pos = save
	}
	return name, base
}

// nestedDeclaratorAhead decides whether '(' opens a parenthesised declarator
// rather than a parameter list.
func (p *parser) nestedDeclaratorAhead() bool {
	n := p.peek(1)
	if n.Is("*") || n.Is("(") || n.Is("^") {
		return true
	}
	if n.Kind == lex.Ident && !p.isTypeStartAt(1) {
		return true
	}
	return false
}

// skipParens advances past the tokens up to and including the ')' that
// matches an already consumed '('.
func (p *parser) skipParens() {
	depth := 1
	for depth > 0 {
		t := p.next()
		switch {
		case t.Is("("):
			depth++
		case t.Is(")"):
			depth--
		case t.Kind == lex.EOF:
			p.fail(t, "unbalanced parentheses in declarator")
		}
	}
}

func (p *parser) declaratorSuffix(base *types.Type) *types.Type {
	if p.isP("(") {
		p.next()
		params, names, variadic, knr := p.paramList()
		ret := base
		if ret.Kind == types.Func || ret.Kind == types.Array {
			p.fail(p.tok(), "function cannot return a function or an array")
		}
		ft := types.FuncOf(ret, params, variadic)
		ft.ParamNames = names
		ft.KnR = knr
		return ft
	}
	var dims []int64
	for p.isP("[") {
		p.next()
		n := int64(-1)
		if !p.isP("]") {
			e := p.condExpr()
			v, ok := ast.EvalInt(e)
			switch {
			case ok && v >= 0:
				n = v
			case !ok && p.fn != nil && len(dims) == 0:
				p.vlaLen = p.conv(e, types.LongT)
				n = types.DynLen
			default:
				p.fail(p.tok(), "array size is not a non-negative integer constant (only the outermost dimension of a local array may vary)")
			}
		}
		p.expect("]")
		dims = append(dims, n)
	}
	for i := len(dims) - 1; i >= 0; i-- {
		if base.Kind == types.Void || base.Kind == types.Func {
			p.fail(p.tok(), "array of invalid element type")
		}
		base = types.ArrayOf(base, dims[i])
	}
	return base
}

// paramList parses a function parameter list after the opening parenthesis.
func (p *parser) paramList() ([]*types.Type, []string, bool, bool) {
	if p.accept(")") {
		return nil, nil, true, false // unprototyped
	}
	if p.isKw("void") && p.peek(1).Is(")") {
		p.next()
		p.next()
		return nil, nil, false, false
	}
	if t := p.tok(); t.Kind == lex.Ident && !p.isTypeStart() && (p.peek(1).Is(",") || p.peek(1).Is(")")) {
		// K&R identifier list: the types follow the declarator
		var params []*types.Type
		var names []string
		for {
			nt := p.next()
			if nt.Kind != lex.Ident {
				p.fail(nt, "expected parameter name")
			}
			params = append(params, types.IntT)
			names = append(names, nt.Text)
			if !p.accept(",") {
				break
			}
		}
		p.expect(")")
		return params, names, false, true
	}
	var params []*types.Type
	var names []string
	variadic := false
	for {
		if p.accept("...") {
			variadic = true
			break
		}
		ds := p.declSpecs()
		name, t := p.declarator(ds.typ)
		switch t.Kind {
		case types.Array:
			t = types.PtrTo(t.Elem)
		case types.Func:
			t = types.PtrTo(t)
		}
		params = append(params, t)
		names = append(names, name)
		if !p.accept(",") {
			break
		}
	}
	p.expect(")")
	return params, names, variadic, false
}

// noVLA rejects variable length array types where they are unsupported.
func (p *parser) noVLA(t *types.Type, at lex.Token) {
	for t != nil {
		if t.Kind == types.Array && t.Len == types.DynLen {
			p.fail(at, "variable length arrays are only supported as local variables")
		}
		if t.Kind != types.Array && t.Kind != types.Ptr {
			return
		}
		t = t.Elem
	}
}
