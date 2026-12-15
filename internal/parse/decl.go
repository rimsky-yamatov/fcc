package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (p *parser) externalDecl() {
	if p.accept(";") {
		return
	}
	if p.isKw("__fcc_pack") {
		p.packPragma()
		return
	}
	if p.isKw("_Static_assert") {
		p.staticAssert()
		return
	}
	ds := p.declSpecs()
	if p.accept(";") {
		return
	}
	for {
		at := p.tok()
		name, typ := p.declarator(ds.typ)
		if name == "" {
			p.fail(at, "expected a declarator name")
		}
		switch {
		case ds.typedef:
			p.noVLA(typ, at)
			p.cur().syms[name] = &ast.Sym{Name: name, Kind: ast.SymTypedef, Type: typ}
		case typ.Kind == types.Func:
			if typ.KnR && p.isTypeStart() {
				typ = p.knrParams(typ)
			}
			if p.isP("{") {
				p.funcDef(name, typ, ds)
				return
			}
			p.declareFunc(name, typ, ds)
		default:
			p.globalVar(name, typ, ds, false)
		}
		if !p.accept(",") {
			break
		}
	}
	p.expect(";")
}

// declareFunc finds or creates the symbol for a function.
func (p *parser) declareFunc(name string, typ *types.Type, ds declSpec) *ast.Sym {
	file := p.scopes[0]
	s, ok := file.syms[name]
	if ok && s.Kind == ast.SymFunc {
		if len(s.Type.Params) == 0 && s.Type.Variadic && !typ.Variadic || len(typ.Params) > 0 && len(s.Type.Params) == 0 {
			s.Type = typ
		}
		if ds.dll != "" {
			s.Import = ds.dll
		}
	} else {
		s = &ast.Sym{Name: name, Kind: ast.SymFunc, Type: typ, Link: name, Static: ds.static, Import: ds.dll}
		if ds.static {
			s.Link = p.mangle(name)
		}
		file.syms[name] = s
	}
	if !p.atFileScope() {
		p.cur().syms[name] = s
	}
	return s
}

// globalVar declares (and possibly defines) a variable with static storage.
// local is true for block-scope statics.
func (p *parser) globalVar(name string, typ *types.Type, ds declSpec, local bool) *ast.Sym {
	var s *ast.Sym
	if !local {
		if old, ok := p.scopes[0].syms[name]; ok && old.Kind == ast.SymGlobal {
			s = old
			if s.Type.Kind == types.Array && s.Type.Len < 0 && typ.Kind == types.Array {
				s.Type = typ
			}
		}
	}
	if s == nil {
		s = &ast.Sym{Name: name, Kind: ast.SymGlobal, Type: typ, Link: name, Static: ds.static || local}
		if s.Static {
			s.Link = p.mangle(name)
		}
		if local {
			p.cur().syms[name] = s
		} else {
			p.scopes[0].syms[name] = s
		}
	}
	hasInit := p.isP("=")
	if hasInit {
		p.next()
		var in *ast.Init
		in, s.Type = p.parseInit(s.Type)
		s.Init = in
	}
	if (!ds.extern || hasInit) && !s.Defined {
		if s.Type.IsRecord() && !s.Type.Complete {
			p.fail(p.tok(), "variable '%s' has incomplete type", name)
		}
		s.Defined = true
		p.unit.Globals = append(p.unit.Globals, s)
	}
	return s
}

func (p *parser) funcDef(name string, typ *types.Type, ds declSpec) {
	at := p.tok()
	sym := p.declareFunc(name, typ, ds)
	sym.Type = typ
	if sym.Defined {
		p.fail(at, "redefinition of '%s'", name)
	}
	sym.Defined = true
	fn := &ast.Func{Sym: sym}
	p.fn = &funcCtx{fn: fn, ret: typ.Elem}
	p.push()
	var off int64
	if typ.Elem.IsRecord() {
		fn.HasHiddenRet = true
		off = 8
	}
	for i, pt := range typ.Params {
		pname := ""
		if i < len(typ.ParamNames) {
			pname = typ.ParamNames[i]
		}
		ps := &ast.Sym{Name: pname, Kind: ast.SymParam, Type: pt, ParamOff: off}
		off += 8
		if pt.IsRecord() {
			off = off - 8 + types.AlignUp(pt.Size(), 8)
		}
		fn.Params = append(fn.Params, ps)
		if pname != "" {
			p.cur().syms[pname] = ps
		}
	}
	fn.Body = p.blockBody()
	p.pop()
	p.fn = nil
	p.unit.Funcs = append(p.unit.Funcs, fn)
}

