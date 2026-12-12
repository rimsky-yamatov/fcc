package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (f *fgen) assign(e *ast.Expr) ir.Val {
	if e.Type.IsRecord() {
		src := f.expr(e.R)
		dst := f.addr(e.L)
		f.copyMem(dst, src, e.Type.Size())
		return dst
	}
	v := f.expr(e.R)
	a := f.addr(e.L)
	return f.storeField(e.L, a, v)
}

func (f *fgen) opAssign(e *ast.Expr) ir.Val {
	a := f.addr(e.L)
	r := f.expr(e.R)
	cur := f.loadField(e.L, a)
	cur = f.cast(cur, e.L.Type, e.CT)
	res := f.arith(e.BinOp, cur, r, e.CT)
	res = f.cast(res, e.CT, e.L.Type)
	return f.storeField(e.L, a, res)
}

func (f *fgen) incDec(e *ast.Expr) ir.Val {
	a := f.addr(e.L)
	old := f.loadField(e.L, a)
	op := ir.OpAdd
	if e.Op == ast.EPreDec || e.Op == ast.EPostDec {
		op = ir.OpSub
	}
	var nv ir.Val
	if e.Type.IsFloat() {
		one := int64(0x3FF0000000000000)
		if e.Type.Kind == types.Float {
			one = 0x3F800000
		}
		fop := ir.OpFAdd
		if op == ir.OpSub {
			fop = ir.OpFSub
		}
		d := f.reg()
		f.emit(ir.Instr{Op: fop, Dst: d, A: old, B: ir.I(one), Size: e.Type.Size()})
		nv = ir.R(d)
	} else {
		nv = f.norm(f.bin(op, old, ir.I(e.Val)), e.Type)
	}
	if e.Type.Kind == types.Bool {
		nv = f.bin(ir.OpNe, nv, ir.I(0))
	}
	stored := f.storeField(e.L, a, nv)
	if e.Op == ast.EPreInc || e.Op == ast.EPreDec {
		return stored
	}
	return old
}

func (f *fgen) vaArg(e *ast.Expr) ir.Val {
	ap := f.addr(e.L)
	pt := types.PtrTo(types.CharT)
	p := f.load(ap, pt)
	slot := types.AlignUp(e.Type.Size(), 8)
	if slot < 8 {
		slot = 8
	}
	f.store(ap, f.addOff(p, slot), pt)
	return f.load(p, e.Type)
}
