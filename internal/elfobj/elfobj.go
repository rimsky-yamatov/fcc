// Package elfobj writes x86-64 ELF relocatable object files.
package elfobj

import (
	"bytes"
	"encoding/binary"
	"sort"

	"github.com/rimsky-yamatov/fcc/internal/link"
)

const (
	shtProgbits = 1
	shtSymtab   = 2
	shtStrtab   = 3
	shtRela     = 4
	shtNobits   = 8

	shfWrite    = 1
	shfAlloc    = 2
	shfExec     = 4
	shfInfoLink = 0x40

	secText = 1
	secData = 2
	secBss  = 3

	rX8664_64        = 1
	rX8664_PC32      = 2
	rX8664_PLT32     = 4
	rX8664_GOTPCRELX = 42
)

type strtab struct {
	buf bytes.Buffer
	idx map[string]uint32
}

func newStrtab() *strtab {
	s := &strtab{idx: map[string]uint32{}}
	s.buf.WriteByte(0)
	return s
}

func (s *strtab) add(name string) uint32 {
	if name == "" {
		return 0
	}
	if i, ok := s.idx[name]; ok {
		return i
	}
	i := uint32(s.buf.Len())
	s.buf.WriteString(name)
	s.buf.WriteByte(0)
	s.idx[name] = i
	return i
}

type symbol struct {
	name  string
	shndx uint16
	value uint64
	info  byte
}

func alignUp(n, a int64) int64 { return (n + a - 1) / a * a }