// localDecl parses a block-scope declaration.
func (p *parser) localDecl() []*ast.Stmt {
	var out []*ast.Stmt
	ds := p.declSpecs()
	if p.accept(";") {
		return nil
	}
	for {
		at := p.tok()
		name, typ := p.declarator(ds.typ)
		if name == "" {
			p.fail(at, "expected a declarator name")
		}
		switch {
		case ds.typedef:
			p.noVLA(typ, at)
			p.cur().syms[name] = &ast.Sym{Name: name, Kind: ast.SymTypedef, Type: typ}
		case typ.Kind == types.Func:
			p.declareFunc(name, typ, ds)
		case ds.static:
			p.noVLA(typ, at)
			p.globalVar(name, typ, ds, true)
		case ds.extern:
			if old, ok := p.scopes[0].syms[name]; ok && old.Kind == ast.SymGlobal {
				p.cur().syms[name] = old
			} else {
				s := p.globalVar(name, typ, ds, false)
				p.cur().syms[name] = s
			}
		default:
			out = append(out, p.localVar(name, typ, at.Line))
		}
		if !p.accept(",") {
			break
		}
	}
	p.expect(";")
	return out
}

func (p *parser) localVar(name string, typ *types.Type, line int) *ast.Stmt {
	if typ.Kind == types.Array && typ.Len == types.DynLen {
		return p.vlaVar(name, typ, line)
	}
	p.noVLA(typ, p.tok())
	s := &ast.Sym{Name: name, Kind: ast.SymLocal, Type: typ}
	p.cur().syms[name] = s
	st := &ast.Stmt{Kind: ast.SDecl, Sym: s, Line: line}
	if p.accept("=") {
		st.Init, s.Type = p.parseInit(typ)
	}
	if s.Type.Kind == types.Array && s.Type.Len < 0 {
		p.fail(p.tok(), "array size missing in declaration of '%s'", name)
	}
	if s.Type.IsRecord() && !s.Type.Complete {
		p.fail(p.tok(), "variable '%s' has incomplete type", name)
	}
	if s.Type.Kind == types.Void {
		p.fail(p.tok(), "variable '%s' declared void", name)
	}
	return st
}

// vlaVar declares a variable length array. Its storage is allocated on the
// stack when the declaration executes and lives until the function returns.
func (p *parser) vlaVar(name string, typ *types.Type, line int) *ast.Stmt {
	if p.isP("=") {
		p.fail(p.tok(), "variable length arrays cannot be initialised")
	}
	if typ.Elem.Kind == types.Array && typ.Elem.Len == types.DynLen {
		p.fail(p.tok(), "only the outermost dimension may vary")
	}
	s := &ast.Sym{Name: name, Kind: ast.SymLocal, Type: typ}
	s.VLAPtr = &ast.Sym{Name: name + ".vla", Kind: ast.SymLocal, Type: types.PtrTo(types.CharT)}
	s.VLALen = &ast.Sym{Name: name + ".len", Kind: ast.SymLocal, Type: types.LongT}
	p.cur().syms[name] = s
	n := p.vlaLen
	p.vlaLen = nil
	return &ast.Stmt{Kind: ast.SDecl, Sym: s, E: n, Line: line}
}

// packPragma handles the pseudo-call the preprocessor emits for #pragma pack.
func (p *parser) packPragma() {
	p.next()
	p.expect("(")
	if p.isP(")") {
		p.pack = 0
	}
	for !p.isP(")") {
		t := p.next()
		switch {
		case t.Kind == lex.Ident && t.Text == "push":
			p.packStack = append(p.packStack, p.pack)
		case t.Kind == lex.Ident && t.Text == "pop":
			if n := len(p.packStack); n > 0 {
				p.pack = p.packStack[n-1]
				p.packStack = p.packStack[:n-1]
			}
		case t.Kind == lex.Number:
			e := p.numberConst(t)
			p.pack = e.Val
		case t.Is(","):
		default:
			p.fail(t, "invalid #pragma pack")
		}
	}
	p.expect(")")
	p.accept(";")
	if p.tok().Is(")") {
		p.next()
	}
}

// knrParams reads the parameter declarations of a K&R style definition and
// returns the equivalent prototype.
func (p *parser) knrParams(ft *types.Type) *types.Type {
	declared := map[string]*types.Type{}
	for p.isTypeStart() {
		ds := p.declSpecs()
		for {
			at := p.tok()
			name, t := p.declarator(ds.typ)
			if name == "" {
				p.fail(at, "expected a parameter name")
			}
			switch t.Kind {
			case types.Array:
				t = types.PtrTo(t.Elem)
			case types.Func:
				t = types.PtrTo(t)
			}
			declared[name] = t
			if !p.accept(",") {
				break
			}
		}
		p.expect(";")
	}
	params := make([]*types.Type, len(ft.ParamNames))
	for i, n := range ft.ParamNames {
		t, ok := declared[n]
		if !ok {
			t = types.IntT
		}
		if t.IsInteger() && t.Kind < types.Int {
			t = types.IntT // default argument promotions apply to K&R parameters
		} else if t.Kind == types.Float {
			t = types.DoubleT
		}
		params[i] = t
	}
	nt := types.FuncOf(ft.Elem, params, false)
	nt.ParamNames = ft.ParamNames
	return nt
}
