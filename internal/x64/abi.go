package x64

import "github.com/rimsky-yamatov/fcc/internal/ir"

// locKind says where an argument lives.
type locKind uint8

const (
	locReg   locKind = iota // in registers (one or two eightbytes)
	locStack                // in the stack argument area
)

// loc is the ABI location of one argument.
type loc struct {
	kind  locKind
	byPtr bool    // Windows: the argument is a pointer to a caller-made copy
	n     int     // number of eightbytes passed in registers
	sse   [2]bool // per eightbyte: xmm register instead of general purpose
	reg   [2]int  // register numbers (general purpose or xmm index)
	off   int64   // offset inside the stack argument area
	slots int64   // stack slots (8 bytes each) taken when on the stack
	pos   int     // Windows: argument position
	arg   ir.Param
}

var sysvGP = []int{rdi, rsi, rdx, rcx, r8, r9}
var winGP = []int{rcx, rdx, r8, r9}

// winByValue reports whether a Windows aggregate fits in a register.
func winByValue(size int64) bool { return size == 1 || size == 2 || size == 4 || size == 8 }

// retInMemory reports whether an aggregate result travels through a hidden
// pointer.
func retInMemory(win bool, p ir.Param) bool {
	if p.Size == 0 {
		return false
	}
	if win {
		return !winByValue(p.Size)
	}
	return p.Cls[0] == ir.ClassMem
}

// argState tracks register assignment while walking a parameter list.
type argState struct {
	win     bool
	ngp     int
	nfp     int
	stack   int64 // bytes used in the stack argument area (System V)
	pos     int
	pointer bool
}

// place assigns the next argument. ptr marks a plain pointer (hidden result).
func (st *argState) place(p ir.Param, ptr bool) loc {
	l := loc{arg: p, pos: st.pos}
	st.pos++
	if st.win {
		return st.placeWin(p, ptr, l)
	}
	isAgg := p.Size > 0 && !ptr
	switch {
	case !isAgg && p.Float:
		if st.nfp < 8 {
			l.kind, l.n, l.sse[0], l.reg[0] = locReg, 1, true, st.nfp
			st.nfp++
			return l
		}
	case !isAgg:
		if st.ngp < 6 {
			l.kind, l.n, l.reg[0] = locReg, 1, sysvGP[st.ngp]
			st.ngp++
			return l
		}
	case p.Cls[0] != ir.ClassMem:
		n := int((p.Size + 7) / 8)
		needGP, needFP := 0, 0
		for i := 0; i < n; i++ {
			if p.Cls[i] == ir.ClassSSE {
				needFP++
			} else {
				needGP++
			}
		}
		if st.ngp+needGP <= 6 && st.nfp+needFP <= 8 {
			l.kind, l.n = locReg, n
			for i := 0; i < n; i++ {
				if p.Cls[i] == ir.ClassSSE {
					l.sse[i], l.reg[i] = true, st.nfp
					st.nfp++
				} else {
					l.reg[i] = sysvGP[st.ngp]
					st.ngp++
				}
			}
			return l
		}
	}
	size := int64(8)
	if isAgg {
		size = (p.Size + 7) &^ 7
	}
	l.kind, l.off, l.slots = locStack, st.stack, size/8
	st.stack += size
	return l
}

func (st *argState) placeWin(p ir.Param, ptr bool, l loc) loc {
	isAgg := p.Size > 0 && !ptr
	i := l.pos
	l.slots = 1
	l.byPtr = isAgg && !winByValue(p.Size)
	if i >= 4 {
		l.kind, l.off = locStack, 32+int64(i-4)*8
		return l
	}
	l.kind, l.n = locReg, 1
	if p.Float && !isAgg {
		l.sse[0], l.reg[0] = true, i
	} else {
		l.reg[0] = winGP[i]
	}
	return l
}
