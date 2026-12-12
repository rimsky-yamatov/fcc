package pp

import "github.com/rimsky-yamatov/fcc/internal/lex"

// define handles the tokens following #define.
func (p *PP) define(at lex.Token, line []lex.Token) error {
	if len(line) == 0 || line[0].Kind != lex.Ident {
		return errAt(at, "macro name missing in #define")
	}
	m := &macro{name: line[0].Text}
	rest := line[1:]
	if len(rest) > 0 && rest[0].Is("(") && !rest[0].Space {
		m.funcLike = true
		i := 1
		closed := false
		for i < len(rest) && !closed {
			t := rest[i]
			switch {
			case t.Is(")"):
				closed = true
			case t.Is(","):
			case t.Is("..."):
				m.variadic = true
				m.params = append(m.params, "__VA_ARGS__")
			case t.Kind == lex.Ident:
				m.params = append(m.params, t.Text)
				if i+1 < len(rest) && rest[i+1].Is("...") {
					m.variadic = true
					i++
				}
			default:
				return errAt(t, "invalid token in macro parameter list")
			}
			i++
		}
		if !closed {
			return errAt(at, "missing ')' in macro parameter list")
		}
		rest = rest[i:]
	}
	m.body = clone(rest)
	if len(m.body) > 0 {
		m.body[0].Space = false
	}
	p.macros[m.name] = m
	return nil
}
