package pp

import "github.com/rimsky-yamatov/fcc/internal/lex"

// Run preprocesses f and appends the resulting tokens to out.
func (p *PP) Run(f *File, out *[]lex.Token) error {
	toks, err := lex.Lex(f.Path, f.Data)
	if err != nil {
		return err
	}
	base := len(p.cond)
	var region []lex.Token
	flush := func() error {
		if len(region) == 0 {
			return nil
		}
		ex, err := p.expandAll(region)
		region = nil
		if err != nil {
			return err
		}
		for _, t := range ex {
			if t.Kind != lex.NL {
				*out = append(*out, t)
			}
		}
		return nil
	}
	for i := 0; i < len(toks); {
		t := toks[i]
		if t.Is("#") && t.BOL {
			if err := flush(); err != nil {
				return err
			}
			j := i + 1
			for j < len(toks) && toks[j].Kind != lex.NL {
				j++
			}
			if err := p.directive(t, toks[i+1:j], f.Path, out); err != nil {
				return err
			}
			i = j
			continue
		}
		if p.active() {
			region = append(region, t)
		}
		i++
	}
	if err := flush(); err != nil {
		return err
	}
	if len(p.cond) != base {
		return &lex.Error{File: f.Path, Line: toks[len(toks)-1].Line, Msg: "unterminated conditional directive"}
	}
	return nil
}

// Preprocess runs f and terminates the token stream with EOF.
func (p *PP) Preprocess(f *File) ([]lex.Token, error) {
	var out []lex.Token
	if err := p.Run(f, &out); err != nil {
		return nil, err
	}
	out = append(out, lex.Token{Kind: lex.EOF, File: f.Path})
	return out, nil
}
