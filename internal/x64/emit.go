package x64

import "github.com/rimsky-yamatov/fcc/internal/ir"

var setcc = map[ir.Op]byte{
	ir.OpEq: 0x94, ir.OpNe: 0x95, ir.OpLt: 0x9C, ir.OpLe: 0x9E,
	ir.OpULt: 0x92, ir.OpULe: 0x96,
}

// emitFunc generates machine code for one function.
func (c *cg) emitFunc(f *ir.Func) error {
	for c.a.pos()%16 != 0 {
		c.a.b(0xCC)
	}
	c.img.TextSyms[f.Name] = int64(c.a.pos())
	fc := newFn(c, f)
	fc.prologue()
	for i := range f.Instrs {
		if err := fc.instr(&f.Instrs[i]); err != nil {
			return err
		}
	}
	for _, fx := range fc.fixups {
		target, ok := fc.labels[fx.lbl]
		if !ok {
			continue
		}
		c.a.patch32(fx.pos, int32(target-(fx.pos+4)))
	}
	return nil
}

func (fc *fn) jump(opcode []byte, lbl int) {
	a := &fc.c.a
	a.b(opcode...)
	fc.fixups = append(fc.fixups, fixup{a.pos(), lbl})
	a.i32(0)
}

func (fc *fn) instr(in *ir.Instr) error {
	a := &fc.c.a
	switch in.Op {
	case ir.OpNop:
	case ir.OpLabel:
		fc.labels[in.Lbl] = a.pos()
	case ir.OpMov:
		fc.load(rax, in.A)
		fc.store(in.Dst, rax)
	case ir.OpAdd, ir.OpSub, ir.OpAnd, ir.OpOr, ir.OpXor, ir.OpMul:
		fc.load(rax, in.A)
		fc.load(rcx, in.B)
		switch in.Op {
		case ir.OpAdd:
			a.b(0x48, 0x01, 0xC8)
		case ir.OpSub:
			a.b(0x48, 0x29, 0xC8)
		case ir.OpAnd:
			a.b(0x48, 0x21, 0xC8)
		case ir.OpOr:
			a.b(0x48, 0x09, 0xC8)
		case ir.OpXor:
			a.b(0x48, 0x31, 0xC8)
		case ir.OpMul:
			a.b(0x48, 0x0F, 0xAF, 0xC1)
		}
		fc.store(in.Dst, rax)
	case ir.OpDiv, ir.OpMod, ir.OpUDiv, ir.OpUMod:
		fc.load(rax, in.A)
		fc.load(rcx, in.B)
		if in.Op == ir.OpDiv || in.Op == ir.OpMod {
			a.b(0x48, 0x99, 0x48, 0xF7, 0xF9) // cqo; idiv rcx
		} else {
			a.b(0x31, 0xD2, 0x48, 0xF7, 0xF1) // xor edx,edx; div rcx
		}
		if in.Op == ir.OpMod || in.Op == ir.OpUMod {
			fc.store(in.Dst, rdx)
		} else {
			fc.store(in.Dst, rax)
		}
	case ir.OpShl, ir.OpShr, ir.OpSar:
		fc.load(rax, in.A)
		fc.load(rcx, in.B)
		modrm := map[ir.Op]byte{ir.OpShl: 0xE0, ir.OpShr: 0xE8, ir.OpSar: 0xF8}[in.Op]
		a.b(0x48, 0xD3, modrm)
		fc.store(in.Dst, rax)
	case ir.OpNeg, ir.OpNot:
		fc.load(rax, in.A)
		if in.Op == ir.OpNeg {
			a.b(0x48, 0xF7, 0xD8)
		} else {
			a.b(0x48, 0xF7, 0xD0)
		}
		fc.store(in.Dst, rax)
	case ir.OpEq, ir.OpNe, ir.OpLt, ir.OpLe, ir.OpULt, ir.OpULe:
		fc.load(rax, in.A)
		fc.load(rcx, in.B)
		a.b(0x48, 0x39, 0xC8)         // cmp rax, rcx
		a.b(0x0F, setcc[in.Op], 0xC0) // setcc al
		a.b(0x0F, 0xB6, 0xC0)         // movzx eax, al
		fc.store(in.Dst, rax)
	case ir.OpExt:
		fc.load(rax, in.A)
		fc.extRax(in.Size, in.Signed)
		fc.store(in.Dst, rax)
	case ir.OpLoad:
		fc.load(rcx, in.A)
		fc.loadFromRcx(in.Size, in.Signed)
		fc.store(in.Dst, rax)
	case ir.OpStore:
		fc.load(rcx, in.A)
		fc.load(rax, in.B)
		switch in.Size {
		case 1:
			a.b(0x88, 0x01)
		case 2:
			a.b(0x66, 0x89, 0x01)
		case 4:
			a.b(0x89, 0x01)
		default:
			a.b(0x48, 0x89, 0x01)
		}
	case ir.OpLocal:
		a.leaRegMem(rax, fc.slotDisp(in.Idx)+int32(in.A.N))
		fc.store(in.Dst, rax)
	case ir.OpParam:
		a.leaRegMem(rax, int32(-fc.homeEnd+in.A.N))
		fc.store(in.Dst, rax)
	case ir.OpVaStart:
		fc.vaStart(in)
	case ir.OpGlobal:
		fc.globalAddr(in)
	case ir.OpRet:
		fc.ret(in)
	case ir.OpJmp:
		fc.jump([]byte{0xE9}, in.Lbl)
	case ir.OpJz, ir.OpJnz:
		fc.load(rax, in.A)
		a.b(0x48, 0x85, 0xC0) // test rax, rax
		if in.Op == ir.OpJz {
			fc.jump([]byte{0x0F, 0x84}, in.Lbl)
		} else {
			fc.jump([]byte{0x0F, 0x85}, in.Lbl)
		}
	case ir.OpCopy:
		fc.load(rdi, in.A)
		fc.load(rsi, in.B)
		a.movRegImm(rcx, in.Size)
		a.b(0xF3, 0xA4) // rep movsb
	case ir.OpZero:
		fc.load(rdi, in.A)
		a.b(0x31, 0xC0) // xor eax, eax
		a.movRegImm(rcx, in.Size)
		a.b(0xF3, 0xAA) // rep stosb
	case ir.OpAlloca:
		fc.alloca(in)
	case ir.OpCall:
		return fc.call(in)
	case ir.OpSyscall:
		fc.syscall(in)
	case ir.OpIntrin:
		return fc.intrinsic(in)
	case ir.OpFAdd, ir.OpFSub, ir.OpFMul, ir.OpFDiv, ir.OpFNeg, ir.OpFEq, ir.OpFNe, ir.OpFLt, ir.OpFLe, ir.OpCvtIF, ir.OpCvtFI, ir.OpCvtFF:
		fc.floatInstr(in)
	}
	return nil
}
