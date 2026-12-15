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
}

type cg struct {
	obj     bool // relocatable object output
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
}

func newFn(c *cg, f *ir.Func) *fn {
	fc := &fn{c: c, f: f, labels: map[int]int{}}
	var cur int64
	for _, s := range f.Slots {
		cur = alignUp(cur+s.Size, s.Align)
		fc.slotOff = append(fc.slotOff, cur)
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
}

func (fc *fn) epilogue() {
	fc.c.a.b(0xC9, 0xC3) // leave; ret
}
