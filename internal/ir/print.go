package ir

import (
	"fmt"
	"strings"
)

var opNames = map[Op]string{
	OpMov: "mov", OpAdd: "add", OpSub: "sub", OpMul: "mul", OpDiv: "div",
	OpUDiv: "udiv", OpMod: "mod", OpUMod: "umod", OpAnd: "and", OpOr: "or",
	OpXor: "xor", OpShl: "shl", OpShr: "shr", OpSar: "sar", OpNeg: "neg",
	OpNot: "not", OpEq: "eq", OpNe: "ne", OpLt: "lt", OpLe: "le",
	OpULt: "ult", OpULe: "ule", OpExt: "ext", OpLoad: "load", OpStore: "store",
	OpLocal: "local", OpParam: "param", OpGlobal: "global", OpCall: "call",
	OpRet: "ret", OpJmp: "jmp", OpJz: "jz", OpJnz: "jnz", OpLabel: "label",
	OpCopy: "copy", OpZero: "zero", OpSyscall: "syscall", OpIntrin: "intrin",
	OpFAdd: "fadd", OpFSub: "fsub", OpFMul: "fmul", OpFDiv: "fdiv", OpFNeg: "fneg",
	OpFEq: "feq", OpFNe: "fne", OpFLt: "flt", OpFLe: "fle",
	OpCvtIF: "cvtif", OpCvtFI: "cvtfi", OpCvtFF: "cvtff", OpAlloca: "alloca", OpVaStart: "vastart",
}

func (v Val) String() string {
	if v.Imm {
		return fmt.Sprintf("%d", v.N)
	}
	if v.R == 0 {
		return "_"
	}
	return fmt.Sprintf("r%d", v.R)
}

func (i Instr) String() string {
	var sb strings.Builder
	if i.Op == OpLabel {
		return fmt.Sprintf("L%d:", i.Lbl)
	}
	if i.Dst != 0 {
		fmt.Fprintf(&sb, "r%d = ", i.Dst)
	}
	sb.WriteString(opNames[i.Op])
	switch i.Op {
	case OpJmp:
		fmt.Fprintf(&sb, " L%d", i.Lbl)
	case OpJz, OpJnz:
		fmt.Fprintf(&sb, " %s, L%d", i.A, i.Lbl)
	case OpGlobal:
		fmt.Fprintf(&sb, " %s%+d", i.Sym, i.A.N)
	case OpLocal:
		fmt.Fprintf(&sb, " slot%d%+d", i.Idx, i.A.N)
	case OpParam:
		fmt.Fprintf(&sb, " %d", i.A.N)
	case OpCall, OpSyscall, OpIntrin:
		if i.Op == OpCall && i.Direct {
			fmt.Fprintf(&sb, " %s", i.Sym)
		} else if i.Op == OpCall {
			fmt.Fprintf(&sb, " *%s", i.A)
		} else if i.Sym != "" {
			fmt.Fprintf(&sb, " %s", i.Sym)
		}
		for _, a := range i.Args {
			if a.Size != 0 {
				fmt.Fprintf(&sb, " [%s;%d]", a.V, a.Size)
			} else {
				fmt.Fprintf(&sb, " %s", a.V)
			}
		}
	case OpExt, OpLoad:
		s := "u"
		if i.Signed {
			s = "s"
		}
		fmt.Fprintf(&sb, " %s%d %s", s, i.Size*8, i.A)
	case OpStore:
		fmt.Fprintf(&sb, " i%d [%s], %s", i.Size*8, i.A, i.B)
	case OpCopy:
		fmt.Fprintf(&sb, " [%s], [%s], %d", i.A, i.B, i.Size)
	case OpZero:
		fmt.Fprintf(&sb, " [%s], %d", i.A, i.Size)
	case OpRet:
		fmt.Fprintf(&sb, " %s", i.A)
	default:
		fmt.Fprintf(&sb, " %s", i.A)
		if i.B != (Val{}) {
			fmt.Fprintf(&sb, ", %s", i.B)
		}
	}
	return sb.String()
}

// String renders the module as text.
func (m *Module) String() string {
	var sb strings.Builder
	for _, g := range m.Globals {
		kind := "data"
		if g.Data == nil {
			kind = "bss"
		}
		fmt.Fprintf(&sb, "%s %s size=%d align=%d relocs=%d\n", kind, g.Name, g.Size, g.Align, len(g.Relocs))
	}
	for _, f := range m.Funcs {
		fmt.Fprintf(&sb, "\nfunc %s (%d regs, %d slots)\n", f.Name, f.NRegs, len(f.Slots))
		for _, in := range f.Instrs {
			if in.Op == OpLabel {
				fmt.Fprintf(&sb, "%s\n", in)
			} else {
				fmt.Fprintf(&sb, "    %s\n", in)
			}
		}
	}
	return sb.String()
}
