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
	}
	c.layoutData()
	if !opt.Freestanding {
		c.emitEntry()
	}
	for _, f := range mod.Funcs {
		if err := c.emitFunc(f); err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	c.img.Text = c.a.buf
	if opt.Freestanding {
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
