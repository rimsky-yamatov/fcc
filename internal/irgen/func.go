package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

type fgen struct {
	g      *gen
	f      *ir.Func
	fn     *ast.Func
	nlabel int
	brk    []int
	cont   []int
	labels map[string]int
	cases  map[*ast.Stmt]int
}

func (g *gen) function(fn *ast.Func) *ir.Func {
	f := &ir.Func{Name: fn.Sym.Link, Weak: g.opt.Weak && !fn.Sym.Static, Local: fn.Sym.Static}
	g.signature(f, fn)
	fg := &fgen{g: g, f: f, fn: fn, labels: map[string]int{}, cases: map[*ast.Stmt]int{}}
	fg.stmt(fn.Body)
	fg.emit(ir.Instr{Op: ir.OpRet, A: ir.I(0)})
	return f
}

func (f *fgen) reg() ir.Reg {
	f.f.NRegs++
	return ir.Reg(f.f.NRegs)
}

func (f *fgen) emit(in ir.Instr) { f.f.Instrs = append(f.f.Instrs, in) }

func (f *fgen) label() int {
	f.nlabel++
	return f.nlabel
}

func (f *fgen) place(l int) { f.emit(ir.Instr{Op: ir.OpLabel, Lbl: l}) }

func (f *fgen) jmp(l int) { f.emit(ir.Instr{Op: ir.OpJmp, Lbl: l}) }

func (f *fgen) jz(v ir.Val, l int) { f.emit(ir.Instr{Op: ir.OpJz, A: v, Lbl: l}) }

func (f *fgen) jnz(v ir.Val, l int) { f.emit(ir.Instr{Op: ir.OpJnz, A: v, Lbl: l}) }

func (f *fgen) slot(size, align int64) int {
	if size < 1 {
		size = 1
	}
	if align < 1 {
		align = 1
	}
	f.f.Slots = append(f.f.Slots, ir.Slot{Size: size, Align: align})
	return len(f.f.Slots)
}

func (f *fgen) slotAddr(idx int, off int64) ir.Val {
	d := f.reg()
	f.emit(ir.Instr{Op: ir.OpLocal, Dst: d, Idx: idx, A: ir.I(off)})
	return ir.R(d)
}

func (f *fgen) tempFor(t *types.Type) ir.Val {
	return f.slotAddr(f.slot(t.Size(), t.Align()), 0)
}
