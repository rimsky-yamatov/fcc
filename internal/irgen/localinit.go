package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// initLocal initialises the object of type t at addr.
func (f *fgen) initLocal(addr ir.Val, in *ast.Init, t *types.Type) {
	if in.Expr == nil || (t.Kind == types.Array && in.Expr.Op == ast.EStr) {
		f.zeroMem(addr, t.Size())
	}
	f.initObj(addr, in, t)
}

func (f *fgen) initObj(addr ir.Val, in *ast.Init, t *types.Type) {
	if in == nil {
		return
	}
	if in.Expr != nil {
		e := in.Expr
		switch {
		case t.Kind == types.Array && e.Op == ast.EStr:
			n := int64(len(e.Str)) + 1
			if n > t.Size() {
				n = t.Size()
			}
			f.copyMem(addr, f.globalAddr(f.g.strGlobal(e.Str), 0), n)
		case t.IsRecord():
			f.copyMem(addr, f.expr(e), t.Size())
		default:
			f.store(addr, f.expr(e), t)
		}
		return
	}
	switch t.Kind {
	case types.Array:
		es := t.Elem.Size()
		for i, el := range in.Elems {
			if el != nil {
				f.initObj(f.addOff(addr, int64(i)*es), el, t.Elem)
			}
		}
	case types.Struct, types.Union:
		for i, el := range in.Elems {
			if el == nil {
				continue
			}
			fl := t.Fields[i]
			if fl.IsBit && el.Expr != nil {
				f.storeBits(f.addOff(addr, fl.Off), fl.BitOff, fl.BitWidth, fl.Type, f.expr(el.Expr))
				continue
			}
			f.initObj(f.addOff(addr, fl.Off), el, fl.Type)
		}
	}
}
