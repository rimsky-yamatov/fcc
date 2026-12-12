package driver

import (
	"strings"

	"github.com/rimsky-yamatov/fcc/internal/pp"
)

func (c *Config) predefine(p *pp.PP) error {
	defs := [][2]string{
		{"__FCC__", "1"}, {"__fcc__", "1"}, {"__STDC__", "1"},
		{"__STDC_VERSION__", "199901L"}, {"__x86_64__", "1"}, {"__x86_64", "1"},
		{"__LP64__", "1"}, {"_LP64", "1"}, {"__CHAR_BIT__", "8"},
		{"__SIZEOF_POINTER__", "8"}, {"__SIZEOF_LONG__", "8"}, {"__SIZEOF_INT__", "4"},
		{"__BYTE_ORDER__", "1234"}, {"__ORDER_LITTLE_ENDIAN__", "1234"},
		{"__STDC_NO_COMPLEX__", "1"}, {"__STDC_NO_VLA__", "1"},
	}
	switch c.OS {
	case "windows":
		defs = append(defs, [2]string{"_WIN32", "1"}, [2]string{"_WIN64", "1"})
	case "darwin":
		defs = append(defs, [2]string{"__APPLE__", "1"}, [2]string{"__MACH__", "1"})
	default:
		defs = append(defs, [2]string{"__linux__", "1"}, [2]string{"__linux", "1"}, [2]string{"__unix__", "1"})
	}
	if c.Freestanding {
		defs = append(defs, [2]string{"__STDC_HOSTED__", "0"}, [2]string{"__FCC_FREESTANDING__", "1"})
	} else {
		defs = append(defs, [2]string{"__STDC_HOSTED__", "1"})
	}
	for _, d := range defs {
		if err := p.Define(d[0], d[1]); err != nil {
			return err
		}
	}
	for _, d := range c.Defines {
		name, val := d, "1"
		if i := strings.IndexByte(d, '='); i >= 0 {
			name, val = d[:i], d[i+1:]
		}
		if err := p.Define(name, val); err != nil {
			return err
		}
	}
	return nil
}
