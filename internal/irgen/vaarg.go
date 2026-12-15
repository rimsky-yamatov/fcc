package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// vaListObj returns the address of the va_list object designated by e. On
// System V it is a one-element array of a 24-byte structure (or a pointer to
// it when passed to a function); on Windows it is a plain char *.
func (f *fgen) vaListObj(e *ast.Expr) ir.Val {
	if f.g.opt.OS == "windows" || e.Type.Kind == types.Array {
		return f.addr(e)
	}
	return f.expr(e)
}

func (f *fgen) vaStart(e *ast.Expr) ir.Val {
	f.emit(ir.Instr{Op: ir.OpVaStart, A: f.vaListObj(e.L)})
	return ir.I(0)
}

func (f *fgen) vaCopy(e *ast.Expr) ir.Val {
	if f.g.opt.OS == "windows" {
		v := f.expr(e.Args[1])
		f.store(f.addr(e.Args[0]), v, types.PtrTo(types.CharT))
		return ir.I(0)
	}
	f.copyMem(f.vaListObj(e.Args[0]), f.vaListObj(e.Args[1]), 24)
	return ir.I(0)
}

func (f *fgen) vaArg(e *ast.Expr) ir.Val {
	ap := f.vaListObj(e.L)
	t := e.Type
	if f.g.opt.OS == "windows" {
		pt := types.PtrTo(types.CharT)
		p := f.load(ap, pt)
		f.store(ap, f.addOff(p, 8), pt)
		if t.IsRecord() && t.Size() != 1 && t.Size() != 2 && t.Size() != 4 && t.Size() != 8 {
			p = f.load(p, pt)
		}
		return f.load(p, t)
	}
	return f.load(f.vaArgSysV(ap, t), t)
}

// vaArgSysV returns the address of the next variadic argument of type t.
func (f *fgen) vaArgSysV(ap ir.Val, t *types.Type) ir.Val {
	var field, step, nregs, limit int64
	inRegs := true
	switch {
	case t.IsFloat():
		field, step, nregs, limit = 4, 16, 1, 176
	case t.IsRecord():
		c := classify(t)
		switch {
		case c.Cls[0] == ir.ClassMem:
			inRegs = false
		case c.Cls[0] == ir.ClassSSE && c.Size <= 8:
			field, step, nregs, limit = 4, 16, 1, 176
		case c.Cls[0] == ir.ClassInt && (c.Cls[1] == ir.ClassInt || c.Cls[1] == ir.ClassNone):
			field, step, limit = 0, 8, 48
			nregs = (c.Size + 7) / 8
		default:
			f.g.fail(0, "va_arg of this aggregate type is not supported")
		}
	default:
		field, step, nregs, limit = 0, 8, 1, 48
	}
	slot := types.AlignUp(t.Size(), 8)
	if slot < 8 {
		slot = 8
	}
	res := f.reg()
	end, ov := f.label(), f.label()
	if inRegs {
		cur := f.load(f.addOff(ap, field), types.UIntT)
		fits := f.bin(ir.OpULe, cur, ir.I(limit-step*nregs))
		f.jz(fits, ov)
		base := f.load(f.addOff(ap, 16), types.PtrTo(types.CharT))
		f.mov(res, f.bin(ir.OpAdd, base, cur))
		f.store(f.addOff(ap, field), f.bin(ir.OpAdd, cur, ir.I(step*nregs)), types.UIntT)
		f.jmp(end)
	}
	f.place(ov)
	p := f.load(f.addOff(ap, 8), types.PtrTo(types.CharT))
	f.mov(res, p)
	f.store(f.addOff(ap, 8), f.bin(ir.OpAdd, p, ir.I(slot)), types.PtrTo(types.CharT))
	f.place(end)
	return ir.R(res)
}
