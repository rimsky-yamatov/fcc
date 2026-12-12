// Package lex implements the C tokenizer used by the preprocessor and parser.
package lex

import "fmt"

// Kind classifies a token.
type Kind uint8

const (
	EOF Kind = iota
	NL
	Ident
	Number
	Char
	String
	Punct
)

// Token is a single lexical element.
type Token struct {
	Kind  Kind
	Text  string
	Str   []byte // decoded contents of a string literal
	Val   int64  // value of a character constant
	File  string
	Line  int
	BOL   bool     // first token on its line
	Space bool     // preceded by white space
	Hide  []string // macros that must not be expanded for this token
}

// Error is a diagnostic with a source position.
type Error struct {
	File string
	Line int
	Msg  string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s:%d: error: %s", e.File, e.Line, e.Msg)
}

// Is reports whether the token is the punctuator s.
func (t Token) Is(s string) bool { return t.Kind == Punct && t.Text == s }
