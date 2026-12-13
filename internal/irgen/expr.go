package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// expr generates e and returns its value. Aggregates are represented by
// their address.
func (f *fgen) expr(e *ast.Expr) ir.Val {
	switch e.Op {
	case ast.ENum:
		return ir.I(e.Val)
	case ast.EStr:
		return f.globalAddr(f.g.strGlobal(e.Str), 0)
	case ast.ESym:
		if e.Sym.Kind == ast.SymFunc {
			return f.globalAddr(e.Sym.Link, 0)
		}
		return f.load(f.addr(e), e.Type)
	case ast.ECompound:
		return f.load(f.addr(e), e.Type)
	case ast.ENeg:
		if e.Type.IsFloat() {
			d := f.reg()
			f.emit(ir.Instr{Op: ir.OpFNeg, Dst: d, A: f.expr(e.L), Size: e.Type.Size()})
			return ir.R(d)
		}
		return f.norm(f.un(ir.OpNeg, f.expr(e.L)), e.Type)
	case ast.ENot:
		return f.norm(f.un(ir.OpNot, f.expr(e.L)), e.Type)
	case ast.ELNot:
		return f.bin(ir.OpEq, f.expr(e.L), ir.I(0))
	case ast.EAddr:
		return f.addr(e.L)
	case ast.EDeref:
		return f.load(f.expr(e.L), e.Type)
	case ast.EMember:
		return f.loadField(e, f.addr(e))
	case ast.EAdd, ast.ESub, ast.EMul, ast.EDiv, ast.EMod, ast.EAnd, ast.EOr, ast.EXor, ast.EShl, ast.EShr:
		l := f.expr(e.L)
		r := f.expr(e.R)
		return f.arith(e.Op, l, r, e.Type)
	case ast.EEq, ast.ENe, ast.ELt, ast.ELe:
		l := f.expr(e.L)
		r := f.expr(e.R)
		return f.compare(e.Op, l, r, e.L.Type)
	case ast.ELAnd, ast.ELOr:
		return f.logical(e)
	case ast.EAssign:
		return f.assign(e)
	case ast.EOpAssign:
		return f.opAssign(e)
	case ast.EPreInc, ast.EPreDec, ast.EPostInc, ast.EPostDec:
		return f.incDec(e)
	case ast.ECond:
		return f.condExpr(e)
	case ast.EComma:
		f.expr(e.L)
		return f.expr(e.R)
	case ast.ECall:
		return f.call(e)
	case ast.ECast:
		return f.cast(f.expr(e.L), e.L.Type, e.Type)
	case ast.EVaStart:
		ap := f.addr(e.L)
		last := f.addr(e.R)
		f.store(ap, f.addOff(last, types.AlignUp(e.R.Type.Size(), 8)), types.PtrTo(types.CharT))
		return ir.I(0)
	case ast.EVaArg:
		return f.vaArg(e)
	case ast.EBuiltin:
		return f.builtin(e)
	case ast.EStmt:
		return f.stmtExpr(e)
	}
	f.g.fail(e.Line, "unsupported expression")
	return ir.Val{}
}

func (f *fgen) globalAddr(sym string, off int64) ir.Val {
	d := f.reg()
	f.emit(ir.Instr{Op: ir.OpGlobal, Dst: d, Sym: sym, A: ir.I(off)})
	return ir.R(d)
}

func (f *fgen) arith(op ast.ExprOp, l, r ir.Val, t *types.Type) ir.Val {
	if t.IsFloat() {
		fop := map[ast.ExprOp]ir.Op{ast.EAdd: ir.OpFAdd, ast.ESub: ir.OpFSub, ast.EMul: ir.OpFMul, ast.EDiv: ir.OpFDiv}[op]
		d := f.reg()
		f.emit(ir.Instr{Op: fop, Dst: d, A: l, B: r, Size: t.Size()})
		return ir.R(d)
	}
	uns := t.Unsigned
	switch op {
	case ast.EAdd:
		return f.norm(f.bin(ir.OpAdd, l, r), t)
	case ast.ESub:
		return f.norm(f.bin(ir.OpSub, l, r), t)
	case ast.EMul:
		return f.norm(f.bin(ir.OpMul, l, r), t)
	case ast.EDiv:
		if uns {
			return f.bin(ir.OpUDiv, l, r)
		}
		return f.bin(ir.OpDiv, l, r)
	case ast.EMod:
		if uns {
			return f.bin(ir.OpUMod, l, r)
		}
		return f.bin(ir.OpMod, l, r)
	case ast.EAnd:
		return f.bin(ir.OpAnd, l, r)
	case ast.EOr:
		return f.bin(ir.OpOr, l, r)
	case ast.EXor:
		return f.bin(ir.OpXor, l, r)
	case ast.EShl:
		return f.norm(f.bin(ir.OpShl, l, r), t)
	case ast.EShr:
		if uns {
			return f.bin(ir.OpShr, l, r)
		}
		return f.bin(ir.OpSar, l, r)
	}
	return l
}

func (f *fgen) compare(op ast.ExprOp, l, r ir.Val, t *types.Type) ir.Val {
	if t.IsFloat() {
		fop := map[ast.ExprOp]ir.Op{ast.EEq: ir.OpFEq, ast.ENe: ir.OpFNe, ast.ELt: ir.OpFLt, ast.ELe: ir.OpFLe}[op]
		d := f.reg()
		f.emit(ir.Instr{Op: fop, Dst: d, A: l, B: r, Size: t.Size()})
		return ir.R(d)
	}
	uns := t.Unsigned || t.IsPtr()
	switch op {
	case ast.EEq:
		return f.bin(ir.OpEq, l, r)
	case ast.ENe:
		return f.bin(ir.OpNe, l, r)
	case ast.ELt:
		if uns {
			return f.bin(ir.OpULt, l, r)
		}
		return f.bin(ir.OpLt, l, r)
	}
	if uns {
		return f.bin(ir.OpULe, l, r)
	}
	return f.bin(ir.OpLe, l, r)
}

func (f *fgen) logical(e *ast.Expr) ir.Val {
	res := f.reg()
	end := f.label()
	short := f.label()
	a := f.expr(e.L)
	if e.Op == ast.ELAnd {
		f.jz(a, short)
		f.jz(f.expr(e.R), short)
		f.mov(res, ir.I(1))
		f.jmp(end)
		f.place(short)
		f.mov(res, ir.I(0))
	} else {
		f.jnz(a, short)
		f.jnz(f.expr(e.R), short)
		f.mov(res, ir.I(0))
		f.jmp(end)
		f.place(short)
		f.mov(res, ir.I(1))
	}
	f.place(end)
	return ir.R(res)
}

func (f *fgen) condExpr(e *ast.Expr) ir.Val {
	res := f.reg()
	els, end := f.label(), f.label()
	f.jz(f.expr(e.C), els)
	a := f.expr(e.L)
	if e.Type.Kind != types.Void {
		f.mov(res, a)
	}
	f.jmp(end)
	f.place(els)
	b := f.expr(e.R)
	if e.Type.Kind != types.Void {
		f.mov(res, b)
	}
	f.place(end)
	return ir.R(res)
}

// stmtExpr generates a GNU statement expression; its value is that of the
// final expression statement.
func (f *fgen) stmtExpr(e *ast.Expr) ir.Val {
	list := e.Body.List
	for i, s := range list {
		if i == len(list)-1 && s.Kind == ast.SExpr {
			return f.expr(s.E)
		}
		f.stmt(s)
	}
	return ir.I(0)
}
