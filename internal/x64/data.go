package x64

import "github.com/rimsky-yamatov/fcc/internal/link"

// layoutData assigns addresses inside the data section: initialised objects
// first, zero-initialised objects (BSS) after them.
func (c *cg) layoutData() {
	img := c.img
	for _, g := range c.mod.Globals {
		if g.Data == nil {
			continue
		}
		off := alignUp(int64(len(img.Data)), g.Align)
		for int64(len(img.Data)) < off {
			img.Data = append(img.Data, 0)
		}
		img.DataSyms[g.Name] = off
		img.Data = append(img.Data, g.Data...)
		for _, r := range g.Relocs {
			img.Relocs = append(img.Relocs, link.Reloc{Sect: link.Data, Off: off + r.Off, Sym: r.Sym, Addend: r.Addend, Kind: link.Abs64})
		}
	}
	bssStart := alignUp(int64(len(img.Data)), 16)
	img.BSSStart = bssStart
	cur := bssStart
	for _, g := range c.mod.Globals {
		if g.Data != nil {
			continue
		}
		cur = alignUp(cur, g.Align)
		img.DataSyms[g.Name] = cur
		cur += g.Size
	}
	if cur > int64(len(img.Data)) {
		img.BSS = cur - int64(len(img.Data))
	}
}
