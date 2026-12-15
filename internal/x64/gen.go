package x64

import (
	"fmt"

	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/link"
)

// Generate compiles a module into a program image.
func Generate(mod *ir.Module, opt Options) (*link.Image, error) {
	c := &cg{
		opt: opt,
		mod: mod,
		img: &link.Image{
			TextSyms: map[string]int64{},
			DataSyms: map[string]int64{},
		},
		imports: map[string]bool{},
		obj:     opt.Object,
	}
	c.img.Local = map[string]bool{}
	for _, f := range mod.Funcs {
		if f.Local {
			c.img.Local[f.Name] = true
		}
	}
	for _, g := range mod.Globals {
		if g.Local {
			c.img.Local[g.Name] = true
		}
	}
	c.layoutData()
	if !opt.Freestanding && !opt.Object {
		c.emitEntry()
	}
	for _, f := range c.emitOrder() {
		if err := c.emitFunc(f); err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	c.img.Text = c.a.buf
	if opt.Freestanding && !opt.Object {
		entry := opt.Entry
		if entry == "" {
			entry = "_start"
		}
		off, ok := c.img.TextSyms[entry]
		if !ok {
			return nil, fmt.Errorf("entry point '%s' is not defined", entry)
		}
		c.img.Entry = off
	}
	for _, f := range mod.Funcs {
		if mod.Imports[f.Name] != "" {
			return nil, fmt.Errorf("imported function '%s' must not have a body", f.Name)
		}
	}
	c.collectImports()
	return c.img, nil
}

func (c *cg) collectImports() {
	seen := map[string]bool{}
	for _, r := range c.img.Relocs {
		if len(r.Sym) > len(link.ImpPrefix) && r.Sym[:len(link.ImpPrefix)] == link.ImpPrefix && !seen[r.Sym] {
			seen[r.Sym] = true
			name := r.Sym[len(link.ImpPrefix):]
			c.img.Imports = append(c.img.Imports, link.Import{DLL: c.mod.Imports[name], Name: name})
		}
	}
}

// emitOrder returns the functions in emission order. In freestanding mode
// the entry function comes first so that a flat binary starts with it.
func (c *cg) emitOrder() []*ir.Func {
	if !c.opt.Freestanding || c.opt.Object {
		return c.mod.Funcs
	}
	entry := c.opt.Entry
	if entry == "" {
		entry = "_start"
	}
	out := make([]*ir.Func, 0, len(c.mod.Funcs))
	for _, f := range c.mod.Funcs {
		if f.Name == entry {
			out = append(out, f)
		}
	}
	for _, f := range c.mod.Funcs {
		if f.Name != entry {
			out = append(out, f)
		}
	}
	return out
}

// relCall is the relocation kind for call instructions.
func (c *cg) relCall() link.RelKind {
	if c.obj {
		return link.PLT32
	}
	return link.Rel32
}
