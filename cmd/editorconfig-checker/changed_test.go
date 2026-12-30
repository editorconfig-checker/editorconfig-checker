package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMainChanged(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	// A pre-commit hook can point Git at the outer repository.
	vars, err := exec.Command("git", "rev-parse", "--local-env-vars").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range strings.Fields(string(vars)) {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}

	t.Chdir(t.TempDir())
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	git("init")
	if err := os.Mkdir("sub", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"outside.txt", "sub/with space.txt", "sub/staged.txt", "sub/removed.txt", "sub/skip.txt"} {
		write(path, "original\n")
	}
	git("add", ".")
	write("outside.txt", "edited\n")
	t.Chdir("sub")
	write("untracked.txt", "new\n")
	write("with space.txt", "edited\n")
	write("skip.txt", "edited\n")
	if err := os.Remove("removed.txt"); err != nil {
		t.Fatal(err)
	}

	write("config.json", `{"Changed":true,"Exclude":["skip"]}`)
	for _, args := range [][]string{
		{"--dry-run", "--config", "config.json"},
		{"--dry-run", "--changed", "--exclude", "skip"},
	} {
		output, code := runWithArguments(t, args...)
		if code != exitCodeNormal || output != "with space.txt\n" {
			t.Fatalf("%v: got exit %d and output %q", args, code, output)
		}
	}

	output, code := runWithArguments(t, "--dry-run", "--config", "config.json", "untracked.txt")
	if code != exitCodeNormal || output != "untracked.txt\n" {
		t.Fatalf("explicit path: got exit %d and output %q", code, output)
	}

	git("add", "-u", ".")
	if output, code := runWithArguments(t, "--changed", "--dry-run"); code != exitCodeNormal || output != "" {
		t.Fatalf("no unstaged changes: got exit %d and output %q", code, output)
	}
}

func TestMainChangedWithoutGit(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", t.TempDir())
	output, code := runWithArguments(t, "--changed", "--dry-run")
	if code != exitCodeErrorOccurred || !strings.Contains(output, "git diff") {
		t.Fatalf("expected a git diff error, got exit %d and output %q", code, output)
	}
}
