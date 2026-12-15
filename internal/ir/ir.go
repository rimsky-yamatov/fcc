// Package ir defines the linear three-address intermediate representation.
// No optimisation is ever performed on it.
package ir

// Reg is a virtual register. Zero means "none".
type Reg int32

// Val is an operand: a register or an immediate.
type Val struct {
	Imm bool
	N   int64
	R   Reg
}

// R makes a register operand.
func R(r Reg) Val { return Val{R: r} }

// I makes an immediate operand.
func I(n int64) Val { return Val{Imm: true, N: n} }

// Op is an IR opcode.
type Op uint8

const (
	OpNop Op = iota
	OpMov
	OpAdd
	OpSub
	OpMul
	OpDiv
	OpUDiv
	OpMod
	OpUMod
	OpAnd
	OpOr
	OpXor
	OpShl
	OpShr
	OpSar
	OpNeg
	OpNot
	OpEq
	OpNe
	OpLt
	OpLe
	OpULt
	OpULe
	OpExt
	OpLoad
	OpStore
	OpLocal
	OpParam
	OpGlobal
	OpCall
	OpRet
	OpJmp
	OpJz
	OpJnz
	OpLabel
	OpCopy
	OpZero
	OpSyscall
	OpIntrin
	OpFAdd
	OpFSub
	OpFMul
	OpFDiv
	OpFNeg
	OpFEq
	OpFNe
	OpFLt
	OpFLe
	OpCvtIF
	OpCvtFI
	OpCvtFF
	OpAlloca
	OpVaStart
)

// Class is the System V argument class of one eightbyte.
type Class uint8

const (
	ClassNone Class = iota
	ClassInt
	ClassSSE
	ClassMem
)

// Param describes the ABI-relevant shape of a parameter or result.
type Param struct {
	// Size is the byte size of an aggregate, zero for scalars.
	Size int64
	// Float marks a scalar floating-point value of FSize bytes.
	Float bool
	FSize int64
	// Cls holds the System V classes of the (at most two) eightbytes of an
	// aggregate; ClassMem in Cls[0] means it is passed in memory.
	Cls [2]Class
}

// Arg is a call argument. Aggregates carry their address in V.
type Arg struct {
	V Val
	Param
	// Hidden marks the pointer to the result buffer of a function that
	// returns an aggregate.
	Hidden bool
}

// Instr is one IR instruction.
type Instr struct {
	Op     Op
	Dst    Reg
	A, B   Val
	Size   int64
	Signed bool
	Lbl    int
	Sym    string // global/function/intrinsic name
	Idx    int    // frame slot (1-based) for OpLocal
	Args   []Arg
	Import bool // OpCall: callee is an imported function (called through the IAT)
	Direct bool // OpCall: Sym names the callee, otherwise A holds its address
	// Ret describes the result of a call (Size > 0: aggregate, Float: xmm0).
	Ret Param
	// Variadic is set for calls of variadic or unprototyped functions.
	Variadic bool
}

// Slot is a frame-allocated object.
type Slot struct {
	Size, Align int64
}

// Func is a function body.
type Func struct {
	Name   string
	Instrs []Instr
	Slots  []Slot
	NRegs  int
	Weak   bool
	// Local marks internal-linkage functions.
	Local bool

	// ABI signature. Params lists the named parameters in order (the hidden
	// result pointer, if any, comes first with Hidden semantics); ParamBytes
	// is the size of the home area their values are copied into.
	Params     []Param
	Ret        Param
	HiddenRet  bool
	Variadic   bool
	ParamBytes int64
}

// Reloc asks for the address of Sym plus Addend to be stored at Off.
type Reloc struct {
	Off    int64
	Sym    string
	Addend int64
}

// Global is a data object. Data is nil for zero-initialised storage.
type Global struct {
	Name   string
	Size   int64
	Align  int64
	Data   []byte
	Relocs []Reloc
	Weak   bool
	Local  bool
}

// Module is a whole program.
type Module struct {
	Funcs   []*Func
	Globals []*Global
	Imports map[string]string // function name -> DLL
}
