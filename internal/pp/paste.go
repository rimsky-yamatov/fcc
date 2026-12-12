package pp

import (
	"strings"

	"github.com/rimsky-yamatov/fcc/internal/lex"
)

// paste implements the ## operator for two tokens.
func paste(a, b lex.Token) (lex.Token, error) {
	text := a.Text + b.Text
	toks, err := lex.Lex(a.File, []byte(text))
	if err != nil {
		return a, errAt(a, "pasting \""+a.Text+"\" and \""+b.Text+"\" does not give a valid token")
	}
	var real []lex.Token
	for _, t := range toks {
		if t.Kind != lex.NL {
			real = append(real, t)
		}
	}
	if len(real) != 1 {
		return a, errAt(a, "pasting \""+a.Text+"\" and \""+b.Text+"\" does not give a valid token")
	}
	t := real[0]
	t.File, t.Line, t.Space, t.BOL = a.File, a.Line, a.Space, false
	t.Hide = union(a.Hide, b.Hide)
	return t, nil
}

// stringize implements the # operator.
func stringize(toks []lex.Token, at lex.Token) lex.Token {
	var sb strings.Builder
	for i, t := range toks {
		if i > 0 && t.Space {
			sb.WriteByte(' ')
		}
		if t.Kind == lex.String || t.Kind == lex.Char {
			for _, c := range []byte(t.Text) {
				if c == '"' || c == '\\' {
					sb.WriteByte('\\')
				}
				sb.WriteByte(c)
			}
		} else {
			sb.WriteString(t.Text)
		}
	}
	s := sb.String()
	var lit strings.Builder
	lit.WriteByte('"')
	for _, c := range []byte(s) {
		if c == '"' || c == '\\' {
			lit.WriteByte('\\')
		}
		lit.WriteByte(c)
	}
	lit.WriteByte('"')
	return lex.Token{Kind: lex.String, Str: []byte(s), Text: lit.String(), File: at.File, Line: at.Line, Space: at.Space}
}
