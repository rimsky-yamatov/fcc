package pp

import (
	"fmt"
	"os"
	"strings"

	"github.com/rimsky-yamatov/fcc/internal/lex"
)

// directive processes one preprocessing directive. line holds the tokens
// after the '#'.
func (p *PP) directive(hash lex.Token, line []lex.Token, from string, out *[]lex.Token) error {
	if len(line) == 0 || line[0].Kind != lex.Ident {
		return nil // null directive or "# 12 "file"" line marker
	}
	name := line[0].Text
	line = line[1:]
	switch name {
	case "if", "ifdef", "ifndef":
		st := condState{parentActive: p.active()}
		if st.parentActive {
			var v bool
			var err error
			switch name {
			case "if":
				v, err = p.evalIf(hash, line)
				if err != nil {
					return err
				}
			default:
				if len(line) == 0 || line[0].Kind != lex.Ident {
					return errAt(hash, "macro name missing in #"+name)
				}
				v = p.isDefined(line[0].Text)
				if name == "ifndef" {
					v = !v
				}
			}
			st.active, st.taken = v, v
		}
		p.cond = append(p.cond, st)
		return nil
	case "elif", "else":
		if len(p.cond) == 0 {
			return errAt(hash, "#"+name+" without #if")
		}
		st := &p.cond[len(p.cond)-1]
		if st.seenElse {
			return errAt(hash, "#"+name+" after #else")
		}
		if name == "else" {
			st.seenElse = true
			st.active = st.parentActive && !st.taken
			st.taken = true
			return nil
		}
		if !st.parentActive || st.taken {
			st.active = false
			return nil
		}
		v, err := p.evalIf(hash, line)
		if err != nil {
			return err
		}
		st.active, st.taken = v, v
		return nil
	case "endif":
		if len(p.cond) == 0 {
			return errAt(hash, "#endif without #if")
		}
		p.cond = p.cond[:len(p.cond)-1]
		return nil
	}
	if !p.active() {
		return nil
	}
	switch name {
	case "include":
		return p.include(hash, line, from, out)
	case "define":
		return p.define(hash, line)
	case "undef":
		if len(line) == 0 || line[0].Kind != lex.Ident {
			return errAt(hash, "macro name missing in #undef")
		}
		delete(p.macros, line[0].Text)
	case "error":
		return errAt(hash, "#error "+joinText(line))
	case "warning":
		fmt.Fprintf(os.Stderr, "%s:%d: warning: %s\n", hash.File, hash.Line, joinText(line))
	case "pragma":
		if len(line) > 0 && line[0].Kind == lex.Ident && line[0].Text == "once" {
			p.once[from] = true
		}
		if len(line) > 0 && line[0].Kind == lex.Ident && line[0].Text == "pack" {
			// hand the pragma to the parser as __fcc_pack(...)
			id := line[0]
			id.Text, id.BOL = "__fcc_pack", false
			*out = append(*out, id)
			*out = append(*out, line[1:]...)
		}
	case "line", "ident":
	default:
		return errAt(hash, "invalid preprocessing directive #"+name)
	}
	return nil
}

func joinText(toks []lex.Token) string {
	var sb strings.Builder
	for i, t := range toks {
		if i > 0 && t.Space {
			sb.WriteByte(' ')
		}
		sb.WriteString(t.Text)
	}
	return sb.String()
}
