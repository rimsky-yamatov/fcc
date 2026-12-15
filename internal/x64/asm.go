package x64

import "encoding/binary"

type asm struct {
	buf []byte
}

func (a *asm) pos() int { return len(a.buf) }

func (a *asm) b(bytes ...byte) { a.buf = append(a.buf, bytes...) }

func (a *asm) i32(v int32) {
	a.buf = binary.LittleEndian.AppendUint32(a.buf, uint32(v))
}

func (a *asm) i64(v int64) {
	a.buf = binary.LittleEndian.AppendUint64(a.buf, uint64(v))
}

func (a *asm) patch32(at int, v int32) {
	binary.LittleEndian.PutUint32(a.buf[at:], uint32(v))
}

// rexW returns a REX.W prefix extended for the given reg and rm registers.
func rexW(reg, rm int) byte { return 0x48 | byte(reg>>3)<<2 | byte(rm>>3) }

// movRegImm loads an immediate into a register.
func (a *asm) movRegImm(r int, n int64) {
	switch {
	case n >= 0 && n <= 0xffffffff:
		if r >= 8 {
			a.b(0x41)
		}
		a.b(0xB8 + byte(r&7))
		a.i32(int32(uint32(n)))
	case n >= -0x80000000 && n < 0:
		a.b(rexW(0, r), 0xC7, 0xC0|byte(r&7))
		a.i32(int32(n))
	default:
		a.b(rexW(0, r), 0xB8+byte(r&7))
		a.i64(n)
	}
}

// movRegReg copies src into dst.
func (a *asm) movRegReg(dst, src int) {
	a.b(rexW(src, dst), 0x89, 0xC0|byte(src&7)<<3|byte(dst&7))
}

// movRegMem loads a 64-bit value from [rbp+disp].
func (a *asm) movRegMem(r int, disp int32) {
	a.b(rexW(r, 0), 0x8B, 0x80|byte(r&7)<<3|5)
	a.i32(disp)
}

// movMemReg stores a register to [rbp+disp].
func (a *asm) movMemReg(disp int32, r int) {
	a.b(rexW(r, 0), 0x89, 0x80|byte(r&7)<<3|5)
	a.i32(disp)
}

// leaRegMem computes rbp+disp into a register.
func (a *asm) leaRegMem(r int, disp int32) {
	a.b(rexW(r, 0), 0x8D, 0x80|byte(r&7)<<3|5)
	a.i32(disp)
}

// storeRspDisp stores r to [rsp+disp].
func (a *asm) storeRspDisp(disp int32, r int) {
	a.b(rexW(r, 0), 0x89, 0x84|byte(r&7)<<3, 0x24)
	a.i32(disp)
}

// leaRspDisp computes rsp+disp into a register.
func (a *asm) leaRspDisp(r int, disp int32) {
	a.b(rexW(r, 0), 0x8D, 0x84|byte(r&7)<<3, 0x24)
	a.i32(disp)
}

func (a *asm) subRspImm(n int32) {
	if n != 0 {
		a.b(0x48, 0x81, 0xEC)
		a.i32(n)
	}
}

func (a *asm) addRspImm(n int32) {
	if n != 0 {
		a.b(0x48, 0x81, 0xC4)
		a.i32(n)
	}
}

// movRegBase loads 8 bytes from [base+disp] (base must not be rsp or r12).
func (a *asm) movRegBase(r, base int, disp int32) {
	a.b(rexW(r, base), 0x8B, 0x80|byte(r&7)<<3|byte(base&7))
	a.i32(disp)
}

// movBaseReg stores a register to [base+disp].
func (a *asm) movBaseReg(base int, disp int32, r int) {
	a.b(rexW(r, base), 0x89, 0x80|byte(r&7)<<3|byte(base&7))
	a.i32(disp)
}

// movqXmmBase loads 8 bytes from [base+disp] into xmm n.
func (a *asm) movqXmmBase(n, base int, disp int32) {
	a.b(0xF3, 0x0F, 0x7E, 0x80|byte(n)<<3|byte(base&7))
	a.i32(disp)
}

// movqBaseXmm stores the low 8 bytes of xmm n to [base+disp].
func (a *asm) movqBaseXmm(base int, disp int32, n int) {
	a.b(0x66, 0x0F, 0xD6, 0x80|byte(n)<<3|byte(base&7))
	a.i32(disp)
}

// movupsMemXmm stores xmm n (16 bytes) to [rbp+disp].
func (a *asm) movupsMemXmm(disp int32, n int) {
	a.b(0x0F, 0x11, 0x85|byte(n)<<3)
	a.i32(disp)
}
