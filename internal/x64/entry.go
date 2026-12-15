package x64

import "github.com/rimsky-yamatov/fcc/internal/link"

const startSym = "__fcc_start"

// emitEntry writes the process entry stub. It adapts the operating system's
// initial state to a call of __fcc_start(argc, argv) and then terminates the
// process in case that function returns.
func (c *cg) emitEntry() {
	a := &c.a
	c.img.TextSyms["__fcc_entry"] = int64(a.pos())
	c.img.Entry = int64(a.pos())
	switch c.opt.OS {
	case "windows":
		a.b(0x48, 0x83, 0xE4, 0xF0) // and rsp, -16
		a.b(0x48, 0x83, 0xEC, 0x20) // sub rsp, 32 (shadow space)
		a.b(0x31, 0xC9, 0x31, 0xD2) // xor ecx, ecx; xor edx, edx
		c.callStart()
		a.b(0xCC)
	default:
		a.b(0x48, 0x8B, 0x3C, 0x24)       // mov rdi, [rsp]      (argc)
		a.b(0x48, 0x8D, 0x74, 0x24, 0x08) // lea rsi, [rsp+8]    (argv)
		a.b(0x48, 0x83, 0xE4, 0xF0)       // and rsp, -16
		c.callStart()
		a.b(0x89, 0xC7) // mov edi, eax
		if c.opt.OS == "darwin" {
			a.b(0xB8, 0x01, 0x00, 0x00, 0x02) // mov eax, 0x2000001
		} else {
			a.b(0xB8, 0x3C, 0x00, 0x00, 0x00) // mov eax, 60
		}
		a.b(0x0F, 0x05)
	}
}

func (c *cg) callStart() {
	a := &c.a
	a.b(0xE8)
	c.img.Relocs = append(c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: startSym, Kind: c.relCall()})
	a.i32(0)
}
