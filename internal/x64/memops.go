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
	} else {
		a.b(0x48, 0x8D, 0x05) // lea rax, [rip+disp32]
		fc.c.img.Relocs = append(fc.c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: in.Sym, Addend: in.A.N, Kind: link.Rel32})
		a.i32(0)
	}
	fc.store(in.Dst, rax)
}
