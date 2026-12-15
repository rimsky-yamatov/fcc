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
	if cfg.OS == "windows" {
		cfg.Output += ".exe"
	}
	if err := Compile(cfg); err != nil {
		t.Fatalf("compile %s: %v", src, err)
	}
	return cfg.Output
}

// canRun reports whether programs for the host operating system can be
// executed here. The generated code is x86-64, so other hosts need
// FCC_RUN_X86=1 (for example Rosetta on Apple silicon).
func canRun(t *testing.T) Config {
	t.Helper()
	if runtime.GOARCH != "amd64" && os.Getenv("FCC_RUN_X86") == "" {
		t.Skip("generated programs are x86-64; set FCC_RUN_X86=1 to run them under emulation")
	}
	return Config{OS: HostOS()}
}

func TestRunPrograms(t *testing.T) {
	cfg := canRun(t)
	for _, name := range []string{"hello", "features", "algo", "float", "printf_float", "bitfield", "vla", "gnu", "pack", "stdio_misc", "libc_misc", "knr"} {
		exe := build(t, filepath.Join("..", "..", "tests", name+".c"), cfg)
		want, err := os.ReadFile(filepath.Join("..", "..", "tests", name+".expected"))
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(exe)
		cmd.Dir = t.TempDir() // programs may create scratch files in their working directory
		got, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got = bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n"))
		want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
		if !bytes.Equal(got, want) {
			t.Errorf("%s: output differs\n got: %q\nwant: %q", name, got, want)
		}
	}
}

func TestExitCode(t *testing.T) {
	exe := build(t, filepath.Join("..", "..", "tests", "exitcode.c"), canRun(t))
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

// TestCABIInterop links fcc objects with gcc-compiled code in both
// directions and compares the output with an all-gcc build.
func TestCABIInterop(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("needs linux/amd64")
	}
	gcc, err := exec.LookPath("gcc")
	if err != nil {
		t.Skip("gcc not available")
	}
	dir := t.TempDir()
	src := filepath.Join("..", "..", "tests", "interop")
	run := func(name string, args ...string) {
		t.Helper()
		if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
	}
	output := func(exe string) []byte {
		out, err := exec.Command(exe).Output()
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	callee, main := filepath.Join(src, "callee.c"), filepath.Join(src, "main.c")
	run(gcc, "-no-pie", "-w", "-o", filepath.Join(dir, "ref"), main, callee)
	want := output(filepath.Join(dir, "ref"))

	// fcc callee, gcc caller
	if err := Compile(Config{Inputs: []string{callee}, Output: filepath.Join(dir, "callee.o"), Object: true}); err != nil {
		t.Fatal(err)
	}
	run(gcc, "-no-pie", "-w", "-o", filepath.Join(dir, "a"), main, filepath.Join(dir, "callee.o"))
	if got := output(filepath.Join(dir, "a")); !bytes.Equal(got, want) {
		t.Errorf("fcc callee: output differs\n got: %q\nwant: %q", got, want)
	}

	// gcc callee, fcc caller
	run(gcc, "-c", "-w", "-o", filepath.Join(dir, "callee_gcc.o"), callee)
	if err := Compile(Config{Inputs: []string{main}, Output: filepath.Join(dir, "main.o"), Object: true}); err != nil {
		t.Fatal(err)
	}
	run(gcc, "-no-pie", "-w", "-o", filepath.Join(dir, "b"), filepath.Join(dir, "main.o"), filepath.Join(dir, "callee_gcc.o"))
	if got := output(filepath.Join(dir, "b")); !bytes.Equal(got, want) {
		t.Errorf("fcc caller: output differs\n got: %q\nwant: %q", got, want)
	}
}
