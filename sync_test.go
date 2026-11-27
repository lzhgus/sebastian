package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Two folders of one remote, as two computers: what one adds reaches the
// other, and two edits of one to-do stop with both kept.
func TestGitSync(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	// The test's own identity, and none of the user's settings, as signing.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "Test")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "test@example.com")
	}

	root := t.TempDir()
	remote, a, b := filepath.Join(root, "remote.git"), filepath.Join(root, "a"), filepath.Join(root, "b")
	run := func(dir string, args ...string) {
		t.Helper()
		if _, err := git(dir, args...); err != nil {
			t.Fatal(err)
		}
	}
	write := func(dir, name, content string) {
		t.Helper()
		os.MkdirAll(filepath.Join(dir, "tasks"), 0o755)
		if err := os.WriteFile(filepath.Join(dir, "tasks", name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(dir, name string) string {
		data, _ := os.ReadFile(filepath.Join(dir, "tasks", name))
		return string(data)
	}

	if _, err := gitSync(root); err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Fatalf("outside a repository: %v", err)
	}

	run(root, "init", "-q", "--bare", "-b", "main", remote)
	run(root, "init", "-q", "-b", "main", a)
	write(a, "milk.md", "# Buy milk\n")
	if msg, err := gitSync(a); err != nil || !strings.HasPrefix(msg, "Committed here") {
		t.Fatalf("without a remote: %q, %v", msg, err)
	}
	run(a, "remote", "add", "origin", remote)
	if msg, err := gitSync(a); err != nil || !strings.HasPrefix(msg, "Synced") {
		t.Fatalf("first push: %q, %v", msg, err)
	}

	run(root, "clone", "-q", remote, b)
	if read(b, "milk.md") != "# Buy milk\n" {
		t.Fatal("b didn't get a's to-do")
	}
	// Each adds one: both end with both.
	write(a, "eggs.md", "# Buy eggs\n")
	write(b, "tea.md", "# Buy tea\n")
	for _, dir := range []string{a, b, a} {
		if _, err := gitSync(dir); err != nil {
			t.Fatal(err)
		}
	}
	if read(a, "tea.md") == "" || read(b, "eggs.md") == "" {
		t.Fatal("the two didn't exchange their to-dos")
	}

	// Both change the same one: the second to sync is told, and keeps its own.
	write(a, "milk.md", "# Buy oat milk\n")
	write(b, "milk.md", "# Buy soy milk\n")
	if _, err := gitSync(a); err != nil {
		t.Fatal(err)
	}
	if _, err := gitSync(b); err == nil || !strings.Contains(err.Error(), "Nothing is lost") {
		t.Fatalf("conflict: %v", err)
	}
	if read(b, "milk.md") != "# Buy soy milk\n" {
		t.Fatalf("b's edit after the conflict: %q", read(b, "milk.md"))
	}
	if status, _ := git(b, "status", "--porcelain"); status != "" {
		t.Fatalf("b left mid-rebase or dirty: %q", status)
	}
}

func TestConnect(t *testing.T) {
	bare := filepath.Join(t.TempDir(), "todos.git")
	if _, err := git(t.TempDir(), "init", "--bare", bare); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "tasks"), 0o755)
	os.WriteFile(filepath.Join(dir, "tasks", "milk.md"), []byte("Buy milk\n"), 0o644)
	if got, err := connect(dir, "", bare); err != nil || got != bare {
		t.Fatalf("connect = %q, %v", got, err)
	}
	if got, err := connect(dir, "", "elsewhere"); err != nil || got != bare { // connected already: left as it is
		t.Fatalf("connect again = %q, %v", got, err)
	}
	if _, err := gitSync(dir); err != nil {
		t.Fatal(err)
	}
	if files, _ := git(bare, "ls-tree", "-r", "--name-only", "main"); files != ".gitignore\ntasks/milk.md" {
		t.Fatalf("pushed %q", files)
	}
	if remote(dir) != bare || remote(t.TempDir()) != "" {
		t.Fatal("remote")
	}
}
