package x64

import (
	"fmt"

	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/link"
)

// call emits a call. Internal functions receive every argument in an 8-byte
// stack slot (pushed right to left, cdecl style); imported functions use the
// Microsoft x64 convention.
func (fc *fn) call(in *ir.Instr) error {
	if in.Import {
		return fc.callImport(in)
	}
	a := &fc.c.a
	var slots int64
	for _, arg := range in.Args {
		if arg.Size > 0 {
			slots += alignUp(arg.Size, 8) / 8
		} else {
			slots++
		}
	}
	total := alignUp(slots*8, 16)
	a.subRspImm(int32(total))
	var off int64
	for _, arg := range in.Args {
		if arg.Size > 0 {
			fc.load(rsi, arg.V)
			a.leaRspDisp(rdi, int32(off))
			a.movRegImm(rcx, arg.Size)
			a.b(0xF3, 0xA4)
			off += alignUp(arg.Size, 8)
			continue
		}
		fc.load(rax, arg.V)
		a.storeRspDisp(int32(off), rax)
		off += 8
	}
	if in.Direct {
		a.b(0xE8)
		fc.c.img.Relocs = append(fc.c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: in.Sym, Kind: link.Rel32})
		a.i32(0)
	} else {
		fc.load(rax, in.A)
		a.b(0xFF, 0xD0) // call rax
	}
	a.addRspImm(int32(total))
	fc.store(in.Dst, rax)
	return nil
}

var msArgRegs = []int{rcx, rdx, r8, r9}

func (fc *fn) callImport(in *ir.Instr) error {
	if fc.c.opt.OS != "windows" {
		return fmt.Errorf("imported function '%s' is only available for the windows target", in.Sym)
	}
	a := &fc.c.a
	for _, arg := range in.Args {
		if arg.Size > 0 {
			return fmt.Errorf("aggregate argument passed to imported function '%s'", in.Sym)
		}
	}
	extra := int64(0)
	if len(in.Args) > 4 {
		extra = int64(len(in.Args)-4) * 8
	}
	total := alignUp(32+extra, 16)
	a.subRspImm(int32(total))
	for i := 4; i < len(in.Args); i++ {
		fc.load(rax, in.Args[i].V)
		a.storeRspDisp(int32(32+8*(i-4)), rax)
	}
	for i := 0; i < len(in.Args) && i < 4; i++ {
		fc.load(msArgRegs[i], in.Args[i].V)
	}
	fc.c.imports[in.Sym] = true
	a.b(0xFF, 0x15) // call [rip+disp32]
	fc.c.img.Relocs = append(fc.c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: link.ImpPrefix + in.Sym, Kind: link.Rel32})
	a.i32(0)
	a.addRspImm(int32(total))
	fc.store(in.Dst, rax)
	return nil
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
