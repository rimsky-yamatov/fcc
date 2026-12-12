package pp

import (
	"strings"

	"github.com/rimsky-yamatov/fcc/internal/lex"
)

const maxIncludeDepth = 100

func (p *PP) include(hash lex.Token, line []lex.Token, from string, out *[]lex.Token) error {
	name, angled, ok := includeTarget(line)
	if !ok {
		ex, err := p.expandAll(clone(line))
		if err != nil {
			return err
		}
		name, angled, ok = includeTarget(ex)
		if !ok {
			return errAt(hash, "#include expects \"FILENAME\" or <FILENAME>")
		}
	}
	f, found := p.Loader(name, angled, from)
	if !found {
		return errAt(hash, name+": no such file or directory")
	}
	if f.Lib != "" {
		p.LibHeaders[f.Lib] = true
	}
	if p.once[f.Path] {
		return nil
	}
	if p.depth >= maxIncludeDepth {
		return errAt(hash, "#include nested too deeply")
	}
	p.depth++
	err := p.Run(f, out)
	p.depth--
	return err
}

func includeTarget(line []lex.Token) (string, bool, bool) {
	if len(line) == 0 {
		return "", false, false
	}
	if line[0].Kind == lex.String {
		return string(line[0].Str), false, true
	}
	if line[0].Is("<") {
		var sb strings.Builder
		for _, t := range line[1:] {
			if t.Is(">") {
				return sb.String(), true, true
			}
			sb.WriteString(t.Text)
		}
	}
	return "", false, false
}
