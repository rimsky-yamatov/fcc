package lex

import "testing"

func TestLexBasic(t *testing.T) {
	toks, err := Lex("t.c", []byte("int x = 0x1F + 'a'; // c\n\"a\\n\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, k := range toks {
		if k.Kind != NL {
			texts = append(texts, k.Text)
		}
	}
	want := []string{"int", "x", "=", "0x1F", "+", "'a'", ";", "\"a\\n\""}
	if len(texts) != len(want) {
		t.Fatalf("got %v", texts)
	}
	for i := range want {
		if texts[i] != want[i] {
			t.Fatalf("token %d: got %q want %q", i, texts[i], want[i])
		}
	}
}

func TestLexSplice(t *testing.T) {
	toks, err := Lex("t.c", []byte("a \\\nb\nc"))
	if err != nil {
		t.Fatal(err)
	}
	if toks[2].Kind != NL || toks[3].Line != 3 {
		t.Fatalf("unexpected tokens: %+v", toks)
	}
}
