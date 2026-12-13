package parse

import "github.com/rimsky-yamatov/fcc/internal/lex"

var typeKeywords = map[string]bool{
	"void": true, "char": true, "short": true, "int": true, "long": true,
	"signed": true, "unsigned": true, "_Bool": true, "float": true, "double": true, "typeof": true, "__typeof__": true, "__typeof": true, "struct": true,
	"union": true, "enum": true,
}

var qualifierKeywords = map[string]bool{
	"const": true, "volatile": true, "restrict": true, "__restrict": true,
	"__restrict__": true, "__const": true, "__volatile__": true,
	"inline": true, "__inline": true, "__inline__": true, "_Noreturn": true,
	"__extension__": true, "register": true, "auto": true,
}

var storageKeywords = map[string]bool{
	"typedef": true, "extern": true, "static": true,
}

// isTypeStart reports whether the token at offset n begins a declaration
// specifier.
func (p *parser) isTypeStartAt(n int) bool {
	t := p.peek(n)
	if t.Kind != lex.Ident {
		return false
	}
	if typeKeywords[t.Text] || qualifierKeywords[t.Text] || storageKeywords[t.Text] {
		return true
	}
	switch t.Text {
	case "__attribute__", "__import_dll":
		return true
	}
	return p.isTypedefName(t.Text)
}

func (p *parser) isTypeStart() bool { return p.isTypeStartAt(0) }
