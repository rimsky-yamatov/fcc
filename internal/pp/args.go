package pp

import "github.com/rimsky-yamatov/fcc/internal/lex"

// collectArgs reads the arguments of a function-like macro invocation from
// the token stack stk (top of stack at the end). The opening parenthesis has
// already been consumed. It returns the arguments, the closing parenthesis and
// the remaining stack.
func collectArgs(stk []lex.Token, name lex.Token) ([][]lex.Token, lex.Token, []lex.Token, error) {
	var args [][]lex.Token
	var cur []lex.Token
	depth := 1
	for len(stk) > 0 {
		t := stk[len(stk)-1]
		stk = stk[:len(stk)-1]
		if t.Kind == lex.NL {
			if len(cur) > 0 {
				t.Space = true
			}
			continue
		}
		if t.Kind == lex.Punct {
			switch t.Text {
			case "(":
				depth++
			case ")":
				depth--
				if depth == 0 {
					args = append(args, cur)
					return args, t, stk, nil
				}
			case ",":
				if depth == 1 {
					args = append(args, cur)
					cur = nil
					continue
				}
			}
		}
		cur = append(cur, t)
	}
	return nil, lex.Token{}, nil, errAt(name, "unterminated argument list invoking macro \""+name.Text+"\"")
}

func reverse(in []lex.Token) []lex.Token {
	out := make([]lex.Token, len(in))
	for i, t := range in {
		out[len(in)-1-i] = t
	}
	return out
}

func clone(in []lex.Token) []lex.Token {
	return append([]lex.Token(nil), in...)
}
