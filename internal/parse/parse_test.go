package parse

import (
	"testing"

	"github.com/rimsky-yamatov/fcc/internal/pp"
)

func parseSrc(t *testing.T, src string) error {
	t.Helper()
	p := pp.New(func(string, bool, string) (*pp.File, bool) { return nil, false })
	toks, err := p.Preprocess(&pp.File{Path: "t.c", Data: []byte(src)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = Parse("t.c", toks, Options{})
	return err
}

func TestParseOK(t *testing.T) {
	src := `
typedef struct node { int v; struct node *next; } node;
enum { A, B = 5, C };
static int tbl[] = {1, 2, [5] = 7};
struct P { int x, y; } pt = { .y = 2, .x = 1 };
int (*fp)(int, char *);
int add(int a, int b) { return a + b; }
int main(void) {
	node n = {3, 0};
	int i, s = 0;
	for (i = 0; i < 10; i++) { if (i & 1) continue; s += tbl[i % 3] * add(i, C); }
	switch (s) { case 1: s++; break; default: s--; }
	char *p = "hi";
	return s + (int)sizeof(node) + p[0] + n.v;
}
`
	if err := parseSrc(t, src); err != nil {
		t.Fatal(err)
	}
}

func TestParseErrors(t *testing.T) {
	for _, src := range []string{
		"int main(void) { return x; }",
		"int f(void) { int a; a.b = 1; }",
		"int f(void) { return 1 }",
	} {
		if err := parseSrc(t, src); err == nil {
			t.Errorf("expected error for %q", src)
		}
	}
}
