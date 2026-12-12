package parse

import (
	"math"

	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// floatBits encodes f as the bit pattern of type t.
func floatBits(f float64, t *types.Type) int64 {
	if t.Kind == types.Float {
		return int64(math.Float32bits(float32(f)))
	}
	return int64(math.Float64bits(f))
}

// floatOf decodes a floating-point constant.
func floatOf(e *ast.Expr) float64 {
	if e.Type.Kind == types.Float {
		return float64(math.Float32frombits(uint32(e.Val)))
	}
	return math.Float64frombits(uint64(e.Val))
}

func (p *parser) floatConst(f float64, t *types.Type, line int) *ast.Expr {
	return &ast.Expr{Op: ast.ENum, Type: t, Val: floatBits(f, t), Line: line}
}

// foldConv folds the conversion of a constant to type t. It returns nil when
// the conversion is not a constant-to-constant one.
func (p *parser) foldConv(e *ast.Expr, t *types.Type) *ast.Expr {
	if e.Op != ast.ENum || e.Type.Kind == types.Void {
		return nil
	}
	switch {
	case e.Type.IsFloat() && t.IsFloat():
		return p.floatConst(floatOf(e), t, e.Line)
	case e.Type.IsFloat() && t.IsInteger():
		f := floatOf(e)
		if t.Kind == types.Bool {
			return p.num(b2i(f != 0), t)
		}
		if t.Unsigned && t.Size() == 8 && f >= 9223372036854775808.0 {
			return p.num(int64(uint64(f)), t)
		}
		return p.num(int64(f), t)
	case e.Type.IsInteger() && t.IsFloat():
		if e.Type.Unsigned && e.Type.Size() == 8 {
			return p.floatConst(float64(uint64(e.Val)), t, e.Line)
		}
		return p.floatConst(float64(e.Val), t, e.Line)
	}
	return nil
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// foldFloatBinary folds arithmetic on two floating-point constants.
func (p *parser) foldFloatBinary(op ast.ExprOp, l, r *ast.Expr, t *types.Type) *ast.Expr {
	if l.Op != ast.ENum || r.Op != ast.ENum {
		return nil
	}
	a, b := floatOf(l), floatOf(r)
	switch op {
	case ast.EAdd:
		return p.floatConst(a+b, t, l.Line)
	case ast.ESub:
		return p.floatConst(a-b, t, l.Line)
	case ast.EMul:
		return p.floatConst(a*b, t, l.Line)
	case ast.EDiv:
		if b != 0 {
			return p.floatConst(a/b, t, l.Line)
		}
	}
	return nil
}
