package irgen

import (
	"github.com/rimsky-yamatov/fcc/internal/ast"
	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/types"
)

// classify describes t for the C calling conventions.
func classify(t *types.Type) ir.Param {
	switch {
	case t.IsFloat():
		return ir.Param{Float: true, FSize: t.Size()}
	case t.IsRecord():
		p := ir.Param{Size: t.Size()}
		if p.Size > 16 {
			p.Cls[0] = ir.ClassMem
			return p
		}
		if !classifyFields(t, 0, &p.Cls) {
			p.Cls = [2]ir.Class{ir.ClassMem}
			return p
		}
		for i := int64(0); i < (p.Size+7)/8; i++ {
			if p.Cls[i] == ir.ClassNone {
				p.Cls[i] = ir.ClassInt
			}
		}
		return p
	}
	return ir.Param{}
}

// classifyFields merges the classes of all scalars of t into cls. It reports
// false when a field is misaligned (the aggregate is then passed in memory).
func classifyFields(t *types.Type, off int64, cls *[2]ir.Class) bool {
	switch t.Kind {
	case types.Struct, types.Union:
		for _, f := range t.Fields {
			if !classifyFields(f.Type, off+f.Off, cls) {
				return false
			}
		}
		return true
	case types.Array:
		es := t.Elem.Size()
		for i := int64(0); i < t.Len; i++ {
			if !classifyFields(t.Elem, off+i*es, cls) {
				return false
			}
		}
		return true
	}
	if t.Size() > 0 && off%t.Size() != 0 {
		return false
	}
	idx := off / 8
	if idx > 1 {
		return false
	}
	want := ir.ClassInt
	if t.IsFloat() {
		want = ir.ClassSSE
	}
	switch cls[idx] {
	case ir.ClassNone:
		cls[idx] = want
	case ir.ClassSSE:
		if want == ir.ClassInt {
			cls[idx] = ir.ClassInt
		}
	}
	return true
}

// signature fills in the ABI description of a function definition.
func (g *gen) signature(f *ir.Func, fn *ast.Func) {
	ft := fn.Sym.Type
	ret := ft.Elem
	if ret.IsRecord() || ret.IsFloat() {
		f.Ret = classify(ret)
	}
	f.HiddenRet = fn.HasHiddenRet
	f.Variadic = ft.Variadic && len(fn.Params) > 0
	for _, p := range fn.Params {
		f.Params = append(f.Params, classify(p.Type))
	}
	f.ParamBytes = 0
	if fn.HasHiddenRet {
		f.ParamBytes = 8
	}
	for _, p := range fn.Params {
		if p.Type.IsRecord() {
			f.ParamBytes += types.AlignUp(p.Type.Size(), 8)
		} else {
			f.ParamBytes += 8
		}
	}
}
