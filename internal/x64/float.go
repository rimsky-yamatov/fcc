package x64

import "github.com/rimsky-yamatov/fcc/internal/ir"

// Floating-point values travel through the IR as raw bit patterns in 64-bit
// registers; they are moved into xmm0/xmm1 only for the duration of one
// instruction.

// toXmm moves the bit pattern in the integer register (rax or rcx) into the
// given xmm register (0 or 1).
func (fc *fn) toXmm(x int, intReg int, size int64) {
	a := &fc.c.a
	modrm := byte(0xC0 | x<<3 | intReg)
	if size == 8 {
		a.b(0x66, 0x48, 0x0F, 0x6E, modrm)
	} else {
		a.b(0x66, 0x0F, 0x6E, modrm)
	}
}

// fromXmm moves xmm0 into rax.
func (fc *fn) fromXmm0(size int64) {
	a := &fc.c.a
	if size == 8 {
		a.b(0x66, 0x48, 0x0F, 0x7E, 0xC0)
	} else {
		a.b(0x66, 0x0F, 0x7E, 0xC0)
	}
}

func (fc *fn) floatInstr(in *ir.Instr) {
	a := &fc.c.a
	size := in.Size
	pfx := byte(0xF2)
	if size == 4 {
		pfx = 0xF3
	}
	switch in.Op {
	case ir.OpFAdd, ir.OpFSub, ir.OpFMul, ir.OpFDiv:
		fc.load(rax, in.A)
		fc.load(rcx, in.B)
		fc.toXmm(0, rax, size)
		fc.toXmm(1, rcx, size)
		op := map[ir.Op]byte{ir.OpFAdd: 0x58, ir.OpFSub: 0x5C, ir.OpFMul: 0x59, ir.OpFDiv: 0x5E}[in.Op]
		a.b(pfx, 0x0F, op, 0xC1)
		fc.fromXmm0(size)
		fc.store(in.Dst, rax)
	case ir.OpFNeg:
		fc.load(rax, in.A)
		if size == 8 {
			a.movRegImm(rcx, -0x8000000000000000)
			a.b(0x48, 0x31, 0xC8)
		} else {
			a.b(0xB9, 0x00, 0x00, 0x00, 0x80)
			a.b(0x31, 0xC8)
		}
		fc.store(in.Dst, rax)
	case ir.OpFEq, ir.OpFNe, ir.OpFLt, ir.OpFLe:
		fc.floatCompare(in)
	case ir.OpCvtIF:
		fc.cvtIF(in)
	case ir.OpCvtFI:
		fc.cvtFI(in)
	case ir.OpCvtFF:
		fc.load(rax, in.A)
		if in.Size == 4 { // double -> float
			fc.toXmm(0, rax, 8)
			a.b(0xF2, 0x0F, 0x5A, 0xC0)
			fc.fromXmm0(4)
		} else { // float -> double
			fc.toXmm(0, rax, 4)
			a.b(0xF3, 0x0F, 0x5A, 0xC0)
			fc.fromXmm0(8)
		}
		fc.store(in.Dst, rax)
	}
}

func (fc *fn) ucomis(size int64, x, y int) {
	a := &fc.c.a
	if size == 8 {
		a.b(0x66)
	}
	a.b(0x0F, 0x2E, byte(0xC0|x<<3|y))
}

func (fc *fn) floatCompare(in *ir.Instr) {
	a := &fc.c.a
	fc.load(rax, in.A)
	fc.load(rcx, in.B)
	fc.toXmm(0, rax, in.Size)
	fc.toXmm(1, rcx, in.Size)
	switch in.Op {
	case ir.OpFEq:
		fc.ucomis(in.Size, 0, 1)
		a.b(0x0F, 0x94, 0xC0, 0x0F, 0x9B, 0xC1, 0x20, 0xC8) // sete al; setnp cl; and al, cl
	case ir.OpFNe:
		fc.ucomis(in.Size, 0, 1)
		a.b(0x0F, 0x95, 0xC0, 0x0F, 0x9A, 0xC1, 0x08, 0xC8) // setne al; setp cl; or al, cl
	case ir.OpFLt:
		fc.ucomis(in.Size, 1, 0) // b ? a
		a.b(0x0F, 0x97, 0xC0)    // seta al
	case ir.OpFLe:
		fc.ucomis(in.Size, 1, 0)
		a.b(0x0F, 0x93, 0xC0) // setae al
	}
	a.b(0x0F, 0xB6, 0xC0) // movzx eax, al
	fc.store(in.Dst, rax)
}

func (fc *fn) cvtIF(in *ir.Instr) {
	a := &fc.c.a
	pfx := byte(0xF2)
	if in.Size == 4 {
		pfx = 0xF3
	}
	fc.load(rax, in.A)
	if in.Signed {
		a.b(pfx, 0x48, 0x0F, 0x2A, 0xC0)
	} else {
		a.b(0x48, 0x85, 0xC0, 0x78, 0x07) // test rax, rax; js slow
		a.b(pfx, 0x48, 0x0F, 0x2A, 0xC0)  // cvtsi2s? xmm0, rax
		a.b(0xEB, 0x15)                   // jmp done
		a.b(0x48, 0x89, 0xC1)             // mov rcx, rax
		a.b(0x48, 0xD1, 0xE8)             // shr rax, 1
		a.b(0x83, 0xE1, 0x01)             // and ecx, 1
		a.b(0x48, 0x09, 0xC8)             // or rax, rcx
		a.b(pfx, 0x48, 0x0F, 0x2A, 0xC0)
		a.b(pfx, 0x0F, 0x58, 0xC0) // adds? xmm0, xmm0
	}
	fc.fromXmm0(in.Size)
	fc.store(in.Dst, rax)
}

func (fc *fn) cvtFI(in *ir.Instr) {
	a := &fc.c.a
	pfx := byte(0xF2)
	if in.Size == 4 {
		pfx = 0xF3
	}
	fc.load(rax, in.A)
	fc.toXmm(0, rax, in.Size)
	if in.Signed {
		a.b(pfx, 0x48, 0x0F, 0x2C, 0xC0)
		fc.store(in.Dst, rax)
		return
	}
	// unsigned 64-bit result: values >= 2^63 are converted after subtracting 2^63
	if in.Size == 8 {
		a.movRegImm(rcx, 0x43E0000000000000)
	} else {
		a.movRegImm(rcx, 0x5F000000)
	}
	fc.toXmm(1, rcx, in.Size)
	fc.ucomis(in.Size, 0, 1)
	a.b(0x73, 0x07)                  // jae big
	a.b(pfx, 0x48, 0x0F, 0x2C, 0xC0) // cvtts?2si rax, xmm0
	a.b(0xEB, 0x00)                  // jmp done (patched below)
	jmpAt := a.pos() - 1
	start := a.pos()
	a.b(pfx, 0x0F, 0x5C, 0xC1)       // subs? xmm0, xmm1
	a.b(pfx, 0x48, 0x0F, 0x2C, 0xC0) // cvtts?2si rax, xmm0
	a.movRegImm(rcx, -0x8000000000000000)
	a.b(0x48, 0x31, 0xC8) // xor rax, rcx
	a.buf[jmpAt] = byte(a.pos() - start)
	fc.store(in.Dst, rax)
}
