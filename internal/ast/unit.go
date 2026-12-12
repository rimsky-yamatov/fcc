package ast

// Func is a function definition.
type Func struct {
	Sym    *Sym
	Params []*Sym
	Body   *Stmt
	// HasHiddenRet is true when the result is returned through a pointer
	// passed as the first argument slot.
	HasHiddenRet bool
}

// Unit is a translation unit.
type Unit struct {
	Name    string
	Funcs   []*Func
	Globals []*Sym   // variables with static storage duration
	Decls   []*Sym   // referenced but not defined functions and variables
}
