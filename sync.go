package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// gitSync commits what changed in the folder and, when it has a remote,
// takes the remote's changes and sends its own. It says what it did.
//
// ponytail: it runs the git on the computer, which phones don't have, and
// leaves two edits of one to-do for the user to settle. A Go git and a merge
// by field are for when the app is on phones.
func gitSync(dir string) (string, error) {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return "", errors.New("the folder is not a git repository: run git init in it, and add a remote to sync with")
	}
	if _, err := git(dir, "add", "-A"); err != nil {
		return "", err
	}
	changed, err := git(dir, "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if changed != "" {
		if _, err := git(dir, "commit", "-m", "Update to-dos"); err != nil {
			return "", err
		}
	}
	remotes, err := git(dir, "remote")
	if err != nil {
		return "", err
	}
	if remotes == "" {
		return "Committed here. Add a remote to sync with other devices.", nil
	}
	if _, err := git(dir, "rev-parse", "--abbrev-ref", "@{upstream}"); err != nil {
		// The first time: nothing to take yet, and the push sets where to.
		if _, err := git(dir, "push", "-u", strings.Fields(remotes)[0], "HEAD"); err != nil {
			return "", err
		}
		return "Synced at " + time.Now().Format("15:04"), nil
	}
	if _, err := git(dir, "pull", "--rebase"); err != nil {
		git(dir, "rebase", "--abort")
		return "", fmt.Errorf("%w\nNothing is lost: your changes are committed in the folder. Run git pull there to settle what both sides changed", err)
	}
	if _, err := git(dir, "push"); err != nil {
		return "", err
	}
	return "Synced at " + time.Now().Format("15:04"), nil
}

func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	// A prompt for a password would wait forever where no one sees it.
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	if err != nil {
		if msg := bytes.TrimSpace(out); len(msg) > 0 {
			return "", fmt.Errorf("git %s: %s", args[0], msg)
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}

// connect makes the folder a git repository that syncs with a remote: the
// repository at url, or else a new private one on GitHub named name, which
// the GitHub CLI makes as the user it is signed in as. It returns the
// remote's address.
func connect(dir, name, url string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		if _, err := git(dir, "init", "-b", "main"); err != nil {
			return "", err
		}
	}
	ignore := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(ignore); err != nil {
		if err := os.WriteFile(ignore, []byte(".DS_Store\n"), 0o644); err != nil {
			return "", err
		}
	}
	if remote, _ := git(dir, "remote", "get-url", "origin"); remote != "" {
		return remote, nil // connected already
	}
	if url != "" {
		if _, err := git(dir, "remote", "add", "origin", url); err != nil {
			return "", err
		}
	} else {
		gh, err := ghPath()
		if err != nil {
			return "", err
		}
		cmd := exec.Command(gh, "repo", "create", name, "--private", "--source", dir, "--remote", "origin", "--description", "To-dos kept by Sebastian")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(gh)+string(os.PathListSeparator)+os.Getenv("PATH"), "GH_PROMPT_DISABLED=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("gh repo create: %s", bytes.TrimSpace(out))
		}
	}
	return git(dir, "remote", "get-url", "origin")
}

// ghPath finds the GitHub CLI, which an app opened from the Finder doesn't
// have on its PATH.
func ghPath() (string, error) {
	if p, err := exec.LookPath("gh"); err == nil {
		return p, nil
	}
	for _, p := range []string{"/opt/homebrew/bin/gh", "/usr/local/bin/gh"} {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", errors.New("the GitHub CLI isn't installed: install it (cli.github.com), sign in with gh auth login, and try again; or paste the address of a repository you made")
}

// remote is the address the folder syncs with, or "" when it syncs with none.
func remote(dir string) string {
	url, _ := git(dir, "remote", "get-url", "origin")
	return url
}
