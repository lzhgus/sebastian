package core

import (
	"cmp"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

// Store is a folder of items: to-dos in tasks/, projects in projects/, areas
// in areas/, each in the file <ID>.md, and those deleted in trash/, under the
// same names. The folder can be a git repository or in a cloud drive: the
// store only reads and writes files.
type Store struct{ Dir string }

// DefaultDir is the folder used until another is chosen: ~/Sebastian.
func DefaultDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "Sebastian"
	}
	return filepath.Join(home, "Sebastian")
}

var folders = []struct {
	kind Kind
	name string
}{{Todo, "tasks"}, {Project, "projects"}, {Area, "areas"}}

// Load reads every item, in their order (see Item.Rank). A file it can't read
// is left out and named in the error, which comes with the items of the
// others: show both, as a to-do missing without a word is worse than a warning.
func (s Store) Load() ([]Item, error) { return load(s.Dir) }

// Trash reads the items in the trash.
func (s Store) Trash() ([]Item, error) { return load(filepath.Join(s.Dir, "trash")) }

func load(dir string) ([]Item, error) {
	var items []Item
	var bad []error
	for _, f := range folders {
		entries, err := os.ReadDir(filepath.Join(dir, f.name))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			name := e.Name()
			// ponytail: dotfiles are skipped, iCloud's placeholders of files it
			// hasn't downloaded (.x.md.icloud) with them. Ask iCloud for those
			// when its folders are supported.
			if e.IsDir() || strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".md") {
				continue
			}
			var it Item
			data, err := os.ReadFile(filepath.Join(dir, f.name, name))
			if err == nil {
				it, err = Parse(data)
			}
			if err != nil {
				bad = append(bad, fmt.Errorf("%s/%s: %w", f.name, name, err))
				continue
			}
			it.ID, it.Kind = strings.TrimSuffix(name, ".md"), f.kind
			items = append(items, it)
		}
	}
	slices.SortStableFunc(items, func(a, b Item) int { return cmp.Compare(a.Rank(), b.Rank()) })
	return items, errors.Join(bad...)
}

// Save writes the item's file, giving a new item its ID and creation time.
// A repeating to-do done or canceled is saved without its rule, and the next
// one with it.
func (s Store) Save(it *Item) error {
	if err := it.check(); err != nil {
		return err
	}
	if it.Status != Open && it.Repeat != "" && it.Kind == Todo {
		next := it.next()
		it.Repeat = ""
		if err := s.Save(it); err != nil {
			return err
		}
		return s.Save(&next)
	}
	if it.Created.IsZero() {
		it.Created = time.Now().UTC().Truncate(time.Second)
	}
	data, err := it.Markdown()
	if err != nil {
		return err
	}
	if it.ID == "" {
		if it.ID, err = s.newID(it.Kind, it.Title); err != nil {
			return err
		}
	}
	path, err := s.path(it.Kind, it.ID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// Written beside the file and renamed over it, so a crash or a sync
	// client reading midway never sees half an item.
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // nothing to remove once renamed
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Delete moves the item's file to the folder's trash/.
func (s Store) Delete(kind Kind, id string) error {
	path, trash, err := s.paths(kind, id)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(trash), 0o755); err != nil {
		return err
	}
	return os.Rename(path, trash) // over what was deleted under that name before
}

// PutBack moves an item out of the trash, to where it was.
func (s Store) PutBack(kind Kind, id string) error {
	path, trash, err := s.paths(kind, id)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s %q is there again, made since: rename one of them", kind, id)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.Rename(trash, path)
}

// EmptyTrash deletes what is in the trash for good.
func (s Store) EmptyTrash() error { return os.RemoveAll(filepath.Join(s.Dir, "trash")) }

// paths is the item's file and where it is in the trash.
func (s Store) paths(kind Kind, id string) (path, trash string, err error) {
	path, err = s.path(kind, id)
	if err != nil {
		return "", "", err
	}
	rel, _ := filepath.Rel(s.Dir, path)
	return path, filepath.Join(s.Dir, "trash", rel), nil
}

// newID names a new item's file after its title, so that the folder reads as
// a list: "Buy milk" is buy-milk, the next one buy-milk-2. The name stays when
// the title changes, as projects are referred to by it. It makes the empty
// file, which takes the name from whatever else is adding items to the folder.
func (s Store) newID(kind Kind, title string) (string, error) {
	base := slug(title)
	if base == "" {
		base = strings.ToLower(rand.Text()[:10])
	}
	for n := 1; ; n++ {
		id := base
		if n > 1 {
			id = fmt.Sprintf("%s-%d", base, n)
		}
		path, err := s.path(kind, id)
		if err != nil {
			return "", err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			return id, f.Close()
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
}

// slug is the title as a file name any system and cloud drive takes: its
// letters and digits of any script, lower case as some file systems ignore
// case, with dashes for the rest, and at most 50 characters.
func slug(title string) string {
	var b strings.Builder
	n, gap := 0, false
	for _, r := range strings.ToLower(title) {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			gap = true
			continue
		}
		if n == 50 {
			break
		}
		if gap && n > 0 {
			b.WriteByte('-')
		}
		gap = false
		b.WriteRune(r)
		n++
	}
	return b.String()
}

// path is the item's file. An ID may come from a model's tool call, so one
// that would leave the folder is refused.
func (s Store) path(kind Kind, id string) (string, error) {
	for _, f := range folders {
		if f.kind != kind {
			continue
		}
		if id == "" || strings.HasPrefix(id, ".") || strings.ContainsAny(id, "/\\\x00") {
			return "", fmt.Errorf("id %q can't name a file", id)
		}
		return filepath.Join(s.Dir, f.name, id+".md"), nil
	}
	return "", fmt.Errorf("kind %q: want todo, project or area", kind)
}