// Write converts the image into an object file.
func Write(img *link.Image) []byte {
	// symbols: locals first, then globals (defined and undefined)
	var locals, globals []symbol
	names := func(m map[string]int64) []string {
		var out []string
		for n := range m {
			out = append(out, n)
		}
		sort.Strings(out)
		return out
	}
	add := func(name string, shndx uint16, val int64, typ byte) {
		if img.Local[name] {
			locals = append(locals, symbol{name, shndx, uint64(val), 0<<4 | typ})
		} else {
			globals = append(globals, symbol{name, shndx, uint64(val), 1<<4 | typ})
		}
	}
	for _, n := range names(img.TextSyms) {
		add(n, secText, img.TextSyms[n], 2) // STT_FUNC
	}
	for _, n := range names(img.DataSyms) {
		off := img.DataSyms[n]
		if off >= img.BSSStart && img.BSS > 0 && off >= int64(len(img.Data)) {
			add(n, secBss, off-img.BSSStart, 1)
		} else {
			add(n, secData, off, 1)
		}
	}
	defined := map[string]bool{}
	for _, s := range locals {
		defined[s.name] = true
	}
	for _, s := range globals {
		defined[s.name] = true
	}
	var undefined []string
	seen := map[string]bool{}
	for _, r := range img.Relocs {
		if !defined[r.Sym] && !seen[r.Sym] {
			seen[r.Sym] = true
			undefined = append(undefined, r.Sym)
		}
	}
	sort.Strings(undefined)
	for _, n := range undefined {
		globals = append(globals, symbol{n, 0, 0, 1<<4 | 0})
	}

	str := newStrtab()
	var symtab bytes.Buffer
	le := binary.LittleEndian
	symIndex := map[string]uint32{}
	writeSym := func(s symbol) {
		binary.Write(&symtab, le, str.add(s.name))
		symtab.WriteByte(s.info)
		symtab.WriteByte(0)
		binary.Write(&symtab, le, s.shndx)
		binary.Write(&symtab, le, s.value)
		binary.Write(&symtab, le, uint64(0))
	}
	symtab.Write(make([]byte, 24))
	n := uint32(1)
	for _, s := range locals {
		writeSym(s)
		symIndex[s.name] = n
		n++
	}
	firstGlobal := n
	for _, s := range globals {
		writeSym(s)
		symIndex[s.name] = n
		n++
	}

	var relaText, relaData bytes.Buffer
	for _, r := range img.Relocs {
		var typ uint32
		addend := r.Addend
		switch r.Kind {
		case link.Abs64:
			typ = rX8664_64
		case link.PLT32:
			typ, addend = rX8664_PLT32, addend-4
		case link.GOTPCREL:
			typ, addend = rX8664_GOTPCRELX, addend-4
		default:
			typ, addend = rX8664_PC32, addend-4
		}
		buf := &relaText
		if r.Sect == link.Data {
			buf = &relaData
		}
		binary.Write(buf, le, uint64(r.Off))
		binary.Write(buf, le, uint64(symIndex[r.Sym])<<32|uint64(typ))
		binary.Write(buf, le, addend)
	}

	shstr := newStrtab()
	type section struct {
		name           string
		typ            uint32
		flags          uint64
		data           []byte
		size           uint64
		link, info     uint32
		align, entsize uint64
	}
	bssSize := uint64(0)
	if img.BSS > 0 {
		bssSize = uint64(img.DataSize() - img.BSSStart)
	}
	secs := []section{
		{},
		{".text", shtProgbits, shfAlloc | shfExec, img.Text, uint64(len(img.Text)), 0, 0, 16, 0},
		{".data", shtProgbits, shfAlloc | shfWrite, img.Data, uint64(len(img.Data)), 0, 0, 16, 0},
		{".bss", shtNobits, shfAlloc | shfWrite, nil, bssSize, 0, 0, 16, 0},
		{".rela.text", shtRela, shfInfoLink, relaText.Bytes(), uint64(relaText.Len()), 6, secText, 8, 24},
		{".rela.data", shtRela, shfInfoLink, relaData.Bytes(), uint64(relaData.Len()), 6, secData, 8, 24},
		{".symtab", shtSymtab, 0, symtab.Bytes(), uint64(symtab.Len()), 7, firstGlobal, 8, 24},
		{".strtab", shtStrtab, 0, str.buf.Bytes(), uint64(str.buf.Len()), 0, 0, 1, 0},
		{".shstrtab", shtStrtab, 0, nil, 0, 0, 0, 1, 0},
		{".note.GNU-stack", shtProgbits, 0, nil, 0, 0, 0, 1, 0},
	}
	for i := range secs {
		shstr.add(secs[i].name)
	}
	secs[8].data = shstr.buf.Bytes()
	secs[8].size = uint64(shstr.buf.Len())

	var out bytes.Buffer
	out.Write(make([]byte, 64)) // header, filled in below
	offsets := make([]uint64, len(secs))
	for i := 1; i < len(secs); i++ {
		s := &secs[i]
		out.Write(make([]byte, alignUp(int64(out.Len()), int64(s.align))-int64(out.Len())))
		offsets[i] = uint64(out.Len())
		if s.typ != shtNobits {
			out.Write(s.data)
		}
	}
	out.Write(make([]byte, alignUp(int64(out.Len()), 8)-int64(out.Len())))
	shoff := uint64(out.Len())
	for i, s := range secs {
		binary.Write(&out, le, shstr.add(s.name))
		binary.Write(&out, le, s.typ)
		binary.Write(&out, le, s.flags)
		binary.Write(&out, le, uint64(0))
		binary.Write(&out, le, offsets[i])
		binary.Write(&out, le, s.size)
		binary.Write(&out, le, s.link)
		binary.Write(&out, le, s.info)
		binary.Write(&out, le, s.align)
		binary.Write(&out, le, s.entsize)
	}
	b := out.Bytes()
	copy(b, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1, 0})
	le.PutUint16(b[16:], 1)  // ET_REL
	le.PutUint16(b[18:], 62) // EM_X86_64
	le.PutUint32(b[20:], 1)
	le.PutUint64(b[40:], shoff)
	le.PutUint16(b[52:], 64)
	le.PutUint16(b[58:], 64)
	le.PutUint16(b[60:], uint16(len(secs)))
	le.PutUint16(b[62:], 8) // shstrndx
	return b
}
