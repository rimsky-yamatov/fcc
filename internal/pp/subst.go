package pp

import "github.com/rimsky-yamatov/fcc/internal/lex"

// substitute builds the replacement list of function-like macro m for the
// given (unexpanded) arguments.
func (p *PP) substitute(m *macro, args [][]lex.Token, at lex.Token) ([]lex.Token, error) {
	nfixed := len(m.params)
	if m.variadic {
		nfixed--
	}
	if len(m.params) == 0 && len(args) == 1 && len(args[0]) == 0 {
		args = nil
	}
	if len(args) < nfixed || (!m.variadic && len(args) > nfixed) {
		return nil, errAt(at, "macro \""+m.name+"\" passed wrong number of arguments")
	}
	bound := make([][]lex.Token, len(m.params))
	for i := 0; i < nfixed; i++ {
		bound[i] = args[i]
	}
	if m.variadic {
		var va []lex.Token
		for i := nfixed; i < len(args); i++ {
			if i > nfixed {
				va = append(va, lex.Token{Kind: lex.Punct, Text: ",", File: at.File, Line: at.Line})
			}
			va = append(va, args[i]...)
		}
		bound[nfixed] = va
	}
	expanded := make([][]lex.Token, len(bound))
	getExpanded := func(i int) ([]lex.Token, error) {
		if expanded[i] == nil {
			ex, err := p.expandAll(clone(bound[i]))
			if err != nil {
				return nil, err
			}
			if ex == nil {
				ex = []lex.Token{}
			}
			expanded[i] = ex
		}
		return expanded[i], nil
	}

	body := m.body
	var res []lex.Token
	lhsEmpty := false
	for i := 0; i < len(body); i++ {
		t := body[i]
		if t.Is("#") && i+1 < len(body) && body[i+1].Kind == lex.Ident && m.paramIndex(body[i+1].Text) >= 0 {
			res = append(res, stringize(bound[m.paramIndex(body[i+1].Text)], at))
			i++
			continue
		}
		if t.Is("##") && i+1 < len(body) && len(res) > 0 || t.Is("##") && lhsEmpty && i+1 < len(body) {
			rhs := []lex.Token{body[i+1]}
			ri := -1
			if body[i+1].Kind == lex.Ident {
				ri = m.paramIndex(body[i+1].Text)
			}
			if ri >= 0 {
				rhs = bound[ri]
			}
			i++
			if ri >= 0 && m.variadic && ri == len(m.params)-1 && len(rhs) == 0 && len(res) > 0 && res[len(res)-1].Is(",") {
				res = res[:len(res)-1]
				lhsEmpty = false
				continue
			}
			if len(rhs) == 0 {
				continue
			}
			if ri >= 0 && m.variadic && ri == len(m.params)-1 && len(res) > 0 && res[len(res)-1].Is(",") {
				res = append(res, rhs...)
				continue
			}
			if lhsEmpty {
				res = append(res, rhs...)
				lhsEmpty = false
				continue
			}
			joined, err := paste(res[len(res)-1], rhs[0])
			if err != nil {
				return nil, err
			}
			res[len(res)-1] = joined
			res = append(res, rhs[1:]...)
			continue
		}
		if t.Kind == lex.Ident {
			if pi := m.paramIndex(t.Text); pi >= 0 {
				nextPaste := i+1 < len(body) && body[i+1].Is("##")
				prevPaste := i > 0 && body[i-1].Is("##")
				var arg []lex.Token
				if nextPaste || prevPaste {
					arg = bound[pi]
				} else {
					ex, err := getExpanded(pi)
					if err != nil {
						return nil, err
					}
					arg = ex
				}
				if len(arg) > 0 {
					first := arg[0]
					first.Space = t.Space
					arg = append([]lex.Token{first}, arg[1:]...)
				}
				res = append(res, arg...)
				lhsEmpty = nextPaste && len(arg) == 0
				continue
			}
		}
		lhsEmpty = false
		res = append(res, t)
	}
	for i := range res {
		res[i].File, res[i].Line = at.File, at.Line
	}
	return res, nil
}
