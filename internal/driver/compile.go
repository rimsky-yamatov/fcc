package driver

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/rimsky-yamatov/fcc/internal/ir"
	"github.com/rimsky-yamatov/fcc/internal/irgen"
	"github.com/rimsky-yamatov/fcc/internal/parse"
	"github.com/rimsky-yamatov/fcc/internal/pp"
	"github.com/rimsky-yamatov/fcc/internal/x64"
)

// freestandingBodies lists the library modules that need no operating system.
var freestandingBodies = map[string]bool{"string": true, "ctype": true, "math": true}

type compiler struct {
	cfg  *Config
	src  *sources
	mod  *ir.Module
	tus  int
	done map[string]bool
}

// translate compiles one source file into the shared module.
func (c *compiler) translate(f *pp.File, weak bool) (map[string]bool, error) {
	p := pp.New(c.src.loader)
	if err := c.cfg.predefine(p); err != nil {
		return nil, err
	}
	toks, err := p.Preprocess(f)
	if err != nil {
		return nil, err
	}
	c.tus++
	unit, err := parse.Parse(f.Path, toks, parse.Options{ID: c.tus})
	if err != nil {
		return nil, err
	}
	if err := irgen.Generate(c.mod, unit, irgen.Options{ID: c.tus, Weak: weak, OS: c.cfg.OS}); err != nil {
		return nil, err
	}
	return p.LibHeaders, nil
}

// buildModule compiles the inputs and every library module they need.
func (c *compiler) buildModule() error {
	pending := map[string]bool{}
	for _, in := range c.cfg.Inputs {
		data, err := os.ReadFile(in)
		if err != nil {
			return err
		}
		libs, err := c.translate(&pp.File{Path: in, Data: data}, false)
		if err != nil {
			return err
		}
		for k := range libs {
			pending[k] = true
		}
	}
	if c.cfg.Object {
		return nil
	}
	if !c.cfg.Freestanding {
		pending["start"] = true
		pending["fcc_sys"] = true
	}
	for len(pending) > 0 {
		var name string
		for k := range pending {
			name = k
			break
		}
		delete(pending, name)
		if c.done[name] {
			continue
		}
		c.done[name] = true
		if c.cfg.Freestanding && !freestandingBodies[name] {
			continue
		}
		rel := path.Join("include", name+".c")
		data, ok := c.src.readLib(rel)
		if !ok {
			continue
		}
		libs, err := c.translate(&pp.File{Path: embeddedPrefix + name + ".c", Data: data}, true)
		if err != nil {
			return err
		}
		for k := range libs {
			if !c.done[k] {
				pending[k] = true
			}
		}
	}
	return nil
}

// Compile runs the whole pipeline described by cfg.
func Compile(cfg Config) error {
	if cfg.OS == "" {
		cfg.OS = HostOS()
	}
	if cfg.Format == "" {
		cfg.Format = DefaultFormat(cfg.OS)
	}
	if cfg.Object {
		cfg.Format = "obj"
		if cfg.OS != "linux" {
			return fmt.Errorf("object output is only supported for the linux target")
		}
		if cfg.Output == "" && len(cfg.Inputs) == 1 {
			cfg.Output = strings.TrimSuffix(cfg.Inputs[0], filepath.Ext(cfg.Inputs[0])) + ".o"
		}
	}
	if len(cfg.Inputs) == 0 {
		return fmt.Errorf("no input files")
	}
	c := &compiler{cfg: &cfg, src: &sources{cfg: &cfg}, mod: ir.NewModule(), done: map[string]bool{}}
	if err := c.buildModule(); err != nil {
		return err
	}
	if cfg.EmitIR {
		return output(cfg.Output, []byte(c.mod.String()), false)
	}
	img, err := x64.Generate(c.mod, x64.Options{OS: cfg.OS, Freestanding: cfg.Freestanding, Entry: cfg.Entry, Object: cfg.Object})
	if err != nil {
		return err
	}
	return writeImage(&cfg, img)
}
