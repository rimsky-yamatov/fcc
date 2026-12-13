package parse

import "github.com/rimsky-yamatov/fcc/internal/lex"

// skipAttribute consumes __attribute__((...)) and reports whether it
// contained the packed attribute.
func (p *parser) skipAttribute() bool {
	p.next()
	if !p.isP("(") {
		return false
	}
	packed := false
	depth := 0
	for {
		t := p.next()
		switch {
		case t.Is("("):
			depth++
		case t.Is(")"):
			depth--
			if depth == 0 {
				return packed
			}
		case t.Kind == lex.EOF:
			return packed
		case t.Kind == lex.Ident && (t.Text == "packed" || t.Text == "__packed__"):
			packed = true
		}
	}
}
