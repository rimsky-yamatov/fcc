package pp

import "github.com/rimsky-yamatov/fcc/internal/lex"

// File is a source file handed to the preprocessor by a Loader.
type File struct {
	Path string
	Data []byte
	// Lib is the header's base name (for example "stdio") when the file
	// comes from the built-in library, and empty otherwise.
	Lib string
}

// Loader locates an include file. from is the path of the including file.
type Loader func(name string, angled bool, from string) (*File, bool)

type condState struct {
	parentActive bool
	active       bool
	taken        bool
	seenElse     bool
}

// PP is a preprocessor instance.
type PP struct {
	Loader Loader
	// LibHeaders records every library header that was included.
	LibHeaders map[string]bool

	macros map[string]*macro
	once   map[string]bool
	cond   []condState
	depth  int
	// counter backs __COUNTER__.
	counter int
}

// New creates a preprocessor that resolves includes through loader.
func New(loader Loader) *PP {
	return &PP{
		Loader:     loader,
		LibHeaders: map[string]bool{},
		macros:     map[string]*macro{},
		once:       map[string]bool{},
	}
}

func (p *PP) active() bool {
	return len(p.cond) == 0 || p.cond[len(p.cond)-1].active
}

func (p *PP) isDefined(name string) bool {
	_, ok := p.macros[name]
	return ok
}

// Undef removes a macro.
func (p *PP) Undef(name string) { delete(p.macros, name) }

// Define adds an object-like macro from a name and replacement text.
func (p *PP) Define(name, value string) error {
	toks, err := lex.Lex("<command-line>", []byte(value))
	if err != nil {
		return err
	}
	var body []lex.Token
	for _, t := range toks {
		if t.Kind != lex.NL {
			body = append(body, t)
		}
	}
	if len(body) > 0 {
		body[0].Space = false
	}
	p.macros[name] = &macro{name: name, body: body}
	return nil
}
