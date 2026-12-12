package ast

import "github.com/rimsky-yamatov/fcc/internal/types"

// Init is a normalised initialiser. For scalars, Expr is the value. For a
// string literal initialising a char array or for a struct copy, Expr holds
// the whole value. For aggregates built from brace lists, Elems is indexed by
// field or element position and nil entries are zero-initialised.
type Init struct {
	Type  *types.Type
	Expr  *Expr
	Elems []*Init
	UIdx  int // active member of a union
}
