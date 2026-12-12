package pp

import "github.com/rimsky-yamatov/fcc/internal/lex"

func hidden(t lex.Token, name string) bool {
	for _, h := range t.Hide {
		if h == name {
			return true
		}
	}
	return false
}

func union(a, b []string) []string {
	if len(a) == 0 {
		return b
	}
	out := append([]string(nil), a...)
	for _, x := range b {
		dup := false
		for _, y := range out {
			if x == y {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, x)
		}
	}
	return out
}

func intersect(a, b []string) []string {
	var out []string
	for _, x := range a {
		for _, y := range b {
			if x == y {
				out = append(out, x)
				break
			}
		}
	}
	return out
}

// withHide returns a copy of toks whose hide sets additionally contain set.
func withHide(toks []lex.Token, set []string) []lex.Token {
	out := make([]lex.Token, len(toks))
	for i, t := range toks {
		t.Hide = union(t.Hide, set)
		out[i] = t
	}
	return out
}
