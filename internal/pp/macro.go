// Package pp implements the C preprocessor.
package pp

import "github.com/rimsky-yamatov/fcc/internal/lex"

type macro struct {
	name     string
	funcLike bool
	variadic bool
	params   []string
	body     []lex.Token
}

func (m *macro) paramIndex(name string) int {
	for i, p := range m.params {
		if p == name {
			return i
		}
	}
	return -1
}

func errAt(t lex.Token, msg string) error {
	return &lex.Error{File: t.File, Line: t.Line, Msg: msg}
}
