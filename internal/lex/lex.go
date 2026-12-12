package lex

// Lex splits src into tokens. Newlines are kept as NL tokens so that the
// preprocessor can recognise directives.
func Lex(file string, src []byte) ([]Token, error) {
	s, lines := splice(src)
	n := len(s)
	var toks []Token
	bol, space := true, false
	add := func(t Token, pos int) {
		t.File = file
		t.Line = lines[pos]
		t.BOL = bol
		t.Space = space
		bol, space = false, false
		toks = append(toks, t)
	}
	i := 0
	for i < n {
		c := s[i]
		switch {
		case c == '\n':
			toks = append(toks, Token{Kind: NL, File: file, Line: lines[i]})
			bol, space = true, false
			i++
		case c == ' ' || c == '\t' || c == '\r' || c == '\f' || c == '\v':
			space = true
			i++
		case c == '/' && i+1 < n && s[i+1] == '/':
			for i < n && s[i] != '\n' {
				i++
			}
			space = true
		case c == '/' && i+1 < n && s[i+1] == '*':
			start := i
			i += 2
			for i+1 < n && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			if i+1 >= n {
				return nil, &Error{file, lines[start], "unterminated comment"}
			}
			i += 2
			space = true
		case isIdStart(c):
			j := i
			for j < n && isIdChar(s[j]) {
				j++
			}
			text := string(s[i:j])
			if text == "L" && j < n && (s[j] == '"' || s[j] == '\'') {
				i = j
				continue
			}
			add(Token{Kind: Ident, Text: text}, i)
			i = j
		case isDigit(c) || (c == '.' && i+1 < n && isDigit(s[i+1])):
			j := i
			for j < n {
				d := s[j]
				if (d == '+' || d == '-') && j > i && isExpChar(s[j-1]) {
					j++
					continue
				}
				if isIdChar(d) || d == '.' {
					j++
					continue
				}
				break
			}
			add(Token{Kind: Number, Text: string(s[i:j])}, i)
			i = j
		case c == '"':
			t, ni, err := scanString(file, s, lines, i)
			if err != nil {
				return nil, err
			}
			add(t, i)
			i = ni
		case c == '\'':
			t, ni, err := scanChar(file, s, lines, i)
			if err != nil {
				return nil, err
			}
			add(t, i)
			i = ni
		default:
			p := punctAt(s, i)
			if p == "" {
				return nil, &Error{file, lines[i], "stray character in program"}
			}
			add(Token{Kind: Punct, Text: p}, i)
			i += len(p)
		}
	}
	return toks, nil
}

func isExpChar(c byte) bool { return c == 'e' || c == 'E' || c == 'p' || c == 'P' }
