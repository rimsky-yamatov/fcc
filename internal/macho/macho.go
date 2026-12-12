// Package macho writes static x86-64 Mach-O executables.
package macho

import (
	"bytes"
	"encoding/binary"

	"github.com/rimsky-yamatov/fcc/internal/link"
)

const (
	imageBase = 0x100000000
	pageSize  = 0x1000

	mhMagic64      = 0xFEEDFACF
	cpuTypeX86_64  = 0x01000007
	cpuSubtypeAll  = 3
	mhExecute      = 2
	mhNoUndefs     = 1
	lcSegment64    = 0x19
	lcUnixThread   = 0x5
	x86ThreadState = 4
)

func alignUp(n, a uint64) uint64 { return (n + a - 1) / a * a }

func name16(s string) [16]byte {
	var b [16]byte
	copy(b[:], s)
	return b
}

// Write resolves img and returns the executable. The program is linked at a
// fixed address and started through LC_UNIXTHREAD, so no dynamic loader is
// involved.
func Write(img *link.Image) ([]byte, error) {
	hasData := img.DataSize() > 0
	ncmds := 3 // PAGEZERO, TEXT, UNIXTHREAD
	sizeofcmds := 72 + (72 + 80) + 8 + 8 + 168
	dataSects := 0
	if hasData {
		ncmds++
		dataSects = 1
		if img.BSS > 0 {
			dataSects = 2
		}
		sizeofcmds += 72 + 80*dataSects
	}
	hdr := 32 + sizeofcmds
	textOff := alignUp(uint64(hdr), 16)
	textSegSize := alignUp(textOff+uint64(len(img.Text)), pageSize)
	textVA := imageBase + textOff
	dataSegVA := imageBase + textSegSize
	if err := img.Apply(textVA, dataSegVA, nil); err != nil {
		return nil, err
	}

	var out bytes.Buffer
	le := binary.LittleEndian
	w := func(v any) { binary.Write(&out, le, v) }

	w(uint32(mhMagic64))
	w(uint32(cpuTypeX86_64))
	w(uint32(cpuSubtypeAll))
	w(uint32(mhExecute))
	w(uint32(ncmds))
	w(uint32(sizeofcmds))
	w(uint32(mhNoUndefs))
	w(uint32(0))

	segment := func(name string, vmaddr, vmsize, fileoff, filesize uint64, maxprot, initprot uint32, nsects int) {
		w(uint32(lcSegment64))
		w(uint32(72 + 80*nsects))
		n := name16(name)
		out.Write(n[:])
		w(vmaddr)
		w(vmsize)
		w(fileoff)
		w(filesize)
		w(maxprot)
		w(initprot)
		w(uint32(nsects))
		w(uint32(0))
	}
	section := func(sect, seg string, addr, size uint64, off uint32, align uint32, flags uint32) {
		a, b := name16(sect), name16(seg)
		out.Write(a[:])
		out.Write(b[:])
		w(addr)
		w(size)
		w(off)
		w(align)
		w(uint32(0))
		w(uint32(0))
		w(flags)
		w(uint32(0))
		w(uint32(0))
		w(uint32(0))
	}

	segment("__PAGEZERO", 0, imageBase, 0, 0, 0, 0, 0)
	segment("__TEXT", imageBase, textSegSize, 0, textSegSize, 5, 5, 1)
	section("__text", "__TEXT", textVA, uint64(len(img.Text)), uint32(textOff), 4, 0x80000400)
	var dataFileSize uint64
	if hasData {
		dataFileSize = alignUp(uint64(len(img.Data)), pageSize)
		segment("__DATA", dataSegVA, alignUp(uint64(img.DataSize()), pageSize), textSegSize, dataFileSize, 3, 3, dataSects)
		section("__data", "__DATA", dataSegVA, uint64(len(img.Data)), uint32(textSegSize), 4, 0)
		if img.BSS > 0 {
			section("__bss", "__DATA", dataSegVA+uint64(len(img.Data)), uint64(img.BSS), 0, 4, 1)
		}
	}

	w(uint32(lcUnixThread))
	w(uint32(8 + 8 + 168))
	w(uint32(x86ThreadState))
	w(uint32(42))
	regs := make([]uint64, 21)
	regs[16] = textVA + uint64(img.Entry)
	for _, r := range regs {
		w(r)
	}

	for uint64(out.Len()) < textOff {
		out.WriteByte(0)
	}
	out.Write(img.Text)
	if hasData {
		for uint64(out.Len()) < textSegSize {
			out.WriteByte(0)
		}
		out.Write(img.Data)
		for uint64(out.Len()) < textSegSize+dataFileSize {
			out.WriteByte(0)
		}
	} else {
		for uint64(out.Len()) < textSegSize {
			out.WriteByte(0)
		}
	}
	return out.Bytes(), nil
}
