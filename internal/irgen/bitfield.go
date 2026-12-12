package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// loadField reads the value designated by lvalue e whose address is addr.
// Bit-fields are extracted from their storage unit.
func (f *fgen) loadField(e *ast.Expr, addr ir.Val) ir.Val {
	if e.Op != ast.EMember || e.BitWidth == 0 {
		return f.load(addr, e.Type)
	}
	unit := f.loadUnit(addr, e.Type)
	return f.extractBits(unit, e.BitOff, e.BitWidth, e.Type)
}

func (f *fgen) loadUnit(addr ir.Val, t *types.Type) ir.Val {
	d := f.reg()
	f.emit(ir.Instr{Op: ir.OpLoad, Dst: d, A: addr, Size: t.Size()})
	return ir.R(d)
}

func (f *fgen) extractBits(unit ir.Val, off, w int, t *types.Type) ir.Val {
	v := f.bin(ir.OpShl, unit, ir.I(int64(64-off-w)))
	if t.Signed() {
		return f.bin(ir.OpSar, v, ir.I(int64(64-w)))
	}
	return f.bin(ir.OpShr, v, ir.I(int64(64-w)))
}

// storeField writes v to the lvalue e at addr and returns the value that the
// lvalue now holds.
func (f *fgen) storeField(e *ast.Expr, addr, v ir.Val) ir.Val {
	if e.Op != ast.EMember || e.BitWidth == 0 {
		f.store(addr, v, e.Type)
		return v
	}
	return f.storeBits(addr, e.BitOff, e.BitWidth, e.Type, v)
}

func (f *fgen) storeBits(addr ir.Val, off, w int, t *types.Type, v ir.Val) ir.Val {
	unit := f.loadUnit(addr, t)
	mask := int64(-1)
	if w < 64 {
		mask = (int64(1) << uint(w)) - 1
	}
	placed := f.bin(ir.OpShl, f.bin(ir.OpAnd, v, ir.I(mask)), ir.I(int64(off)))
	keep := f.bin(ir.OpAnd, unit, ir.I(^(mask << uint(off))))
	f.store(addr, f.bin(ir.OpOr, keep, placed), t)
	// the value of the expression is the field as stored
	shifted := f.bin(ir.OpShl, v, ir.I(int64(64-w)))
	if t.Signed() {
		return f.bin(ir.OpSar, shifted, ir.I(int64(64-w)))
	}
	return f.bin(ir.OpShr, shifted, ir.I(int64(64-w)))
}
