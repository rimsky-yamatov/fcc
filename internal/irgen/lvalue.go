package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// addr returns the address of the object designated by e.
func (f *fgen) addr(e *ast.Expr) ir.Val {
	switch e.Op {
	case ast.ESym:
		s := e.Sym
		switch s.Kind {
		case ast.SymLocal:
			if s.VLAPtr != nil {
				return f.load(f.slotAddr(s.VLAPtr.Slot, 0), types.LongT)
			}
			if s.Slot == 0 {
				f.g.fail(e.Line, "'%s' used before its declaration was generated", s.Name)
			}
			return f.slotAddr(s.Slot, 0)
		case ast.SymParam:
			d := f.reg()
			f.emit(ir.Instr{Op: ir.OpParam, Dst: d, A: ir.I(s.ParamOff)})
			return ir.R(d)
		}
		return f.globalAddr(s.Link, 0)
	case ast.EStr:
		return f.globalAddr(f.g.strGlobal(e.Str), 0)
	case ast.EDeref:
		return f.expr(e.L)
	case ast.EMember:
		return f.addOff(f.expr(e.L), e.Val)
	case ast.ECompound:
		return f.compound(e)
	}
	if e.Type.IsAggregate() {
		return f.expr(e)
	}
	f.g.fail(e.Line, "expression is not addressable")
	return ir.Val{}
}

func (f *fgen) compound(e *ast.Expr) ir.Val {
	s := e.Sym
	if s.Kind == ast.SymGlobal {
		return f.globalAddr(s.Link, 0)
	}
	if s.Slot == 0 {
		s.Slot = f.slot(s.Type.Size(), s.Type.Align())
	}
	a := f.slotAddr(s.Slot, 0)
	f.initLocal(a, s.Init, s.Type)
	return a
}
