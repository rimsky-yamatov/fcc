package parse

import (
	"fmt"

	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (p *parser) push() {
	p.scopes = append(p.scopes, &scope{syms: map[string]*ast.Sym{}, tags: map[string]*types.Type{}})
}

func (p *parser) pop() { p.scopes = p.scopes[:len(p.scopes)-1] }

func (p *parser) cur() *scope { return p.scopes[len(p.scopes)-1] }

func (p *parser) atFileScope() bool { return len(p.scopes) == 1 }

func (p *parser) lookup(name string) *ast.Sym {
	for i := len(p.scopes) - 1; i >= 0; i-- {
		if s, ok := p.scopes[i].syms[name]; ok {
			return s
		}
	}
	return nil
}

func (p *parser) lookupTag(name string) *types.Type {
	for i := len(p.scopes) - 1; i >= 0; i-- {
		if t, ok := p.scopes[i].tags[name]; ok {
			return t
		}
	}
	return nil
}

func (p *parser) isTypedefName(name string) bool {
	s := p.lookup(name)
	return s != nil && s.Kind == ast.SymTypedef
}

// mangle returns a unique link name for an internal-linkage symbol.
func (p *parser) mangle(name string) string {
	p.nlocal++
	return fmt.Sprintf("%s.%d.%d", name, p.id, p.nlocal)
}
