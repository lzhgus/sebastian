package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/lzhgus/sebastian/core"
)

// Place is somewhere to keep the to-dos' folder: this Mac, or a cloud drive
// whose app is installed, which then syncs it.
type Place struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Dir   string `json:"dir"`
}

// Places returns where the to-dos can be kept on this computer.
func (b *Butler) Places() []Place {
	home, _ := os.UserHomeDir()
	out := []Place{{"mac", "This Mac", core.DefaultDir()}}
	if d := filepath.Join(home, "Library", "Mobile Documents", "com~apple~CloudDocs"); isDir(d) {
		out = append(out, Place{"icloud", "iCloud Drive", filepath.Join(d, "Sebastian")})
	}
	// The drives' apps keep their folders in ~/Library/CloudStorage, as
	// GoogleDrive-<account>/My Drive, OneDrive-<account> and Dropbox.
	drives, _ := filepath.Glob(filepath.Join(home, "Library", "CloudStorage", "*"))
	for _, d := range drives {
		switch name := filepath.Base(d); {
		case strings.HasPrefix(name, "GoogleDrive"):
			// "My Drive" is named in the system's language: the first folder that isn't the shared ones.
			mine, _ := os.ReadDir(d)
			for _, e := range mine {
				if e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !strings.Contains(strings.ToLower(e.Name()), "shared") && !strings.Contains(e.Name(), "共享") {
					out = append(out, Place{"google", "Google Drive", filepath.Join(d, e.Name(), "Sebastian")})
					break
				}
			}
		case strings.HasPrefix(name, "OneDrive"):
			out = append(out, Place{"onedrive", "OneDrive", filepath.Join(d, "Sebastian")})
		case strings.HasPrefix(name, "Dropbox"):
			out = append(out, Place{"dropbox", "Dropbox", filepath.Join(d, "Sebastian")})
		}
	}
	return out
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// bring copies the to-dos of the folder from into the folder to, when to has
// none: a folder chosen for the first time starts with them. The old folder
// keeps its files, to be deleted by hand once the new one is seen to work.
func bring(from, to string) error {
	if items, _ := (core.Store{Dir: to}).Load(); len(items) > 0 || from == to {
		return nil
	}
	for _, sub := range []string{"tasks", "projects", "areas", "trash"} {
		err := filepath.WalkDir(filepath.Join(from, sub), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			rel, _ := filepath.Rel(from, path)
			dest := filepath.Join(to, rel)
			if _, err := os.Stat(dest); err == nil {
				return nil // never over a file there
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			return os.WriteFile(dest, data, 0o644)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
