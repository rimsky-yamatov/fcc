package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (f *fgen) call(e *ast.Expr) ir.Val {
	in := ir.Instr{Op: ir.OpCall}
	var tmp ir.Val
	if e.Type.IsRecord() {
		tmp = f.tempFor(e.Type)
		in.Args = append(in.Args, ir.Arg{V: tmp})
	}
	for _, a := range e.Args {
		v := f.expr(a)
		if a.Type.IsRecord() {
			in.Args = append(in.Args, ir.Arg{V: v, Size: a.Type.Size()})
		} else {
			in.Args = append(in.Args, ir.Arg{V: v})
		}
	}
	callee := e.L
	if callee.Op == ast.EAddr && callee.L.Op == ast.ESym && callee.L.Sym.Kind == ast.SymFunc {
		sym := callee.L.Sym
		in.Direct, in.Sym = true, sym.Link
		in.Import = sym.Import != ""
		if in.Import {
			f.g.mod.Imports[sym.Link] = sym.Import
		}
	} else {
		in.A = f.expr(callee)
	}
	if e.Type.Kind != types.Void {
		in.Dst = f.reg()
	}
	f.emit(in)
	if e.Type.IsRecord() {
		return tmp
	}
	if in.Dst == 0 {
		return ir.I(0)
	}
	res := ir.R(in.Dst)
	if in.Import {
		res = f.norm(res, e.Type)
	}
	return res
}

func (f *fgen) builtin(e *ast.Expr) ir.Val {
	switch e.Name {
	case "emit":
		f.emit(ir.Instr{Op: ir.OpIntrin, Sym: "emit", A: ir.I(e.Val)})
		return ir.I(0)
	case "syscall":
		in := ir.Instr{Op: ir.OpSyscall, Dst: f.reg()}
		for _, a := range e.Args {
			in.Args = append(in.Args, ir.Arg{V: f.expr(a)})
		}
		f.emit(in)
		return ir.R(in.Dst)
	}
	in := ir.Instr{Op: ir.OpIntrin, Sym: e.Name}
	for _, a := range e.Args {
		in.Args = append(in.Args, ir.Arg{V: f.expr(a)})
	}
	if e.Type.Kind != types.Void {
		in.Dst = f.reg()
	}
	f.emit(in)
	if in.Dst == 0 {
		return ir.I(0)
	}
	return ir.R(in.Dst)
}
