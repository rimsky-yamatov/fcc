package x64

import (
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/link"
)

// Options controls code generation.
type Options struct {
	// OS is "linux", "windows" or "darwin".
	OS string
	// Freestanding omits the start-up stub; Entry names the entry symbol.
	Freestanding bool
	Entry        string
	// Object produces a relocatable image: no start-up code and every
	// reference to an undefined symbol is left to the linker.
	Object bool
}

type cg struct {
	obj     bool // relocatable object output
	defined map[string]bool
	a       asm
	opt     Options
	mod     *ir.Module
	img     *link.Image
	imports map[string]bool
}

type fixup struct {
	pos int
	lbl int
}

type fn struct {
	c       *cg
	f       *ir.Func
	slotOff []int64
	regBase int64
	frame   int64
	labels  map[int]int
	fixups  []fixup

	homeEnd    int64 // frame offset of the end of the parameter home area
	retBuf     int64 // frame offset of the buffer for register-returned aggregates
	saveArea   int64 // frame offset of the System V register save area
	namedGP    int
	namedFP    int
	namedStack int64
	namedPos   int
}

func newFn(c *cg, f *ir.Func) *fn {
	fc := &fn{c: c, f: f, labels: map[int]int{}}
	var cur int64
	if c.opt.OS == "windows" {
		cur = 16 // rsi and rdi are callee-saved in the Microsoft x64 convention
	}
	for _, s := range f.Slots {
		cur = alignUp(cur+s.Size, s.Align)
		fc.slotOff = append(fc.slotOff, cur)
	}
	cur = alignUp(cur, 8)
	cur = alignUp(cur+f.ParamBytes, 8)
	fc.homeEnd = cur
	if f.Ret.Size > 0 && !retInMemory(c.opt.OS == "windows", f.Ret) {
		cur = alignUp(cur+16, 16)
		fc.retBuf = cur
	}
	if f.Variadic && c.opt.OS != "windows" {
		cur = alignUp(cur+176, 16)
		fc.saveArea = cur
	}
	fc.regBase = alignUp(cur, 8)
	fc.frame = alignUp(fc.regBase+8*int64(f.NRegs)+8, 16)
	return fc
}

func alignUp(n, a int64) int64 {
	if a <= 1 {
		return n
	}
	return (n + a - 1) / a * a
}

func (fc *fn) regDisp(r ir.Reg) int32 { return int32(-(fc.regBase + 8*int64(r))) }

func (fc *fn) slotDisp(idx int) int32 { return int32(-fc.slotOff[idx-1]) }

// load puts an operand into a machine register.
func (fc *fn) load(reg int, v ir.Val) {
	if v.Imm {
		fc.c.a.movRegImm(reg, v.N)
		return
	}
	fc.c.a.movRegMem(reg, fc.regDisp(v.R))
}

func (fc *fn) store(dst ir.Reg, reg int) {
	if dst != 0 {
		fc.c.a.movMemReg(fc.regDisp(dst), reg)
	}
}

func (fc *fn) prologue() {
	a := &fc.c.a
	a.b(0x55)             // push rbp
	a.b(0x48, 0x89, 0xE5) // mov rbp, rsp
	for off := int64(4096); off < fc.frame; off += 4096 {
		a.b(0x85, 0x84, 0x24) // test [rsp-off], eax
		a.i32(int32(-off))
	}
	a.subRspImm(int32(fc.frame))
	if fc.win() {
		a.movMemReg(-8, rsi)
		a.movMemReg(-16, rdi)
	}
	fc.homeParams()
}

func (fc *fn) epilogue() {
	if fc.win() {
		fc.c.a.movRegMem(rsi, -8)
		fc.c.a.movRegMem(rdi, -16)
	}
	fc.c.a.b(0xC9, 0xC3) // leave; ret
}
