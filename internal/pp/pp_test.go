package pp

import (
	"strings"
	"testing"

	"github.com/rimsky-yamatov/fcc/internal/lex"
)

func run(t *testing.T, src string) string {
	t.Helper()
	p := New(func(name string, angled bool, from string) (*File, bool) {
		if name == "inc.h" {
			return &File{Path: "inc.h", Data: []byte("#define FROM_INC 7\n")}, true
		}
		return nil, false
	})
	toks, err := p.Preprocess(&File{Path: "t.c", Data: []byte(src)})
	if err != nil {
		t.Fatal(err)
	}
	var parts []string
	for _, k := range toks {
		if k.Kind != lex.EOF {
			parts = append(parts, k.Text)
		}
	}
	return strings.Join(parts, " ")
}

func TestObjectMacro(t *testing.T) {
	if got := run(t, "#define A 1 + 2\nA A"); got != "1 + 2 1 + 2" {
		t.Fatal(got)
	}
}

func TestFunctionMacro(t *testing.T) {
	got := run(t, "#define ADD(a,b) ((a)+(b))\nADD(1, ADD(2,3))")
	if got != "( ( 1 ) + ( ( ( 2 ) + ( 3 ) ) ) )" {
		t.Fatal(got)
	}
}

func TestStringizePaste(t *testing.T) {
	got := run(t, "#define S(x) #x\n#define C(a,b) a##b\nS(hi) C(ab,cd)")
	if got != "\"hi\" abcd" {
		t.Fatal(got)
	}
}

func TestConditionals(t *testing.T) {
	got := run(t, "#define X 2\n#if X > 1 && defined(X)\nyes\n#else\nno\n#endif\n#ifdef Y\nbad\n#elif X == 2\nelif\n#endif")
	if got != "yes elif" {
		t.Fatal(got)
	}
}

func TestSelfReference(t *testing.T) {
	if got := run(t, "#define foo foo + 1\nfoo"); got != "foo + 1" {
		t.Fatal(got)
	}
}

func TestVariadic(t *testing.T) {
	got := run(t, "#define F(fmt, ...) p(fmt, ##__VA_ARGS__)\nF(a) F(a, b, c)")
	if got != "p ( a ) p ( a , b , c )" {
		t.Fatal(got)
	}
}

func TestInclude(t *testing.T) {
	if got := run(t, "#include \"inc.h\"\nFROM_INC"); got != "7" {
		t.Fatal(got)
	}
}
