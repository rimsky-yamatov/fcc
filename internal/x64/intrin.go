package x64

import (
	"fmt"

	"github.com/rimsky-yamatov/fcc/internal/ir"
)

func (fc *fn) intrinsic(in *ir.Instr) error {
	a := &fc.c.a
	switch in.Sym {
	case "emit":
		a.b(byte(in.A.N))
	case "inb":
		fc.load(rdx, in.Args[0].V)
		a.b(0xEC, 0x0F, 0xB6, 0xC0)
		fc.store(in.Dst, rax)
	case "inw":
		fc.load(rdx, in.Args[0].V)
		a.b(0x66, 0xED, 0x0F, 0xB7, 0xC0)
		fc.store(in.Dst, rax)
	case "inl":
		fc.load(rdx, in.Args[0].V)
		a.b(0xED)
		fc.store(in.Dst, rax)
	case "outb":
		fc.load(rdx, in.Args[0].V)
		fc.load(rax, in.Args[1].V)
		a.b(0xEE)
	case "outw":
		fc.load(rdx, in.Args[0].V)
		fc.load(rax, in.Args[1].V)
		a.b(0x66, 0xEF)
	case "outl":
		fc.load(rdx, in.Args[0].V)
		fc.load(rax, in.Args[1].V)
		a.b(0xEF)
	case "hlt":
		a.b(0xF4)
	case "cli":
		a.b(0xFA)
	case "sti":
		a.b(0xFB)
	case "trap":
		a.b(0x0F, 0x0B)
	case "sqrt":
		fc.load(rax, in.Args[0].V)
		fc.toXmm(0, rax, 8)
		a.b(0xF2, 0x0F, 0x51, 0xC0) // sqrtsd xmm0, xmm0
		fc.fromXmm0(8)
		fc.store(in.Dst, rax)
	case "frame":
		a.b(0x48, 0x89, 0xE8) // mov rax, rbp
		fc.store(in.Dst, rax)
	case "jump":
		// jump(bp, sp, ip, val): continue at ip with the given frame, rax = val
		fc.load(rsi, in.Args[0].V)
		fc.load(rdx, in.Args[1].V)
		fc.load(rcx, in.Args[2].V)
		fc.load(rax, in.Args[3].V)
		a.b(0x48, 0x89, 0xF5) // mov rbp, rsi
		a.b(0x48, 0x89, 0xD4) // mov rsp, rdx
		a.b(0xFF, 0xE1)       // jmp rcx
	case "setsp":
		fc.load(rax, in.Args[0].V)
		a.b(0x48, 0x89, 0xC4) // mov rsp, rax
	default:
		return fmt.Errorf("unknown intrinsic '%s'", in.Sym)
	}
	return nil
}
