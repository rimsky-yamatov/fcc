package irgen

import (
	"encoding/binary"

	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

func (g *gen) global(s *ast.Sym) *ir.Global {
	size := s.Type.Size()
	al := s.Type.Align()
	if al < 1 {
		al = 1
	}
	out := &ir.Global{Name: s.Link, Size: size, Align: al, Weak: g.opt.Weak && !s.Static, Local: s.Static}
	if s.Init != nil {
		out.Data = make([]byte, size)
		g.initData(out, 0, s.Init, s.Type)
	}
	return out
}

func putInt(buf []byte, v int64, size int64) {
	switch size {
	case 1:
		buf[0] = byte(v)
	case 2:
		binary.LittleEndian.PutUint16(buf, uint16(v))
	case 4:
		binary.LittleEndian.PutUint32(buf, uint32(v))
	case 8:
		binary.LittleEndian.PutUint64(buf, uint64(v))
	}
}

func (g *gen) initData(out *ir.Global, off int64, in *ast.Init, t *types.Type) {
	if in == nil {
		return
	}
	if in.Expr != nil {
		e := in.Expr
		if t.IsAggregate() {
			if e.Op == ast.EStr && t.Kind == types.Array {
				n := int64(len(e.Str))
				if n > t.Size() {
					n = t.Size()
				}
				copy(out.Data[off:off+n], e.Str)
				return
			}
			g.fail(e.Line, "initialiser element is not constant")
		}
		sym, v, ok := g.constExpr(e)
		if !ok {
			g.fail(e.Line, "initialiser element is not a compile-time constant")
		}
		if sym != "" {
			if t.Size() != 8 {
				g.fail(e.Line, "address constant does not fit in the initialised object")
			}
			out.Relocs = append(out.Relocs, ir.Reloc{Off: off, Sym: sym, Addend: v})
			return
		}
		putInt(out.Data[off:], v, t.Size())
		return
	}
	switch t.Kind {
	case types.Array:
		es := t.Elem.Size()
		for i, e := range in.Elems {
			g.initData(out, off+int64(i)*es, e, t.Elem)
		}
	case types.Struct, types.Union:
		for i, e := range in.Elems {
			if e == nil {
				continue
			}
			fl := t.Fields[i]
			if fl.IsBit && e.Expr != nil {
				g.initBits(out, off+fl.Off, fl, e.Expr)
				continue
			}
			g.initData(out, off+fl.Off, e, fl.Type)
		}
	}
}

// initBits stores a constant into a bit-field of a static object.
func (g *gen) initBits(out *ir.Global, off int64, fl *types.Field, e *ast.Expr) {
	sym, v, ok := g.constExpr(e)
	if !ok || sym != "" {
		g.fail(e.Line, "bit-field initialiser is not an integer constant")
	}
	size := fl.Type.Size()
	var unit uint64
	for i := int64(0); i < size; i++ {
		unit |= uint64(out.Data[off+i]) << (8 * uint(i))
	}
	mask := ^uint64(0)
	if fl.BitWidth < 64 {
		mask = (uint64(1) << uint(fl.BitWidth)) - 1
	}
	unit = unit&^(mask<<uint(fl.BitOff)) | (uint64(v)&mask)<<uint(fl.BitOff)
	for i := int64(0); i < size; i++ {
		out.Data[off+i] = byte(unit >> (8 * uint(i)))
	}
}
