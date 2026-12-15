package x64

import (
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/link"
)

// extRax sign- or zero-extends the low size bytes of rax into rax.
func (fc *fn) extRax(size int64, signed bool) {
	a := &fc.c.a
	switch {
	case size == 1 && signed:
		a.b(0x48, 0x0F, 0xBE, 0xC0)
	case size == 1:
		a.b(0x0F, 0xB6, 0xC0)
	case size == 2 && signed:
		a.b(0x48, 0x0F, 0xBF, 0xC0)
	case size == 2:
		a.b(0x0F, 0xB7, 0xC0)
	case size == 4 && signed:
		a.b(0x48, 0x63, 0xC0)
	case size == 4:
		a.b(0x89, 0xC0)
	}
}

// loadFromRcx reads size bytes at [rcx] into rax.
func (fc *fn) loadFromRcx(size int64, signed bool) {
	a := &fc.c.a
	switch {
	case size == 1 && signed:
		a.b(0x48, 0x0F, 0xBE, 0x01)
	case size == 1:
		a.b(0x0F, 0xB6, 0x01)
	case size == 2 && signed:
		a.b(0x48, 0x0F, 0xBF, 0x01)
	case size == 2:
		a.b(0x0F, 0xB7, 0x01)
	case size == 4 && signed:
		a.b(0x48, 0x63, 0x01)
	case size == 4:
		a.b(0x8B, 0x01)
	default:
		a.b(0x48, 0x8B, 0x01)
	}
}

// globalAddr materialises the address of a global, function or import.
func (fc *fn) globalAddr(in *ir.Instr) {
	a := &fc.c.a
	if _, ok := fc.c.mod.Imports[in.Sym]; ok {
		fc.c.imports[in.Sym] = true
		a.b(0x48, 0x8B, 0x05) // mov rax, [rip+disp32] (IAT slot)
		fc.c.img.Relocs = append(fc.c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: link.ImpPrefix + in.Sym, Kind: link.Rel32})
		a.i32(0)
	} else if fc.c.obj && !fc.c.isDefined(in.Sym) {
		a.b(0x48, 0x8B, 0x05) // mov rax, [rip+disp32] (GOT slot)
		fc.c.img.Relocs = append(fc.c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: in.Sym, Kind: link.GOTPCREL})
		a.i32(0)
	} else {
		a.b(0x48, 0x8D, 0x05) // lea rax, [rip+disp32]
		fc.c.img.Relocs = append(fc.c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: in.Sym, Addend: in.A.N, Kind: link.Rel32})
		a.i32(0)
	}
	fc.store(in.Dst, rax)
}

// alloca reserves in.A bytes (rounded up to 16) on the stack, touching every
// page on the way so that guard pages are hit in order.
func (fc *fn) alloca(in *ir.Instr) {
	a := &fc.c.a
	fc.load(rax, in.A)
	a.b(0x48, 0x83, 0xC0, 0x0F)                   // add rax, 15
	a.b(0x48, 0x83, 0xE0, 0xF0)                   // and rax, -16
	a.b(0x48, 0x3D, 0x00, 0x10, 0x00, 0x00)       // loop: cmp rax, 4096
	a.b(0x72, 0x12)                               // jb done
	a.b(0x48, 0x81, 0xEC, 0x00, 0x10, 0x00, 0x00) // sub rsp, 4096
	a.b(0x85, 0x24, 0x24)                         // test [rsp], esp
	a.b(0x48, 0x2D, 0x00, 0x10, 0x00, 0x00)       // sub rax, 4096
	a.b(0xEB, 0xE6)                               // jmp loop
	a.b(0x48, 0x29, 0xC4)                         // done: sub rsp, rax
	a.b(0x48, 0x89, 0xE0)                         // mov rax, rsp
	fc.store(in.Dst, rax)
}

func (c *cg) isDefined(sym string) bool {
	if c.defined == nil {
		c.defined = map[string]bool{}
		for _, f := range c.mod.Funcs {
			c.defined[f.Name] = true
		}
		for _, g := range c.mod.Globals {
			c.defined[g.Name] = true
		}
	}
	return c.defined[sym]
}
