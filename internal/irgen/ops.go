package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (f *fgen) bin(op ir.Op, a, b ir.Val) ir.Val {
	d := f.reg()
	f.emit(ir.Instr{Op: op, Dst: d, A: a, B: b})
	return ir.R(d)
}

func (f *fgen) un(op ir.Op, a ir.Val) ir.Val {
	d := f.reg()
	f.emit(ir.Instr{Op: op, Dst: d, A: a})
	return ir.R(d)
}

func (f *fgen) mov(dst ir.Reg, a ir.Val) {
	f.emit(ir.Instr{Op: ir.OpMov, Dst: dst, A: a})
}

func wrapImm(n int64, size int64, signed bool) int64 {
	switch size {
	case 1:
		if signed {
			return int64(int8(n))
		}
		return int64(uint8(n))
	case 2:
		if signed {
			return int64(int16(n))
		}
		return int64(uint16(n))
	case 4:
		if signed {
			return int64(int32(n))
		}
		return int64(uint32(n))
	}
	return n
}

// ext truncates v to size bytes and extends it back to 64 bits.
func (f *fgen) ext(v ir.Val, size int64, signed bool) ir.Val {
	if size >= 8 {
		return v
	}
	if v.Imm {
		return ir.I(wrapImm(v.N, size, signed))
	}
	d := f.reg()
	f.emit(ir.Instr{Op: ir.OpExt, Dst: d, A: v, Size: size, Signed: signed})
	return ir.R(d)
}

// norm re-establishes the canonical 64-bit form of a value of type t.
func (f *fgen) norm(v ir.Val, t *types.Type) ir.Val {
	if !t.IsInteger() || t.Kind == types.Bool {
		return v
	}
	return f.ext(v, t.Size(), t.Signed())
}

// cast converts v from type from to type to.
func (f *fgen) cast(v ir.Val, from, to *types.Type) ir.Val {
	switch {
	case to.Kind == types.Void:
		return v
	case to.Kind == types.Bool:
		if from.Kind == types.Bool {
			return v
		}
		return f.bin(ir.OpNe, v, ir.I(0))
	case !to.IsInteger() && !to.IsPtr():
		return v
	}
	size := to.Size()
	if size >= 8 {
		return v
	}
	fs := from.Size()
	if from.IsInteger() && (fs < size && (from.Unsigned || !to.Unsigned) || fs == size && from.Unsigned == to.Unsigned) {
		return v
	}
	return f.ext(v, size, to.Signed())
}

func (f *fgen) load(addr ir.Val, t *types.Type) ir.Val {
	if t.IsAggregate() || t.Kind == types.Func {
		return addr
	}
	d := f.reg()
	f.emit(ir.Instr{Op: ir.OpLoad, Dst: d, A: addr, Size: t.Size(), Signed: t.Signed()})
	return ir.R(d)
}

func (f *fgen) store(addr, v ir.Val, t *types.Type) {
	f.emit(ir.Instr{Op: ir.OpStore, A: addr, B: v, Size: t.Size()})
}

func (f *fgen) addOff(addr ir.Val, off int64) ir.Val {
	if off == 0 {
		return addr
	}
	return f.bin(ir.OpAdd, addr, ir.I(off))
}

func (f *fgen) copyMem(dst, src ir.Val, size int64) {
	f.emit(ir.Instr{Op: ir.OpCopy, A: dst, B: src, Size: size})
}

func (f *fgen) zeroMem(dst ir.Val, size int64) {
	f.emit(ir.Instr{Op: ir.OpZero, A: dst, Size: size})
}
