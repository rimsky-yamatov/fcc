package types

// IsInteger reports whether t is an integer type (including _Bool and char).
func (t *Type) IsInteger() bool { return t.Kind >= Bool && t.Kind <= Long }

// IsFloat reports whether t is a floating-point type.
func (t *Type) IsFloat() bool { return t.Kind == Float || t.Kind == Double }

// IsArith reports whether t is an integer or floating-point type.
func (t *Type) IsArith() bool { return t.IsInteger() || t.IsFloat() }

// IsPtr reports whether t is a pointer type.
func (t *Type) IsPtr() bool { return t.Kind == Ptr }

// IsScalar reports whether t is an integer or pointer type.
func (t *Type) IsScalar() bool { return t.IsInteger() || t.IsFloat() || t.Kind == Ptr }

// IsAggregate reports whether values of t live in memory (struct, union, array).
func (t *Type) IsAggregate() bool {
	return t.Kind == Struct || t.Kind == Union || t.Kind == Array
}

// IsRecord reports whether t is a struct or union.
func (t *Type) IsRecord() bool { return t.Kind == Struct || t.Kind == Union }

// Signed reports whether t is a signed integer type.
func (t *Type) Signed() bool { return t.IsInteger() && !t.Unsigned }

// Size returns the size of t in bytes.
func (t *Type) Size() int64 {
	switch t.Kind {
	case Void, Func, Bool, Char:
		return 1
	case Short:
		return 2
	case Int, Float:
		return 4
	case Long, Ptr, Double:
		return 8
	case Array:
		if t.Len < 0 {
			return 0
		}
		return t.Len * t.Elem.Size()
	case Struct, Union:
		return t.size
	}
	return 0
}

// Align returns the alignment of t in bytes.
func (t *Type) Align() int64 {
	switch t.Kind {
	case Array:
		return t.Elem.Align()
	case Struct, Union:
		if t.align == 0 {
			return 1
		}
		return t.align
	}
	return t.Size()
}

// AlignUp rounds n up to a multiple of a.
func AlignUp(n, a int64) int64 {
	if a <= 1 {
		return n
	}
	return (n + a - 1) / a * a
}
