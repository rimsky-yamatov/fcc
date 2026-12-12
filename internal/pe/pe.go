// Package pe writes x86-64 Windows PE32+ executables.
package pe

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"github.com/rimsky-yamatov/fcc/internal/link"
)

const (
	imageBase   = 0x140000000
	sectionAlgn = 0x1000
	fileAlgn    = 0x200
)

func alignUp(n, a uint32) uint32 { return (n + a - 1) / a * a }

type section struct {
	name    string
	rva     uint32
	vsize   uint32
	raw     []byte
	flags   uint32
	rawOff  uint32
	rawSize uint32
}

// Write resolves img and returns a console-subsystem PE32+ executable.
func Write(img *link.Image) ([]byte, error) {
	var secs []*section
	rva := uint32(sectionAlgn)
	text := &section{name: ".text", rva: rva, vsize: uint32(len(img.Text)), raw: img.Text, flags: 0x60000020}
	secs = append(secs, text)
	rva += alignUp(text.vsize, sectionAlgn)

	var data *section
	if img.DataSize() > 0 {
		data = &section{name: ".data", rva: rva, vsize: uint32(img.DataSize()), raw: img.Data, flags: 0xC0000040}
		secs = append(secs, data)
		rva += alignUp(data.vsize, sectionAlgn)
	}
	var id *idata
	var idSec *section
	if len(img.Imports) > 0 {
		id = buildImports(img.Imports, rva)
		idSec = &section{name: ".idata", rva: rva, vsize: uint32(len(id.data)), raw: id.data, flags: 0xC0000040}
		secs = append(secs, idSec)
		rva += alignUp(idSec.vsize, sectionAlgn)
	}
	sizeOfImage := rva

	hdrSize := alignUp(0x40+4+20+240+uint32(40*len(secs)), fileAlgn)
	off := hdrSize
	for _, s := range secs {
		s.rawSize = alignUp(uint32(len(s.raw)), fileAlgn)
		if len(s.raw) == 0 {
			s.rawSize = 0
		}
		s.rawOff = off
		if s.rawSize == 0 {
			s.rawOff = 0
		}
		off += s.rawSize
	}

	dataRVA := uint32(0)
	if data != nil {
		dataRVA = data.rva
	}
	iat := func(name string) (uint64, bool) {
		if id == nil {
			return 0, false
		}
		o, ok := id.slot[name]
		return imageBase + uint64(idSec.rva+o), ok
	}
	if err := img.Apply(imageBase+uint64(text.rva), imageBase+uint64(dataRVA), iat); err != nil {
		return nil, err
	}

	var sizeOfCode, sizeOfInit, sizeOfUninit uint32
	sizeOfCode = text.rawSize
	if data != nil {
		sizeOfInit += data.rawSize
		if data.vsize > uint32(len(data.raw)) {
			sizeOfUninit = data.vsize - uint32(len(data.raw))
		}
	}
	if idSec != nil {
		sizeOfInit += idSec.rawSize
	}

	var out bytes.Buffer
	le := binary.LittleEndian
	w := func(v any) { binary.Write(&out, le, v) }

	dos := make([]byte, 0x40)
	dos[0], dos[1] = 'M', 'Z'
	le.PutUint32(dos[0x3C:], 0x40)
	out.Write(dos)
	out.WriteString("PE\x00\x00")
	w(uint16(0x8664))
	w(uint16(len(secs)))
	w(uint32(0))
	w(uint32(0))
	w(uint32(0))
	w(uint16(240))
	w(uint16(0x0023)) // executable, large address aware, relocations stripped

	w(uint16(0x20B))
	w(uint8(14))
	w(uint8(0))
	w(sizeOfCode)
	w(sizeOfInit)
	w(sizeOfUninit)
	w(text.rva + uint32(img.Entry))
	w(text.rva)
	w(uint64(imageBase))
	w(uint32(sectionAlgn))
	w(uint32(fileAlgn))
	w(uint16(6))
	w(uint16(0))
	w(uint16(0))
	w(uint16(0))
	w(uint16(6))
	w(uint16(0))
	w(uint32(0))
	w(sizeOfImage)
	w(hdrSize)
	w(uint32(0))
	w(uint16(3)) // console
	w(uint16(0x8100))
	w(uint64(0x100000))
	w(uint64(0x1000))
	w(uint64(0x100000))
	w(uint64(0x1000))
	w(uint32(0))
	w(uint32(16))
	dirs := make([][2]uint32, 16)
	if id != nil {
		dirs[1] = [2]uint32{idSec.rva, id.dirSize}
		dirs[12] = [2]uint32{idSec.rva + id.iatStart, id.iatEnd - id.iatStart}
	}
	for _, d := range dirs {
		w(d[0])
		w(d[1])
	}
	for _, s := range secs {
		var nm [8]byte
		copy(nm[:], s.name)
		out.Write(nm[:])
		w(s.vsize)
		w(s.rva)
		w(s.rawSize)
		w(s.rawOff)
		w(uint32(0))
		w(uint32(0))
		w(uint16(0))
		w(uint16(0))
		w(s.flags)
	}
	if uint32(out.Len()) > hdrSize {
		return nil, fmt.Errorf("internal error: PE headers overflow")
	}
	for uint32(out.Len()) < hdrSize {
		out.WriteByte(0)
	}
	for _, s := range secs {
		if s.rawSize == 0 {
			continue
		}
		out.Write(s.raw)
		for uint32(out.Len()) < s.rawOff+s.rawSize {
			out.WriteByte(0)
		}
	}
	return out.Bytes(), nil
}
