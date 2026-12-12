// Package ast defines the typed syntax tree produced by the parser.
package ast

import "github.com/rimsky-yamatov/fcc/internal/types"

// SymKind classifies a named entity.
type SymKind uint8

const (
	SymLocal SymKind = iota
	SymParam
	SymGlobal
	SymFunc
	SymEnumConst
	SymTypedef
)

// Sym is a declared name.
type Sym struct {
	Name string
	Kind SymKind
	Type *types.Type

	// Linkage information for globals and functions.
	Link    string // symbol name used by the generated code
	Static  bool
	Extern  bool
	Defined bool
	Import  string // DLL name for imported functions (PE)

	// Locals and parameters.
	ParamOff int64 // offset inside the incoming argument area
	Slot     int   // frame slot assigned during IR generation (1-based)

	// Variable length arrays: hidden locals holding the base pointer and
	// the element count.
	VLAPtr, VLALen *Sym

	EnumVal int64
	Init    *Init
}
