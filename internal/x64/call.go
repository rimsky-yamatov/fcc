package x64

import (
	"fmt"

	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/link"
)

func (fc *fn) win() bool { return fc.c.opt.OS == "windows" }

// call emits a call following the C calling convention of the target:
// System V AMD64 (Linux, macOS) or Microsoft x64 (Windows).
func (fc *fn) call(in *ir.Instr) error {
	a := &fc.c.a
	win := fc.win()
	if in.Import && !win {
		return fmt.Errorf("imported function '%s' is only available for the windows target", in.Sym)
	}
	retMem := retInMemory(win, in.Ret)
	retReg := in.Ret.Size > 0 && !retMem

	type item struct {
		arg ir.Arg
		loc loc
		ptr bool
	}
	var items []item
	st := &argState{win: win}
	for _, arg := range in.Args {
		if arg.Hidden && retReg {
			continue
		}
		p := arg.Param
		isPtr := arg.Hidden
		items = append(items, item{arg: arg, loc: st.place(p, isPtr), ptr: isPtr})
	}

	// size of the outgoing area
	var stackBytes, copyBytes int64
	if win {
		stackBytes = 32
		if n := int64(len(items)) - 4; n > 0 {
			stackBytes += 8 * n
		}
		for _, it := range items {
			if it.loc.byPtr {
				copyBytes += alignUp(it.arg.Size, 16)
			}
		}
	} else {
		stackBytes = st.stack
	}
	total := alignUp(stackBytes+copyBytes, 16)
	a.subRspImm(int32(total))

	// stack arguments and Windows copies
	copyOff := stackBytes
	for _, it := range items {
		l := it.loc
		agg := it.arg.Size > 0 && !it.ptr
		switch {
		case l.byPtr:
			fc.load(rsi, it.arg.V)
			a.leaRspDisp(rdi, int32(copyOff))
			a.movRegImm(rcx, it.arg.Size)
			a.b(0xF3, 0xA4)
			if l.kind == locStack {
				a.leaRspDisp(rax, int32(copyOff))
				a.storeRspDisp(int32(l.off), rax)
			}
			copyOff += alignUp(it.arg.Size, 16)
		case l.kind == locStack && agg:
			fc.load(rsi, it.arg.V)
			a.leaRspDisp(rdi, int32(l.off))
			a.movRegImm(rcx, it.arg.Size)
			a.b(0xF3, 0xA4)
		case l.kind == locStack:
			fc.load(rax, it.arg.V)
			a.storeRspDisp(int32(l.off), rax)
		}
	}

	// indirect target first: r11 is not an argument register
	if !in.Direct && !in.Import {
		fc.load(r11, in.A)
	}

	// register arguments
	nxmm := 0
	copyOff = stackBytes
	for _, it := range items {
		l := it.loc
		agg := it.arg.Size > 0 && !it.ptr
		if l.byPtr {
			if l.kind == locReg {
				a.leaRspDisp(l.reg[0], int32(copyOff))
			}
			copyOff += alignUp(it.arg.Size, 16)
			continue
		}
		if l.kind != locReg {
			continue
		}
		switch {
		case agg:
			fc.load(rax, it.arg.V)
			for i := 0; i < l.n; i++ {
				if l.sse[i] {
					a.movqXmmBase(l.reg[i], rax, int32(8*i))
					nxmm++
				} else {
					a.movRegBase(l.reg[i], rax, int32(8*i))
				}
			}
		case l.sse[0]:
			fc.load(rax, it.arg.V)
			fc.toXmm(l.reg[0], rax, it.arg.FSize)
			nxmm++
			if win && in.Variadic {
				a.movRegReg(winGP[l.pos], rax)
			}
		default:
			fc.load(l.reg[0], it.arg.V)
		}
	}
	if !win && in.Variadic {
		a.movRegImm(rax, int64(nxmm))
	}

	switch {
	case in.Import:
		fc.c.imports[in.Sym] = true
		a.b(0xFF, 0x15) // call [rip+disp32]
		fc.c.img.Relocs = append(fc.c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: link.ImpPrefix + in.Sym, Kind: fc.c.relCall()})
		a.i32(0)
	case in.Direct:
		a.b(0xE8)
		fc.c.img.Relocs = append(fc.c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: in.Sym, Kind: fc.c.relCall()})
		a.i32(0)
	default:
		a.b(0x41, 0xFF, 0xD3) // call r11
	}
	a.addRspImm(int32(total))

	// results
	switch {
	case in.Ret.Float:
		fc.fromXmm0(in.Ret.FSize)
		fc.store(in.Dst, rax)
	case retReg:
		// the hidden argument still names the result buffer
		for _, arg := range in.Args {
			if !arg.Hidden {
				continue
			}
			fc.load(rcx, arg.V)
			fc.storeResultRegs(in.Ret)
		}
		fc.store(in.Dst, rax)
	default:
		fc.store(in.Dst, rax)
	}
	return nil
}

// storeResultRegs writes the returned registers into [rcx].
func (fc *fn) storeResultRegs(r ir.Param) {
	a := &fc.c.a
	if fc.win() {
		a.movBaseReg(rcx, 0, rax)
		return
	}
	gp := []int{rax, rdx}
	gi, xi := 0, 0
	for i := 0; i < int((r.Size+7)/8); i++ {
		if r.Cls[i] == ir.ClassSSE {
			a.movqBaseXmm(rcx, int32(8*i), xi)
			xi++
		} else {
			a.movBaseReg(rcx, int32(8*i), gp[gi])
			gi++
		}
	}
}

var syscallRegs = []int{rdi, rsi, rdx, r10, r8, r9}

func (fc *fn) syscall(in *ir.Instr) {
	a := &fc.c.a
	for i, arg := range in.Args {
		if i == 0 {
			fc.load(rax, arg.V)
		} else {
			fc.load(syscallRegs[i-1], arg.V)
		}
	}
	a.b(0x0F, 0x05)
	fc.store(in.Dst, rax)
}
