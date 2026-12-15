package x64

import "github.com/rimsky-yamatov/fcc/internal/ir"

// homeParams copies the incoming arguments into the parameter home area so
// that the rest of the function can treat parameters as ordinary memory.
func (fc *fn) homeParams() {
	a := &fc.c.a
	win := fc.win()
	f := fc.f
	if f.Variadic {
		fc.saveVarargRegs()
	}
	st := &argState{win: win}
	hoff := int64(0)
	if f.HiddenRet {
		if retInMemory(win, f.Ret) {
			fc.homeParam(st.place(ir.Param{}, true), 0, ir.Param{})
		} else {
			a.leaRegMem(rax, int32(-fc.retBuf))
			a.movMemReg(int32(-fc.homeEnd), rax)
		}
		hoff = 8
	}
	for _, p := range f.Params {
		fc.homeParam(st.place(p, false), hoff, p)
		if p.Size > 0 {
			hoff += alignUp(p.Size, 8)
		} else {
			hoff += 8
		}
	}
	fc.namedGP, fc.namedFP, fc.namedStack, fc.namedPos = st.ngp, st.nfp, st.stack, st.pos
}

func (fc *fn) xmmToRax(n int, size int64) {
	a := &fc.c.a
	if size == 4 {
		a.b(0x66, 0x0F, 0x7E, byte(0xC0|n<<3))
	} else {
		a.b(0x66, 0x48, 0x0F, 0x7E, byte(0xC0|n<<3))
	}
}

func (fc *fn) homeParam(l loc, off int64, p ir.Param) {
	a := &fc.c.a
	disp := int32(-fc.homeEnd + off)
	agg := p.Size > 0
	switch {
	case l.byPtr:
		if l.kind == locReg {
			a.movRegReg(rsi, l.reg[0])
		} else {
			a.movRegMem(rsi, int32(16+l.off))
		}
		a.leaRegMem(rdi, disp)
		a.movRegImm(rcx, p.Size)
		a.b(0xF3, 0xA4)
	case l.kind == locReg:
		for i := 0; i < l.n; i++ {
			if l.sse[i] {
				size := int64(8)
				if !agg && p.FSize == 4 {
					size = 4
				}
				fc.xmmToRax(l.reg[i], size)
				a.movMemReg(disp+int32(8*i), rax)
			} else {
				a.movMemReg(disp+int32(8*i), l.reg[i])
			}
		}
	case agg:
		a.leaRegMem(rsi, int32(16+l.off))
		a.leaRegMem(rdi, disp)
		a.movRegImm(rcx, p.Size)
		a.b(0xF3, 0xA4)
	default:
		a.movRegMem(rax, int32(16+l.off))
		a.movMemReg(disp, rax)
	}
}

// saveVarargRegs stores the argument registers of a variadic function.
func (fc *fn) saveVarargRegs() {
	a := &fc.c.a
	if fc.win() {
		for i, r := range winGP {
			a.movMemReg(int32(16+8*i), r)
		}
		return
	}
	base := int32(-fc.saveArea)
	for i, r := range sysvGP {
		a.movMemReg(base+int32(8*i), r)
	}
	a.b(0x84, 0xC0) // test al, al
	a.b(0x74, 0x38) // jz skip (8 stores of 7 bytes)
	for i := 0; i < 8; i++ {
		a.movupsMemXmm(base+48+int32(16*i), i)
	}
}

// vaStart initialises a va_list whose object address is in.A.
func (fc *fn) vaStart(in *ir.Instr) {
	a := &fc.c.a
	fc.load(rax, in.A)
	if fc.win() {
		a.leaRegMem(rcx, int32(16+8*fc.namedPos))
		a.movBaseReg(rax, 0, rcx)
		return
	}
	a.b(0xC7, 0x00)
	a.i32(int32(8 * fc.namedGP))
	a.b(0xC7, 0x40, 0x04)
	a.i32(int32(48 + 16*fc.namedFP))
	a.leaRegMem(rcx, int32(16+fc.namedStack))
	a.movBaseReg(rax, 8, rcx)
	a.leaRegMem(rcx, int32(-fc.saveArea))
	a.movBaseReg(rax, 16, rcx)
}

// ret loads the result into its ABI registers and returns.
func (fc *fn) ret(in *ir.Instr) {
	a := &fc.c.a
	f := fc.f
	fc.load(rax, in.A)
	switch {
	case f.Ret.Float && !in.A.Imm:
		fc.toXmm(0, rax, f.Ret.FSize)
	case f.Ret.Size > 0 && !in.A.Imm && !retInMemory(fc.win(), f.Ret):
		if fc.win() {
			a.movRegBase(rax, rax, 0)
			break
		}
		a.movRegReg(rcx, rax)
		gp := []int{rax, rdx}
		gi, xi := 0, 0
		for i := 0; i < int((f.Ret.Size+7)/8); i++ {
			if f.Ret.Cls[i] == ir.ClassSSE {
				a.movqXmmBase(xi, rcx, int32(8*i))
				xi++
			} else {
				a.movRegBase(gp[gi], rcx, int32(8*i))
				gi++
			}
		}
	}
	fc.epilogue()
}
