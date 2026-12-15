package driver

import (
	"fmt"
	"os"

	"github.com/rimsky-yamatov/fcc/internal/bin"
	"github.com/rimsky-yamatov/fcc/internal/elf"
	"github.com/rimsky-yamatov/fcc/internal/elfobj"
	"github.com/rimsky-yamatov/fcc/internal/link"
	"github.com/rimsky-yamatov/fcc/internal/macho"
	"github.com/rimsky-yamatov/fcc/internal/pe"
)

func output(name string, data []byte, exec bool) error {
	if name == "" || name == "-" {
		_, err := os.Stdout.Write(data)
		return err
	}
	mode := os.FileMode(0o644)
	if exec {
		mode = 0o755
	}
	if err := os.WriteFile(name, data, mode); err != nil {
		return err
	}
	return os.Chmod(name, mode)
}

func defaultOutput(cfg *Config) string {
	if cfg.Output != "" {
		return cfg.Output
	}
	switch cfg.Format {
	case "obj":
		return "a.o"
	case "pe":
		return "a.exe"
	case "bin":
		return "a.bin"
	}
	return "a.out"
}

func writeImage(cfg *Config, img *link.Image) error {
	out := defaultOutput(cfg)
	switch cfg.Format {
	case "obj":
		return output(out, elfobj.Write(img), false)
	case "elf":
		data, err := elf.Write(img, cfg.Base)
		if err != nil {
			return err
		}
		return output(out, data, true)
	case "pe":
		data, err := pe.Write(img)
		if err != nil {
			return err
		}
		return output(out, data, true)
	case "macho":
		data, err := macho.Write(img)
		if err != nil {
			return err
		}
		return output(out, data, true)
	case "bin":
		base := cfg.Base
		data, _, err := bin.Write(img, base)
		if err != nil {
			return err
		}
		return output(out, data, false)
	}
	return fmt.Errorf("unsupported output format '%s'", cfg.Format)
}
