package irgen

import (
	"fmt"

	"github.com/rimsky-yamatov/fcc/internal/ir"
)

// strGlobal returns the name of a global holding s followed by a NUL byte.
func (g *gen) strGlobal(s []byte) string {
	if name, ok := g.strs[string(s)]; ok {
		return name
	}
	g.nstr++
	name := fmt.Sprintf(".str.%d.%d", g.opt.ID, g.nstr)
	data := append(append([]byte(nil), s...), 0)
	g.mod.Globals = append(g.mod.Globals, &ir.Global{Name: name, Size: int64(len(data)), Align: 1, Data: data, Local: true})
	g.strs[string(s)] = name
	return name
}
