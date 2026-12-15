// Package irgen lowers the typed syntax tree to IR.
package irgen

import (
	"fmt"

	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
)

// Options configures code generation for one translation unit.
type Options struct {
	// ID distinguishes translation units when naming literals.
	ID int
	// Weak marks external definitions as overridable (library code).
	Weak bool
	// OS selects the calling convention details (linux, windows, darwin).
	OS string
}

type gen struct {
	mod  *ir.Module
	opt  Options
	strs map[string]string
	nstr int
}

type genError struct{ msg string }

func (e *genError) Error() string { return e.msg }

func (g *gen) fail(line int, format string, args ...any) {
	panic(&genError{fmt.Sprintf("line %d: %s", line, fmt.Sprintf(format, args...))})
}

// Generate lowers u and adds its definitions to mod.
func Generate(mod *ir.Module, u *ast.Unit, opt Options) (err error) {
	g := &gen{mod: mod, opt: opt, strs: map[string]string{}}
	defer func() {
		if r := recover(); r != nil {
			if ge, ok := r.(*genError); ok {
				err = fmt.Errorf("%s: %s", u.Name, ge.msg)
				return
			}
			panic(r)
		}
	}()
	for _, s := range u.Globals {
		if err := mod.AddGlobal(g.global(s)); err != nil {
			return err
		}
	}
	for _, fn := range u.Funcs {
		if fn.Sym.Import != "" {
			mod.Imports[fn.Sym.Link] = fn.Sym.Import
		}
		if err := mod.AddFunc(g.function(fn)); err != nil {
			return err
		}
	}
	g.noteImports(u)
	return nil
}

// noteImports records DLL imports referenced by symbols of the unit.
func (g *gen) noteImports(u *ast.Unit) {
	for _, s := range u.Decls {
		if s.Import != "" {
			g.mod.Imports[s.Link] = s.Import
		}
	}
}
