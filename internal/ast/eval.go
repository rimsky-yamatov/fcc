package ast

import "github.com/rimsky-yamatov/fcc/internal/types"

// Wrap truncates v to the width and signedness of t.
func Wrap(v int64, t *types.Type) int64 {
	if t == nil || !t.IsInteger() {
		return v
	}
	switch t.Size() {
	case 1:
		if t.Kind == types.Bool {
			if v != 0 {
				return 1
			}
			return 0
		}
		if t.Unsigned {
			return int64(uint8(v))
		}
		return int64(int8(v))
	case 2:
		if t.Unsigned {
			return int64(uint16(v))
		}
		return int64(int16(v))
	case 4:
		if t.Unsigned {
			return int64(uint32(v))
		}
		return int64(int32(v))
	}
	return v
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// EvalInt folds an integer constant expression.
func EvalInt(e *Expr) (int64, bool) {
	if e.Type != nil && e.Type.IsFloat() && e.Op != ENum {
		return 0, false
	}
	if e.L != nil && e.L.Type != nil && e.L.Type.IsFloat() && e.Op != ECast {
		return 0, false
	}
	switch e.Op {
	case ENum:
		return e.Val, true
	case ENeg, ENot, ELNot:
		v, ok := EvalInt(e.L)
		if !ok {
			return 0, false
		}
		switch e.Op {
		case ENeg:
			return Wrap(-v, e.Type), true
		case ENot:
			return Wrap(^v, e.Type), true
		}
		return b2i(v == 0), true
	case ECast:
		if e.L.Type.IsFloat() {
			return 0, false
		}
		v, ok := EvalInt(e.L)
		if !ok || !e.Type.IsInteger() {
			return 0, false
		}
		return Wrap(v, e.Type), true
	case ECond:
		c, ok := EvalInt(e.C)
		if !ok {
			return 0, false
		}
		if c != 0 {
			return EvalInt(e.L)
		}
		return EvalInt(e.R)
	case EComma:
		return EvalInt(e.R)
	case ELAnd, ELOr:
		l, ok := EvalInt(e.L)
		if !ok {
			return 0, false
		}
		if e.Op == ELAnd && l == 0 {
			return 0, true
		}
		if e.Op == ELOr && l != 0 {
			return 1, true
		}
		r, ok := EvalInt(e.R)
		if !ok {
			return 0, false
		}
		return b2i(r != 0), true
	case EAdd, ESub, EMul, EDiv, EMod, EAnd, EOr, EXor, EShl, EShr, EEq, ENe, ELt, ELe:
		l, ok1 := EvalInt(e.L)
		r, ok2 := EvalInt(e.R)
		if !ok1 || !ok2 {
			return 0, false
		}
		return evalBin(e, l, r)
	}
	return 0, false
}

func evalBin(e *Expr, l, r int64) (int64, bool) {
	uns := e.L.Type != nil && e.L.Type.IsInteger() && e.L.Type.Unsigned
	switch e.Op {
	case EAdd:
		return Wrap(l+r, e.Type), true
	case ESub:
		return Wrap(l-r, e.Type), true
	case EMul:
		return Wrap(l*r, e.Type), true
	case EDiv, EMod:
		if r == 0 {
			return 0, false
		}
		if uns {
			if e.Op == EDiv {
				return Wrap(int64(uint64(l)/uint64(r)), e.Type), true
			}
			return Wrap(int64(uint64(l)%uint64(r)), e.Type), true
		}
		if e.Op == EDiv {
			return Wrap(l/r, e.Type), true
		}
		return Wrap(l%r, e.Type), true
	case EAnd:
		return l & r, true
	case EOr:
		return l | r, true
	case EXor:
		return l ^ r, true
	case EShl:
		return Wrap(l<<uint(r&63), e.Type), true
	case EShr:
		if uns {
			return Wrap(int64(uint64(l)>>uint(r&63)), e.Type), true
		}
		return l >> uint(r&63), true
	case EEq:
		return b2i(l == r), true
	case ENe:
		return b2i(l != r), true
	case ELt:
		if uns {
			return b2i(uint64(l) < uint64(r)), true
		}
		return b2i(l < r), true
	case ELe:
		if uns {
			return b2i(uint64(l) <= uint64(r)), true
		}
		return b2i(l <= r), true
	}
	return 0, false
}
