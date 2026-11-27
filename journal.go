package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// A journal keeps what the app's changes did to the folder, to be undone with
// ⌘Z and redone with ⌘⇧Z. A change is the files it touched, each with its
// content before, or nil where there was no file.
//
// ponytail: each change reads the whole folder before and after, which costs
// what a List does. Record the paths each change touches if folders grow to
// thousands of files. Changes from elsewhere (git, the MCP server, an
// editor) aren't journaled, and an undo writes back over them.
type journal struct {
	mu         sync.Mutex
	undo, redo []map[string][]byte
}

// do makes a change to the folder dir and journals it.
func (j *journal) do(dir string, change func() error) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	before := snapshot(dir)
	err := change()
	after := snapshot(dir)
	c := map[string][]byte{}
	for p, data := range before {
		if now, ok := after[p]; !ok || !bytes.Equal(now, data) {
			c[p] = data
		}
	}
	for p := range after {
		if _, ok := before[p]; !ok {
			c[p] = nil
		}
	}
	if len(c) > 0 {
		j.undo = append(j.undo, c)
		j.undo = j.undo[max(0, len(j.undo)-100):]
		j.redo = nil
	}
	return err
}

// back undoes the last change, or with redo redoes the last undone. It
// reports whether there was one.
func (j *journal) back(dir string, redo bool) (bool, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	from, to := &j.undo, &j.redo
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 {
		return false, nil
	}
	c := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	inverse := map[string][]byte{}
	var errs []error
	for p, data := range c {
		path := filepath.Join(dir, p)
		now, err := os.ReadFile(path)
		if err == nil {
			inverse[p] = now
		} else {
			inverse[p] = nil
		}
		if data == nil {
			err = os.Remove(path)
			if errors.Is(err, fs.ErrNotExist) {
				err = nil
			}
		} else if err = os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
			err = os.WriteFile(path, data, 0o644)
		}
		errs = append(errs, err)
	}
	*to = append(*to, inverse)
	return true, errors.Join(errs...)
}

// clear forgets the changes, as when another folder is chosen.
func (j *journal) clear() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.undo, j.redo = nil, nil
}

// snapshot is the content of the folder's items, by their path in it.
func snapshot(dir string) map[string][]byte {
	files := map[string][]byte{}
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") && path != dir {
			return filepath.SkipDir // .git
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), ".") || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		if data, err := os.ReadFile(path); err == nil {
			rel, _ := filepath.Rel(dir, path)
			files[rel] = data
		}
		return nil
	})
	return files
}
