// Package x64 translates IR into x86-64 machine code. Every virtual
// register lives in a stack slot and no optimisation is performed.
package x64

// General purpose register numbers.
const (
	rax = iota
	rcx
	rdx
	rbx
	rsp
	rbp
	rsi
	rdi
	r8
	r9
	r10
	r11
)
