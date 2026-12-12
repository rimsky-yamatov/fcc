package pe

import (
	"encoding/binary"

	"github.com/rimsky-yamatov/fcc/internal/link"
)

// idata is the layout of the import section.
type idata struct {
	data []byte
	// dirSize is the size of the import directory table.
	dirSize uint32
	// iatRVA and iatSize describe the whole import address table region.
	iatStart, iatEnd uint32
	slot             map[string]uint32 // function name -> offset of its IAT slot
}

// buildImports lays out the import tables relative to the section start
// rva. IAT slots initially point at the hint/name entries.
func buildImports(imports []link.Import, rva uint32) *idata {
	var dlls []string
	byDLL := map[string][]string{}
	for _, im := range imports {
		if _, ok := byDLL[im.DLL]; !ok {
			dlls = append(dlls, im.DLL)
		}
		byDLL[im.DLL] = append(byDLL[im.DLL], im.Name)
	}
	id := &idata{slot: map[string]uint32{}}
	id.dirSize = uint32(20 * (len(dlls) + 1))
	off := id.dirSize

	type layout struct{ ilt, iat, names, dllName uint32 }
	lay := make([]layout, len(dlls))
	for i, d := range dlls {
		n := uint32(len(byDLL[d]) + 1)
		lay[i].ilt = off
		off += 8 * n
		lay[i].iat = off
		off += 8 * n
	}
	id.iatStart = lay[0].iat
	for i, d := range dlls {
		lay[i].names = off
		for _, fn := range byDLL[d] {
			off += uint32(2+len(fn)+1+1) &^ 1
		}
		lay[i].dllName = off
		off += uint32(len(d) + 1)
	}
	id.iatEnd = off
	id.data = make([]byte, off)
	le := binary.LittleEndian
	for i, d := range dlls {
		ent := id.data[20*i:]
		le.PutUint32(ent[0:], rva+lay[i].ilt)
		le.PutUint32(ent[12:], rva+lay[i].dllName)
		le.PutUint32(ent[16:], rva+lay[i].iat)
		nameOff := lay[i].names
		for j, fn := range byDLL[d] {
			le.PutUint64(id.data[lay[i].ilt+uint32(8*j):], uint64(rva+nameOff))
			le.PutUint64(id.data[lay[i].iat+uint32(8*j):], uint64(rva+nameOff))
			id.slot[fn] = lay[i].iat + uint32(8*j)
			copy(id.data[nameOff+2:], fn)
			nameOff += uint32(2+len(fn)+1+1) &^ 1
		}
		copy(id.data[lay[i].dllName:], d)
	}
	return id
}
