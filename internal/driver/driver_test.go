package driver

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func build(t *testing.T, src string, cfg Config) string {
	t.Helper()
	cfg.Inputs = []string{src}
	cfg.Output = filepath.Join(t.TempDir(), "prog")
	if err := Compile(cfg); err != nil {
		t.Fatalf("compile %s: %v", src, err)
	}
	return cfg.Output
}

func linuxOnly(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("running generated programs needs linux/amd64")
	}
}

func TestRunPrograms(t *testing.T) {
	linuxOnly(t)
	for _, name := range []string{"hello", "features", "algo"} {
		exe := build(t, filepath.Join("..", "..", "tests", name+".c"), Config{OS: "linux"})
		want, err := os.ReadFile(filepath.Join("..", "..", "tests", name+".expected"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := exec.Command(exe).Output()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s: output differs\n got: %q\nwant: %q", name, got, want)
		}
	}
}

func TestExitCode(t *testing.T) {
	linuxOnly(t)
	exe := build(t, filepath.Join("..", "..", "tests", "exitcode.c"), Config{OS: "linux"})
	err := exec.Command(exe).Run()
	ee, ok := err.(*exec.ExitError)
	if !ok || ee.ExitCode() != 42 {
		t.Fatalf("expected exit status 42, got %v", err)
	}
}

func TestOtherTargetsLink(t *testing.T) {
	for _, os := range []string{"windows", "darwin"} {
		build(t, filepath.Join("..", "..", "tests", "hello.c"), Config{OS: os})
	}
}

func TestFreestandingFlatBinary(t *testing.T) {
	src := filepath.Join(t.TempDir(), "k.c")
	if err := os.WriteFile(src, []byte("void _start(void) { for (;;) __builtin_hlt(); }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := build(t, src, Config{Freestanding: true, Format: "bin", Base: 0x100000})
	data, err := os.ReadFile(out)
	if err != nil || len(data) == 0 {
		t.Fatalf("empty flat binary: %v", err)
	}
	if !bytes.Contains(data, []byte{0xF4}) {
		t.Fatal("hlt instruction missing")
	}
}

func TestUndefinedReference(t *testing.T) {
	src := filepath.Join(t.TempDir(), "u.c")
	os.WriteFile(src, []byte("int missing(void);\nint main(void) { return missing(); }\n"), 0o644)
	err := Compile(Config{Inputs: []string{src}, Output: filepath.Join(t.TempDir(), "x"), OS: "linux"})
	if err == nil {
		t.Fatal("expected an undefined reference error")
	}
}
