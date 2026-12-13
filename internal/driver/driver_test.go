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
	for _, name := range []string{"hello", "features", "algo", "float", "printf_float", "bitfield", "vla", "gnu", "pack", "stdio_misc", "libc_misc"} {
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
