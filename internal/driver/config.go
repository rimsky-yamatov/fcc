// Package driver orchestrates preprocessing, parsing, IR generation, code
// generation and executable output.
package driver

import "runtime"

// Config describes one compiler invocation.
type Config struct {
	Inputs  []string
	Output  string
	OS      string // linux, windows or darwin
	Format  string // elf, pe, macho or bin
	Entry   string
	Base    uint64
	IncDirs []string
	Defines []string // NAME or NAME=VALUE
	LibDir  string   // directory containing lib/ and include/ (defaults to the embedded copy)

	Freestanding bool
	EmitIR       bool // write the IR as text instead of an executable
	Object       bool // write a relocatable object (ELF) instead of an executable
}

// HostOS returns the target name of the running system.
func HostOS() string {
	switch runtime.GOOS {
	case "windows":
		return "windows"
	case "darwin":
		return "darwin"
	}
	return "linux"
}

// DefaultFormat returns the native executable format of an operating system.
func DefaultFormat(os string) string {
	switch os {
	case "windows":
		return "pe"
	case "darwin":
		return "macho"
	}
	return "elf"
}
