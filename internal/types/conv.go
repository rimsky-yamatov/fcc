package types

// Promote applies the integer promotions.
func Promote(t *Type) *Type {
	if t.IsInteger() && t.Kind < Int {
		return IntT
	}
	return t
}

// Common returns the type of an arithmetic operation on a and b after the
// usual arithmetic conversions.
func Common(a, b *Type) *Type {
	if a.IsFloat() || b.IsFloat() {
		if a.Kind == Double || b.Kind == Double {
			return DoubleT
		}
		return FloatT
	}
	a, b = Promote(a), Promote(b)
	if a.Kind == b.Kind {
		if a.Unsigned || !b.Unsigned {
			return a
		}
		return b
	}
	if a.Kind < b.Kind {
		a, b = b, a
	}
	// a has the higher rank (Long); int always fits in long.
	return a
}

// Same reports whether two types are structurally identical.
func Same(a, b *Type) bool {
	if a == b {
		return true
	}
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case Ptr:
		return Same(a.Elem, b.Elem)
	case Array:
		return a.Len == b.Len && Same(a.Elem, b.Elem)
	case Func:
		if !Same(a.Elem, b.Elem) || len(a.Params) != len(b.Params) || a.Variadic != b.Variadic {
			return false
		}
		for i := range a.Params {
			if !Same(a.Params[i], b.Params[i]) {
				return false
			}
		}
		return true
	case Struct, Union:
		return false
	}
	return a.Unsigned == b.Unsigned
}

// Decay converts arrays and functions to pointers.
func Decay(t *Type) *Type {
	switch t.Kind {
	case Array:
		return PtrTo(t.Elem)
	case Func:
		return PtrTo(t)
	}
	return t
}
