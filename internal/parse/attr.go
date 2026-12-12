package parse

// skipAttribute consumes __attribute__((...)).
func (p *parser) skipAttribute() {
	p.next()
	if !p.isP("(") {
		return
	}
	depth := 0
	for {
		t := p.next()
		switch {
		case t.Is("("):
			depth++
		case t.Is(")"):
			depth--
			if depth == 0 {
				return
			}
		case t.Kind == 0:
			return
		}
	}
}
