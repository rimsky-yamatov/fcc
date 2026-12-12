package ir

import "fmt"

// NewModule returns an empty module.
func NewModule() *Module { return &Module{Imports: map[string]string{}} }

func (m *Module) findFunc(name string) int {
	for i, f := range m.Funcs {
		if f.Name == name {
			return i
		}
	}
	return -1
}

func (m *Module) findGlobal(name string) int {
	for i, g := range m.Globals {
		if g.Name == name {
			return i
		}
	}
	return -1
}

// AddFunc adds f. A strong definition replaces a weak one; a weak definition
// is dropped when the symbol already exists.
func (m *Module) AddFunc(f *Func) error {
	if i := m.findFunc(f.Name); i >= 0 {
		old := m.Funcs[i]
		switch {
		case f.Weak:
			return nil
		case old.Weak:
			m.Funcs[i] = f
			return nil
		}
		return fmt.Errorf("multiple definition of '%s'", f.Name)
	}
	if m.findGlobal(f.Name) >= 0 {
		return fmt.Errorf("'%s' defined as both function and variable", f.Name)
	}
	m.Funcs = append(m.Funcs, f)
	return nil
}

// AddGlobal adds g. Uninitialised duplicates are merged (common symbols).
func (m *Module) AddGlobal(g *Global) error {
	if i := m.findGlobal(g.Name); i >= 0 {
		old := m.Globals[i]
		switch {
		case g.Weak:
			return nil
		case old.Weak:
			m.Globals[i] = g
			return nil
		case old.Data == nil && g.Data == nil:
			if g.Size > old.Size {
				old.Size = g.Size
			}
			return nil
		case old.Data == nil:
			m.Globals[i] = g
			return nil
		case g.Data == nil:
			return nil
		}
		return fmt.Errorf("multiple definition of '%s'", g.Name)
	}
	if m.findFunc(g.Name) >= 0 {
		return fmt.Errorf("'%s' defined as both function and variable", g.Name)
	}
	m.Globals = append(m.Globals, g)
	return nil
}
