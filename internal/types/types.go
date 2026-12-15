// Package types describes the C type system supported by fcc (LP64, no
// floating point).
package types

// Kind enumerates the type constructors.
type Kind uint8

const (
	Void Kind = iota
	Bool
	Char
	Short
	Int
	Long
	Ptr
	Array
	Func
	Struct
	Union
	Float
	Double
)

// Field is a member of a struct or union.
type Field struct {
	Name string
	Type *Type
	Off  int64

	// Bit-fields: width in bits (0 for ordinary members) and the position
	// of the lowest bit inside the storage unit at Off.
	IsBit    bool
	BitWidth int
	BitOff   int
}

// Type is a C type.
type Type struct {
	Kind     Kind
	Unsigned bool

	Elem *Type // pointee, array element or function result
	Len  int64 // array length, -1 when unknown

	Params     []*Type
	ParamNames []string
	Variadic   bool
	KnR        bool // declared with an identifier list (K&R definition)

	Tag      string
	Fields   []*Field
	Complete bool
	Pack     int64 // maximum member alignment from #pragma pack or packed (0 = none)

	size, align int64
}

var (
	VoidT   = &Type{Kind: Void}
	BoolT   = &Type{Kind: Bool, Unsigned: true}
	CharT   = &Type{Kind: Char}
	UCharT  = &Type{Kind: Char, Unsigned: true}
	ShortT  = &Type{Kind: Short}
	UShortT = &Type{Kind: Short, Unsigned: true}
	IntT    = &Type{Kind: Int}
	UIntT   = &Type{Kind: Int, Unsigned: true}
	LongT   = &Type{Kind: Long}
	ULongT  = &Type{Kind: Long, Unsigned: true}
	FloatT  = &Type{Kind: Float}
	DoubleT = &Type{Kind: Double}
)

// DynLen is the Len of a variable length array.
const DynLen = -3

// PtrTo returns a pointer to t.
func PtrTo(t *Type) *Type { return &Type{Kind: Ptr, Elem: t} }

// ArrayOf returns an array of n elements (n < 0 means incomplete).
func ArrayOf(t *Type, n int64) *Type { return &Type{Kind: Array, Elem: t, Len: n} }

// FuncOf returns a function type.
func FuncOf(ret *Type, params []*Type, variadic bool) *Type {
	return &Type{Kind: Func, Elem: ret, Params: params, Variadic: variadic}
}
