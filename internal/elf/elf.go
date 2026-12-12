// Package elf writes static x86-64 ELF executables.
package elf

import (
	"bytes"
	"encoding/binary"

	"github.com/rimsky-yamatov/fcc/internal/link"
)

// DefaultBase is the default load address.
const DefaultBase = 0x400000

const (
	pageSize  = 0x1000
	ehdrSize  = 64
	phdrSize  = 56
	ptLoad    = 1
	ptGnuStk  = 0x6474e551
	pfX       = 1
	pfW       = 2
	pfR       = 4
	headerPad = pageSize
)

func alignUp(n, a uint64) uint64 { return (n + a - 1) / a * a }

type phdr struct {
	typ, flags                    uint32
	off, vaddr, filesz, memsz, al uint64
}

// Write resolves img at base and returns the executable file contents.
func Write(img *link.Image, base uint64) ([]byte, error) {
	if base == 0 {
		base = DefaultBase
	}
	textOff := uint64(headerPad)
	textVA := base + textOff
	dataOff := alignUp(textOff+uint64(len(img.Text)), pageSize)
	dataVA := base + dataOff
	if err := img.Apply(textVA, dataVA, nil); err != nil {
		return nil, err
	}
	phs := []phdr{{ptLoad, pfR | pfX, 0, base, textOff + uint64(len(img.Text)), textOff + uint64(len(img.Text)), pageSize}}
	if img.DataSize() > 0 {
		phs = append(phs, phdr{ptLoad, pfR | pfW, dataOff, dataVA, uint64(len(img.Data)), uint64(img.DataSize()), pageSize})
	}
	phs = append(phs, phdr{typ: ptGnuStk, flags: pfR | pfW, al: 16})

	var out bytes.Buffer
	le := binary.LittleEndian
	ident := [16]byte{0x7f, 'E', 'L', 'F', 2, 1, 1, 0}
	out.Write(ident[:])
	w := func(v any) { binary.Write(&out, le, v) }
	w(uint16(2))  // ET_EXEC
	w(uint16(62)) // EM_X86_64
	w(uint32(1))
	w(textVA + uint64(img.Entry))
	w(uint64(ehdrSize)) // e_phoff
	w(uint64(0))        // e_shoff
	w(uint32(0))
	w(uint16(ehdrSize))
	w(uint16(phdrSize))
	w(uint16(len(phs)))
	w(uint16(64)) // e_shentsize
	w(uint16(0))
	w(uint16(0))
	for _, p := range phs {
		w(p.typ)
		w(p.flags)
		w(p.off)
		w(p.vaddr)
		w(p.vaddr)
		w(p.filesz)
		w(p.memsz)
		w(p.al)
	}
	for uint64(out.Len()) < textOff {
		out.WriteByte(0)
	}
	out.Write(img.Text)
	if img.DataSize() > 0 {
		for uint64(out.Len()) < dataOff {
			out.WriteByte(0)
		}
		out.Write(img.Data)
	}
	return out.Bytes(), nil
}
