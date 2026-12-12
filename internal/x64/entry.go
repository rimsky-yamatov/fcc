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
		a.b(0x6A, 0x00, 0x6A, 0x00) // push 0; push 0  (argc, argv)
		c.callStart()
		a.b(0xCC)
	default:
		a.b(0x48, 0x89, 0xE0)       // mov rax, rsp
		a.b(0x48, 0x83, 0xE4, 0xF0) // and rsp, -16
		a.b(0x48, 0x8D, 0x48, 0x08) // lea rcx, [rax+8]
		a.b(0x51)                   // push rcx        (argv)
		a.b(0xFF, 0x30)             // push qword [rax] (argc)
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
	c.img.Relocs = append(c.img.Relocs, link.Reloc{Sect: link.Text, Off: int64(a.pos()), Sym: startSym, Kind: link.Rel32})
	a.i32(0)
}
