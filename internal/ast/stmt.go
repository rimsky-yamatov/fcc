package ast

// StmtKind identifies a statement node.
type StmtKind uint8

const (
	SExpr StmtKind = iota
	SIf
	SWhile
	SDo
	SFor
	SReturn
	SBreak
	SContinue
	SBlock
	SSwitch
	SCase
	SDefault
	SGoto
	SLabel
	SDecl
	SEmpty
)

// Stmt is a statement.
type Stmt struct {
	Kind StmtKind
	E    *Expr // expression, condition or return value
	Post *Expr // for-loop step

	InitStmt *Stmt // for-loop initialiser
	Then     *Stmt
	Else     *Stmt
	Body     *Stmt
	List     []*Stmt

	Sym  *Sym  // SDecl
	Init *Init // SDecl initialiser

	Label string // goto target or label name
	Val   int64  // case value (low end of a range)
	Hi    int64  // high end of a case range
	Range bool   // case lo ... hi

	Cases   []*Stmt // SSwitch: case statements
	Default *Stmt   // SSwitch: default statement

	Line int
}
