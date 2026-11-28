package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Sync with Google Drive: the folder's files and those of a Sebastian folder
// in the user's Drive are made alike, each device syncing for itself. What
// each path held at the last sync tells which side changed it since.

// remoteFile is a file of the Drive folder: its ID there and the MD5 of what
// it holds.
type remoteFile struct {
	ID  string `json:"id"`
	MD5 string `json:"md5"`
}

// driveRemote is the Drive folder, by the paths of its files ("tasks/x.md").
// driveAPI is Google's; the tests have one of their own.
type driveRemote interface {
	// List returns the folder's ID and its files.
	List(ctx context.Context) (folder string, files map[string]remoteFile, err error)
	Get(ctx context.Context, id string) ([]byte, error)
	// Put writes the file with this ID, or makes it at path when id is "".
	Put(ctx context.Context, path, id string, data []byte) (remoteFile, error)
	Trash(ctx context.Context, id string) error
}

// driveState is what the last sync left: the Drive folder, and each path's
// file, alike on both sides then.
type driveState struct {
	Folder string                `json:"folder"`
	Files  map[string]remoteFile `json:"files"`
}

// stateFile is kept in the folder, a dotfile the store and the watch skip.
const stateFile = ".drive-sync.json"

// driveSync makes the folder and the Drive folder alike. A change on one side
// goes to the other, a deletion too; a file both sides changed keeps ours,
// and theirs beside it as a copy. It says what it did.
func driveSync(ctx context.Context, dir string, r driveRemote) (msg string, err error) {
	var st driveState
	data, err := os.ReadFile(filepath.Join(dir, stateFile))
	if err == nil {
		err = json.Unmarshal(data, &st)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	folder, remote, err := r.List(ctx)
	if err != nil {
		return "", err
	}
	if st.Folder != folder {
		// Another Drive folder (the first sync, or the old one was deleted):
		// both sides are put together, and nothing is deleted.
		st = driveState{Folder: folder}
	}
	if st.Files == nil {
		st.Files = map[string]remoteFile{}
	}
	local, err := localFiles(dir)
	if err != nil {
		return "", err
	}
	defer func() {
		// What was done is kept, even when a later file failed.
		if data, e := json.MarshalIndent(st, "", "  "); e == nil {
			e = os.WriteFile(filepath.Join(dir, stateFile), data, 0o644)
			err = errors.Join(err, e)
		}
	}()

	var paths []string
	for _, m := range []map[string]remoteFile{st.Files, remote} {
		for p := range m {
			paths = append(paths, p)
		}
	}
	for p := range local {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	paths = slices.Compact(paths)

	ours := func(p string) error {
		if local[p] == "" {
			delete(st.Files, p)
			return r.Trash(ctx, remote[p].ID)
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil {
			return err
		}
		f, err := r.Put(ctx, p, remote[p].ID, data)
		if err != nil {
			return err
		}
		st.Files[p] = f
		return nil
	}
	theirs := func(p string) error {
		name := filepath.Join(dir, filepath.FromSlash(p))
		if remote[p].MD5 == "" {
			delete(st.Files, p)
			if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		}
		data, err := r.Get(ctx, remote[p].ID)
		if err != nil {
			return err
		}
		if err := writeFile(name, data); err != nil {
			return err
		}
		st.Files[p] = remote[p]
		return nil
	}

	var copies []string
	for _, p := range paths {
		was, l, rf := st.Files[p].MD5, local[p], remote[p]
		mine, theirsChanged := l != was, rf.MD5 != was
		var err error
		switch {
		case l == rf.MD5: // alike already, or gone from both
			if l == "" {
				delete(st.Files, p)
			} else {
				st.Files[p] = rf
			}
		case mine && !theirsChanged:
			err = ours(p)
		case theirsChanged && !mine:
			err = theirs(p)
		case l == "": // deleted here, changed there: the change wins
			err = theirs(p)
		case rf.MD5 == "": // changed here, deleted there
			err = ours(p)
		default: // both changed it: theirs is kept beside ours, which goes up
			var data []byte
			if data, err = r.Get(ctx, rf.ID); err != nil {
				break
			}
			c := copyName(dir, p)
			if err = writeFile(filepath.Join(dir, filepath.FromSlash(c)), data); err != nil {
				break
			}
			copies = append(copies, c)
			err = ours(p)
		}
		if err != nil {
			return "", fmt.Errorf("%s: %w", p, err)
		}
	}
	msg = "Synced at " + time.Now().Format("15:04")
	if len(copies) > 0 {
		msg += ". Another device changed what was changed here too: its version is beside, in " + strings.Join(copies, ", ")
	}
	return msg, nil
}

// localFiles returns the MD5 of each file of the folder, by its path, leaving
// out dotfiles and dot folders (.git, the state, files being written).
func localFiles(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name != dir && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		sum := md5.Sum(data)
		out[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	return out, err
}

// writeFile writes the file whole or not at all, as the watch and the store
// may read it meanwhile.
func writeFile(name string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(name), ".sync-"+filepath.Base(name))
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, name)
}

// copyName is a path beside p for another version of it: tasks/x-conflict.md,
// or -conflict-2 and on when that is taken.
func copyName(dir, p string) string {
	ext := path.Ext(p)
	base := strings.TrimSuffix(p, ext) + "-conflict"
	c := base + ext
	for n := 2; ; n++ {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(c))); errors.Is(err, fs.ErrNotExist) {
			return c
		}
		c = fmt.Sprintf("%s-%d%s", base, n, ext)
	}
}
