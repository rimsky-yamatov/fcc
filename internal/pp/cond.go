package pp

import (
	"strconv"
	"strings"

	"github.com/rimsky-yamatov/fcc/internal/lex"
)

// evalIf evaluates the controlling expression of #if / #elif.
func (p *PP) evalIf(at lex.Token, line []lex.Token) (bool, error) {
	var toks []lex.Token
	for i := 0; i < len(line); i++ {
		t := line[i]
		if t.Kind == lex.Ident && t.Text == "defined" {
			j := i + 1
			paren := false
			if j < len(line) && line[j].Is("(") {
				paren = true
				j++
			}
			if j >= len(line) || line[j].Kind != lex.Ident {
				return false, errAt(t, "operator \"defined\" requires an identifier")
			}
			name := line[j].Text
			if paren {
				j++
				if j >= len(line) || !line[j].Is(")") {
					return false, errAt(t, "missing ')' after \"defined\"")
				}
			}
			v := "0"
			if p.isDefined(name) {
				v = "1"
			}
			toks = append(toks, lex.Token{Kind: lex.Number, Text: v, File: t.File, Line: t.Line})
			i = j
			continue
		}
		toks = append(toks, t)
	}
	ex, err := p.expandAll(toks)
	if err != nil {
		return false, err
	}
	var clean []lex.Token
	for _, t := range ex {
		if t.Kind != lex.NL {
			clean = append(clean, t)
		}
	}
	e := &ifExpr{toks: clean, at: at}
	v, err := e.ternary()
	if err != nil {
		return false, err
	}
	if e.pos < len(e.toks) {
		return false, errAt(e.toks[e.pos], "unexpected token in #if expression")
	}
	return v != 0, nil
}

type ifExpr struct {
	toks []lex.Token
	pos  int
	at   lex.Token
}

func (e *ifExpr) peekIs(s string) bool {
	return e.pos < len(e.toks) && e.toks[e.pos].Is(s)
}

func (e *ifExpr) ternary() (int64, error) {
	c, err := e.binary(0)
	if err != nil {
		return 0, err
	}
	if !e.peekIs("?") {
		return c, nil
	}
	e.pos++
	a, err := e.ternary()
	if err != nil {
		return 0, err
	}
	if !e.peekIs(":") {
		return 0, errAt(e.at, "expected ':' in #if expression")
	}
	e.pos++
	b, err := e.ternary()
	if err != nil {
		return 0, err
	}
	if c != 0 {
		return a, nil
	}
	return b, nil
}

var binPrec = map[string]int{
	"||": 1, "&&": 2, "|": 3, "^": 4, "&": 5,
	"==": 6, "!=": 6, "<": 7, ">": 7, "<=": 7, ">=": 7,
	"<<": 8, ">>": 8, "+": 9, "-": 9, "*": 10, "/": 10, "%": 10,
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func (e *ifExpr) binary(minPrec int) (int64, error) {
	l, err := e.unary()
	if err != nil {
		return 0, err
	}
	for e.pos < len(e.toks) {
		t := e.toks[e.pos]
		prec, ok := binPrec[t.Text]
		if t.Kind != lex.Punct || !ok || prec <= minPrec {
			break
		}
		e.pos++
		r, err := e.binary(prec)
		if err != nil {
			return 0, err
		}
		switch t.Text {
		case "||":
			l = b2i(l != 0 || r != 0)
		case "&&":
			l = b2i(l != 0 && r != 0)
		case "|":
			l |= r
		case "^":
			l ^= r
		case "&":
			l &= r
		case "==":
			l = b2i(l == r)
		case "!=":
			l = b2i(l != r)
		case "<":
			l = b2i(l < r)
		case ">":
			l = b2i(l > r)
		case "<=":
			l = b2i(l <= r)
		case ">=":
			l = b2i(l >= r)
		case "<<":
			l <<= uint(r & 63)
		case ">>":
			l >>= uint(r & 63)
		case "+":
			l += r
		case "-":
			l -= r
		case "*":
			l *= r
		case "/", "%":
			if r == 0 {
				return 0, errAt(t, "division by zero in #if expression")
			}
			if t.Text == "/" {
				l /= r
			} else {
				l %= r
			}
		}
	}
	return l, nil
}

func (e *ifExpr) unary() (int64, error) {
	if e.pos >= len(e.toks) {
		return 0, errAt(e.at, "unexpected end of #if expression")
	}
	t := e.toks[e.pos]
	e.pos++
	switch {
	case t.Is("("):
		v, err := e.ternary()
		if err != nil {
			return 0, err
		}
		if !e.peekIs(")") {
			return 0, errAt(t, "missing ')' in #if expression")
		}
		e.pos++
		return v, nil
	case t.Is("-"), t.Is("+"), t.Is("~"), t.Is("!"):
		v, err := e.unary()
		if err != nil {
			return 0, err
		}
		switch t.Text {
		case "-":
			return -v, nil
		case "~":
			return ^v, nil
		case "!":
			return b2i(v == 0), nil
		}
		return v, nil
	case t.Kind == lex.Number:
		return parseInt(t)
	case t.Kind == lex.Char:
		return t.Val, nil
	case t.Kind == lex.Ident:
		return 0, nil
	}
	return 0, errAt(t, "unexpected token in #if expression")
}

func parseInt(t lex.Token) (int64, error) {
	s := strings.TrimRight(t.Text, "uUlL")
	v, err := strconv.ParseUint(s, 0, 64)
	if err != nil {
		return 0, errAt(t, "invalid integer constant \""+t.Text+"\"")
	}
	return int64(v), nil
}
