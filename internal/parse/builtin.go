package parse

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/lex"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

type builtinSig struct {
	params []*types.Type
	ret    *types.Type
}

var portT = types.UShortT

var builtinSigs = map[string]builtinSig{
	"inb":   {[]*types.Type{portT}, types.UCharT},
	"inw":   {[]*types.Type{portT}, types.UShortT},
	"inl":   {[]*types.Type{portT}, types.UIntT},
	"outb":  {[]*types.Type{portT, types.UCharT}, types.VoidT},
	"outw":  {[]*types.Type{portT, types.UShortT}, types.VoidT},
	"outl":  {[]*types.Type{portT, types.UIntT}, types.VoidT},
	"hlt":   {nil, types.VoidT},
	"cli":   {nil, types.VoidT},
	"sti":   {nil, types.VoidT},
	"trap":  {nil, types.VoidT},
	"sqrt":  {[]*types.Type{types.DoubleT}, types.DoubleT},
	"frame": {nil, types.PtrTo(types.VoidT)},
	"jump":  {[]*types.Type{types.PtrTo(types.VoidT), types.PtrTo(types.VoidT), types.PtrTo(types.VoidT), types.LongT}, types.VoidT},
	"setsp": {[]*types.Type{types.PtrTo(types.VoidT)}, types.VoidT},
}

// builtinCall parses compiler intrinsics. It returns nil when name is not
// an intrinsic.
func (p *parser) builtinCall(t lex.Token) *ast.Expr {
	name := t.Text
	switch name {
	case "__builtin_va_start":
		p.expect("(")
		ap := p.assignExpr()
		p.expect(",")
		last := p.assignExpr()
		p.expect(")")
		return &ast.Expr{Op: ast.EVaStart, Type: types.VoidT, L: ap, R: last, Line: t.Line}
	case "__builtin_va_arg":
		p.expect("(")
		ap := p.assignExpr()
		p.expect(",")
		ty := p.typeName()
		p.expect(")")
		return &ast.Expr{Op: ast.EVaArg, Type: ty, L: ap, Line: t.Line}
	case "__builtin_va_end":
		p.expect("(")
		p.assignExpr()
		p.expect(")")
		return &ast.Expr{Op: ast.ENum, Type: types.VoidT, Line: t.Line}
	case "__builtin_va_copy":
		p.expect("(")
		d := p.assignExpr()
		p.expect(",")
		s := p.assignExpr()
		p.expect(")")
		return &ast.Expr{Op: ast.EBuiltin, Name: "va_copy", Type: types.VoidT, Args: []*ast.Expr{d, s}, Line: t.Line}
	case "__builtin_expect":
		p.expect("(")
		v := p.assignExpr()
		p.expect(",")
		p.assignExpr()
		p.expect(")")
		return v
	case "__builtin_offsetof":
		p.expect("(")
		ty := p.typeName()
		p.expect(",")
		var off int64
		for {
			nt := p.next()
			f, o := ty.FindField(nt.Text)
			if f == nil {
				p.fail(nt, "no member named '%s'", nt.Text)
			}
			off += o
			ty = f.Type
			if !p.accept(".") {
				break
			}
		}
		p.expect(")")
		return p.num(off, types.ULongT)
	case "__builtin_emit":
		p.expect("(")
		v := p.assignExpr()
		p.expect(")")
		n, ok := ast.EvalInt(v)
		if !ok {
			p.fail(t, "__builtin_emit requires a constant byte value")
		}
		return &ast.Expr{Op: ast.EBuiltin, Name: "emit", Type: types.VoidT, Val: n & 0xff, Line: t.Line}
	case "__builtin_syscall":
		p.expect("(")
		var args []*ast.Expr
		for {
			args = append(args, p.conv(p.assignExpr(), types.LongT))
			if !p.accept(",") {
				break
			}
		}
		p.expect(")")
		if len(args) > 7 {
			p.fail(t, "too many arguments to __builtin_syscall")
		}
		return &ast.Expr{Op: ast.EBuiltin, Name: "syscall", Type: types.LongT, Args: args, Line: t.Line}
	}
	if len(name) > 10 && name[:10] == "__builtin_" {
		if sig, ok := builtinSigs[name[10:]]; ok {
			p.expect("(")
			var args []*ast.Expr
			if !p.isP(")") {
				for {
					args = append(args, p.assignExpr())
					if !p.accept(",") {
						break
					}
				}
			}
			p.expect(")")
			if len(args) != len(sig.params) {
				p.fail(t, "wrong number of arguments to %s", name)
			}
			for i := range args {
				args[i] = p.conv(args[i], sig.params[i])
			}
			return &ast.Expr{Op: ast.EBuiltin, Name: name[10:], Type: sig.ret, Args: args, Line: t.Line}
		}
	}
	return nil
}
