package ast

import "github.com/rimsky-yamatov/fcc/internal/types"

// ExprOp identifies an expression node.
type ExprOp uint8

const (
	ENum ExprOp = iota
	EStr
	ESym
	ENeg
	ENot
	ELNot
	EAddr
	EDeref
	EAdd
	ESub
	EMul
	EDiv
	EMod
	EAnd
	EOr
	EXor
	EShl
	EShr
	EEq
	ENe
	ELt
	ELe
	ELAnd
	ELOr
	EAssign
	EOpAssign
	EPreInc
	EPreDec
	EPostInc
	EPostDec
	ECond
	EComma
	ECall
	ECast
	EMember
	EVaStart
	EVaArg
	EBuiltin
	ECompound
	EStmt
)

// Expr is a typed expression. Implicit conversions are explicit ECast nodes
// and pointer arithmetic is already scaled by the parser.
type Expr struct {
	Op   ExprOp
	Type *types.Type
	L, R *Expr
	C    *Expr
	Args []*Expr

	Val int64 // ENum value, member offset, inc/dec step
	// Bit-field access: width in bits (0 for ordinary members) and bit offset.
	BitWidth int
	BitOff   int
	Str      []byte // EStr contents (without terminator)
	Sym      *Sym
	Body     *Stmt  // EStmt: the compound statement
	Name     string // builtin name

	BinOp ExprOp      // operator of EOpAssign
	CT    *types.Type // computation type of EOpAssign

	Line int
}

// IsLvalue reports whether e designates an object.
func (e *Expr) IsLvalue() bool {
	switch e.Op {
	case ESym:
		return e.Sym.Kind == SymLocal || e.Sym.Kind == SymParam || e.Sym.Kind == SymGlobal
	case EDeref, EStr, ECompound:
		return true
	case EMember:
		return e.L.IsLvalue() || e.L.Type.IsRecord()
	}
	return false
}
