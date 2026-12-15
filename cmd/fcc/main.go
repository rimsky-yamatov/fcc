// Command fcc is a fast C compiler that emits executables directly.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/rimsky-yamatov/fcc/internal/driver"
)

const version = "0.1.0"

const usage = `fcc - fast C compiler

usage: fcc [options] file.c...

options:
  -o FILE            write output to FILE
  -I DIR             add DIR to the include search path
  -D NAME[=VALUE]    define a macro
  -S                 write the intermediate representation as text
  -c                 write a relocatable ELF object (linux) for linking with other C code
  -ffreestanding     bare-metal mode: no start-up code, no operating system
  -e SYMBOL          entry point symbol (freestanding mode, default _start)
  -Ttext ADDR        load address (ELF and flat binary)
  --target=OS        linux, windows or darwin (default: host)
  --format=FMT       elf, pe, macho or bin (default: native for the target)
  -B DIR             use DIR/lib and DIR/include instead of the built-in library
  --version          print the version
  -h, --help         print this help
`

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "fcc: "+format+"\n", args...)
	os.Exit(1)
}

func parseAddr(s string) uint64 {
	v, err := strconv.ParseUint(s, 0, 64)
	if err != nil {
		fatal("invalid address '%s'", s)
	}
	return v
}

func main() {
	var cfg driver.Config
	args := os.Args[1:]
	take := func(i *int, flag string) string {
		if len(args[*i]) > len(flag) {
			return args[*i][len(flag):]
		}
		*i++
		if *i >= len(args) {
			fatal("option '%s' requires an argument", flag)
		}
		return args[*i]
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			fmt.Print(usage)
			return
		case a == "--version":
			fmt.Println("fcc", version)
			return
		case a == "-S":
			cfg.EmitIR = true
		case a == "-c":
			cfg.Object = true
		case a == "-ffreestanding":
			cfg.Freestanding = true
		case strings.HasPrefix(a, "-o"):
			cfg.Output = take(&i, "-o")
		case strings.HasPrefix(a, "-I"):
			cfg.IncDirs = append(cfg.IncDirs, take(&i, "-I"))
		case strings.HasPrefix(a, "-D"):
			cfg.Defines = append(cfg.Defines, take(&i, "-D"))
		case strings.HasPrefix(a, "-B"):
			cfg.LibDir = take(&i, "-B")
		case a == "-e":
			cfg.Entry = take(&i, "-e")
		case strings.HasPrefix(a, "-Ttext="):
			cfg.Base = parseAddr(strings.TrimPrefix(a, "-Ttext="))
		case a == "-Ttext":
			cfg.Base = parseAddr(take(&i, "-Ttext"))
		case strings.HasPrefix(a, "--target="):
			cfg.OS = strings.TrimPrefix(a, "--target=")
		case strings.HasPrefix(a, "--format="):
			cfg.Format = strings.TrimPrefix(a, "--format=")
		case strings.HasPrefix(a, "-") && len(a) > 1:
			fatal("unknown option '%s'", a)
		default:
			cfg.Inputs = append(cfg.Inputs, a)
		}
	}
	switch cfg.OS {
	case "", "linux", "windows", "darwin":
	default:
		fatal("unknown target '%s' (expected linux, windows or darwin)", cfg.OS)
	}
	if err := driver.Compile(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
