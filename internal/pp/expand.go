package pp

import (
	"strconv"
	"time"

	"github.com/rimsky-yamatov/fcc/internal/lex"
)

var buildTime = time.Now()

// expandAll fully macro-expands toks.
func (p *PP) expandAll(in []lex.Token) ([]lex.Token, error) {
	stk := reverse(in)
	var out []lex.Token
	for len(stk) > 0 {
		t := stk[len(stk)-1]
		stk = stk[:len(stk)-1]
		if t.Kind != lex.Ident {
			out = append(out, t)
			continue
		}
		switch t.Text {
		case "__LINE__":
			t.Kind, t.Text = lex.Number, strconv.Itoa(t.Line)
			out = append(out, t)
			continue
		case "__COUNTER__":
			t.Kind, t.Text = lex.Number, strconv.Itoa(p.counter)
			p.counter++
			out = append(out, t)
			continue
		case "__DATE__":
			t.Kind, t.Str, t.Text = lex.String, []byte(buildTime.Format("Jan _2 2006")), strconv.Quote(buildTime.Format("Jan _2 2006"))
			out = append(out, t)
			continue
		case "__TIME__":
			t.Kind, t.Str, t.Text = lex.String, []byte(buildTime.Format("15:04:05")), strconv.Quote(buildTime.Format("15:04:05"))
			out = append(out, t)
			continue
		case "__FILE__":
			t.Kind, t.Str, t.Text = lex.String, []byte(t.File), strconv.Quote(t.File)
			out = append(out, t)
			continue
		}
		m := p.macros[t.Text]
		if m == nil || hidden(t, t.Text) {
			out = append(out, t)
			continue
		}
		if !m.funcLike {
			body := withHide(m.body, append(append([]string(nil), t.Hide...), m.name))
			for i := range body {
				body[i].File, body[i].Line = t.File, t.Line
			}
			if len(body) > 0 {
				body[0].Space = t.Space
			}
			stk = append(stk, reverse(body)...)
			continue
		}
		k := len(stk) - 1
		for k >= 0 && stk[k].Kind == lex.NL {
			k--
		}
		if k < 0 || !stk[k].Is("(") {
			out = append(out, t)
			continue
		}
		stk = stk[:k]
		args, rparen, rest, err := collectArgs(stk, t)
		if err != nil {
			return nil, err
		}
		stk = rest
		sub, err := p.substitute(m, args, t)
		if err != nil {
			return nil, err
		}
		hs := append(intersect(t.Hide, rparen.Hide), m.name)
		sub = withHide(sub, hs)
		if len(sub) > 0 {
			sub[0].Space = t.Space
		}
		stk = append(stk, reverse(sub)...)
	}
	return out, nil
}
