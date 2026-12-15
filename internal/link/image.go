// Package link holds the in-memory program image shared by the code
// generator and the executable file writers.
package link

import (
	"encoding/binary"
	"fmt"
)

// RelKind is the relocation type.
type RelKind uint8

const (
	// Rel32 stores a 32-bit displacement relative to the end of the field.
	Rel32 RelKind = iota
	// Abs64 stores a 64-bit absolute address.
	Abs64
	// PLT32 is a Rel32 call to a symbol that may live elsewhere (objects).
	PLT32
	// GOTPCREL loads the address of a symbol through the GOT (objects).
	GOTPCREL
)

// Section identifies where a relocation lives.
type Section uint8

const (
	Text Section = iota
	Data
)

// Reloc patches Off in Sect with the address of Sym plus Addend.
type Reloc struct {
	Sect   Section
	Off    int64
	Sym    string
	Addend int64
	Kind   RelKind
}

// Import is a function imported from a DLL (PE only).
type Import struct {
	DLL, Name string
}

// ImpPrefix prefixes the symbol that denotes an import address table slot.
const ImpPrefix = "__imp_"

// Image is a linked-but-not-yet-addressed program.
type Image struct {
	Text []byte
	Data []byte
	// BSS is the number of zero bytes that follow Data in memory.
	BSS int64

	TextSyms map[string]int64
	DataSyms map[string]int64 // offsets from the start of the data section

	Relocs  []Reloc
	Imports []Import
	// Entry is the offset of the entry point inside Text.
	Entry int64

	// Local lists internal-linkage symbols; BSSStart is where zero-initialised
	// data begins inside the data section.
	Local    map[string]bool
	BSSStart int64
}

// DataSize is the in-memory size of the data section including BSS.
func (img *Image) DataSize() int64 { return int64(len(img.Data)) + img.BSS }

// Apply resolves every relocation for the given section base addresses. iat
// maps an import name to the address of its table slot.
func (img *Image) Apply(textVA, dataVA uint64, iat func(name string) (uint64, bool)) error {
	for _, r := range img.Relocs {
		var s uint64
		if off, ok := img.TextSyms[r.Sym]; ok {
			s = textVA + uint64(off)
		} else if off, ok := img.DataSyms[r.Sym]; ok {
			s = dataVA + uint64(off)
		} else if len(r.Sym) > len(ImpPrefix) && r.Sym[:len(ImpPrefix)] == ImpPrefix && iat != nil {
			a, ok := iat(r.Sym[len(ImpPrefix):])
			if !ok {
				return fmt.Errorf("undefined reference to '%s'", r.Sym[len(ImpPrefix):])
			}
			s = a
		} else {
			return fmt.Errorf("undefined reference to '%s'", r.Sym)
		}
		s += uint64(r.Addend)
		buf, base := img.Text, textVA
		if r.Sect == Data {
			buf, base = img.Data, dataVA
		}
		switch r.Kind {
		case Rel32, PLT32:
			p := base + uint64(r.Off)
			d := int64(s) - int64(p+4)
			if d != int64(int32(d)) {
				return fmt.Errorf("relocation against '%s' is out of range", r.Sym)
			}
			binary.LittleEndian.PutUint32(buf[r.Off:], uint32(int32(d)))
		case Abs64:
			binary.LittleEndian.PutUint64(buf[r.Off:], s)
		}
	}
	return nil
}
