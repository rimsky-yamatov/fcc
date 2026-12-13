package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (f *fgen) stmt(s *ast.Stmt) {
	if s == nil {
		return
	}
	switch s.Kind {
	case ast.SEmpty:
	case ast.SExpr:
		f.expr(s.E)
	case ast.SBlock:
		for _, c := range s.List {
			f.stmt(c)
		}
	case ast.SDecl:
		f.decl(s)
	case ast.SIf:
		els, end := f.label(), f.label()
		f.jz(f.expr(s.E), els)
		f.stmt(s.Then)
		if s.Else != nil {
			f.jmp(end)
		}
		f.place(els)
		if s.Else != nil {
			f.stmt(s.Else)
			f.place(end)
		}
	case ast.SWhile:
		top, end := f.label(), f.label()
		f.place(top)
		f.jz(f.expr(s.E), end)
		f.loopBody(s.Body, end, top)
		f.jmp(top)
		f.place(end)
	case ast.SDo:
		top, cont, end := f.label(), f.label(), f.label()
		f.place(top)
		f.loopBody(s.Body, end, cont)
		f.place(cont)
		f.jnz(f.expr(s.E), top)
		f.place(end)
	case ast.SFor:
		f.stmt(s.InitStmt)
		top, cont, end := f.label(), f.label(), f.label()
		f.place(top)
		if s.E != nil {
			f.jz(f.expr(s.E), end)
		}
		f.loopBody(s.Body, end, cont)
		f.place(cont)
		if s.Post != nil {
			f.expr(s.Post)
		}
		f.jmp(top)
		f.place(end)
	case ast.SReturn:
		f.ret(s)
	case ast.SBreak:
		if len(f.brk) == 0 {
			f.g.fail(s.Line, "break statement not within loop or switch")
		}
		f.jmp(f.brk[len(f.brk)-1])
	case ast.SContinue:
		if len(f.cont) == 0 {
			f.g.fail(s.Line, "continue statement not within a loop")
		}
		f.jmp(f.cont[len(f.cont)-1])
	case ast.SGoto:
		f.jmp(f.named(s.Label))
	case ast.SLabel:
		f.place(f.named(s.Label))
		f.stmt(s.Body)
	case ast.SSwitch:
		f.switchStmt(s)
	case ast.SCase, ast.SDefault:
		f.place(f.cases[s])
		f.stmt(s.Body)
	}
}

func (f *fgen) named(name string) int {
	l, ok := f.labels[name]
	if !ok {
		l = f.label()
		f.labels[name] = l
	}
	return l
}

func (f *fgen) loopBody(body *ast.Stmt, brk, cont int) {
	f.brk = append(f.brk, brk)
	f.cont = append(f.cont, cont)
	f.stmt(body)
	f.brk = f.brk[:len(f.brk)-1]
	f.cont = f.cont[:len(f.cont)-1]
}

func (f *fgen) decl(s *ast.Stmt) {
	sym := s.Sym
	if sym.VLAPtr != nil {
		f.vla(s)
		return
	}
	if sym.Slot == 0 {
		sym.Slot = f.slot(sym.Type.Size(), sym.Type.Align())
	}
	if s.Init != nil {
		f.initLocal(f.slotAddr(sym.Slot, 0), s.Init, sym.Type)
	}
}

func (f *fgen) ret(s *ast.Stmt) {
	if s.E == nil {
		f.emit(ir.Instr{Op: ir.OpRet, A: ir.I(0)})
		return
	}
	v := f.expr(s.E)
	if f.fn.HasHiddenRet {
		d := f.reg()
		f.emit(ir.Instr{Op: ir.OpParam, Dst: d, A: ir.I(0)})
		p := f.load(ir.R(d), types.PtrTo(types.VoidT))
		f.copyMem(p, v, f.fn.Sym.Type.Elem.Size())
		f.emit(ir.Instr{Op: ir.OpRet, A: p})
		return
	}
	f.emit(ir.Instr{Op: ir.OpRet, A: v})
}

func (f *fgen) switchStmt(s *ast.Stmt) {
	v := f.expr(s.E)
	end := f.label()
	for _, c := range s.Cases {
		l := f.label()
		f.cases[c] = l
		if c.Range {
			lo, hi := ast.Wrap(c.Val, s.E.Type), ast.Wrap(c.Hi, s.E.Type)
			d := f.bin(ir.OpSub, v, ir.I(lo))
			f.jnz(f.bin(ir.OpULe, d, ir.I(hi-lo)), l)
			continue
		}
		eq := f.bin(ir.OpEq, v, ir.I(ast.Wrap(c.Val, s.E.Type)))
		f.jnz(eq, l)
	}
	if s.Default != nil {
		l := f.label()
		f.cases[s.Default] = l
		f.jmp(l)
	} else {
		f.jmp(end)
	}
	f.brk = append(f.brk, end)
	f.stmt(s.Body)
	f.brk = f.brk[:len(f.brk)-1]
	f.place(end)
}

// vla allocates the storage of a variable length array.
func (f *fgen) vla(s *ast.Stmt) {
	sym := s.Sym
	if sym.VLAPtr.Slot == 0 {
		sym.VLAPtr.Slot = f.slot(8, 8)
		sym.VLALen.Slot = f.slot(8, 8)
	}
	n := f.expr(s.E)
	f.store(f.slotAddr(sym.VLALen.Slot, 0), n, types.LongT)
	size := f.bin(ir.OpMul, n, ir.I(sym.Type.Elem.Size()))
	p := f.reg()
	f.emit(ir.Instr{Op: ir.OpAlloca, Dst: p, A: size})
	f.store(f.slotAddr(sym.VLAPtr.Slot, 0), ir.R(p), types.LongT)
}
