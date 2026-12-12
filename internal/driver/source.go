package driver

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/rimsky-yamatov/fcc"
	"github.com/rimsky-yamatov/fcc/internal/pp"
)

const embeddedPrefix = "<lib>/"

type sources struct {
	cfg *Config
}

func (s *sources) readLib(rel string) ([]byte, bool) {
	if s.cfg.LibDir != "" {
		data, err := os.ReadFile(filepath.Join(s.cfg.LibDir, filepath.FromSlash(rel)))
		return data, err == nil
	}
	data, err := fcc.Assets.ReadFile(rel)
	return data, err == nil
}

func libName(name string) string {
	if strings.Contains(name, "/") || !strings.HasSuffix(name, ".h") {
		return ""
	}
	return strings.TrimSuffix(name, ".h")
}

// loader resolves #include directives.
func (s *sources) loader(name string, angled bool, from string) (*pp.File, bool) {
	if !angled {
		if strings.HasPrefix(from, embeddedPrefix) {
			if data, ok := s.readLib(path.Join("lib", name)); ok {
				return &pp.File{Path: embeddedPrefix + name, Data: data, Lib: libName(name)}, true
			}
		} else if data, err := os.ReadFile(filepath.Join(filepath.Dir(from), name)); err == nil {
			return &pp.File{Path: filepath.Join(filepath.Dir(from), name), Data: data}, true
		}
	}
	for _, dir := range s.cfg.IncDirs {
		p := filepath.Join(dir, name)
		if data, err := os.ReadFile(p); err == nil {
			return &pp.File{Path: p, Data: data}, true
		}
	}
	if data, ok := s.readLib(path.Join("lib", name)); ok {
		return &pp.File{Path: embeddedPrefix + name, Data: data, Lib: libName(name)}, true
	}
	return nil, false
}
