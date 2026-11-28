package main

import (
	"cmp"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/lzhgus/sebastian/core"
)

// Place is somewhere to keep the to-dos' folder: this computer, or a cloud drive
// whose app is installed, which then syncs it.
type Place struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Dir   string `json:"dir"`
}

// phone is whether the app runs on a phone, where it reads only its own files.
const phone = runtime.GOOS == "android" || runtime.GOOS == "ios"

// defaultDir is the folder used until another is chosen: ~/Sebastian, and on
// a phone, whose home the app cannot write, Sebastian in the app's data.
func defaultDir(data string) string {
	if phone {
		return filepath.Join(data, "Sebastian")
	}
	return core.DefaultDir()
}

// Places returns where the to-dos can be kept on this computer.
func (b *Butler) Places() []Place {
	home, _ := os.UserHomeDir()
	if phone {
		data, _ := mygo.App.Path(mygo.PathUserData)
		return []Place{{"mac", "This phone", defaultDir(data)}}
	}
	if runtime.GOOS == "windows" {
		var roots []string // Google Drive's drive, G: unless the user chose another letter
		for c := 'D'; c <= 'Z'; c++ {
			roots = append(roots, string(c)+`:\`)
		}
		return windowsPlaces(home, os.Getenv("LOCALAPPDATA"), os.Getenv("OneDrive"), roots)
	}
	return macPlaces(home)
}

func macPlaces(home string) []Place {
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
			if mine := myDrive(d); mine != "" {
				out = append(out, Place{"google", "Google Drive", filepath.Join(mine, "Sebastian")})
			}
		case strings.HasPrefix(name, "OneDrive"):
			out = append(out, Place{"onedrive", "OneDrive", filepath.Join(d, "Sebastian")})
		case strings.HasPrefix(name, "Dropbox"):
			out = append(out, Place{"dropbox", "Dropbox", filepath.Join(d, "Sebastian")})
		}
	}
	return out
}

// windowsPlaces finds the drives where their Windows apps keep them: iCloud
// in ~/iCloudDrive, OneDrive where its app says (%OneDrive%), Dropbox where
// its info.json says or in ~/Dropbox, and Google Drive in a drive of its own
// (one of roots, which has .shortcut-targets-by-id) or in ~/My Drive.
func windowsPlaces(home, localAppData, oneDrive string, roots []string) []Place {
	out := []Place{{"mac", "This PC", core.DefaultDir()}}
	if d := filepath.Join(home, "iCloudDrive"); isDir(d) {
		out = append(out, Place{"icloud", "iCloud Drive", filepath.Join(d, "Sebastian")})
	}
	for _, root := range roots {
		if isDir(filepath.Join(root, ".shortcut-targets-by-id")) {
			if mine := myDrive(root); mine != "" {
				out = append(out, Place{"google", "Google Drive", filepath.Join(mine, "Sebastian")})
				break
			}
		}
	}
	if d := filepath.Join(home, "My Drive"); isDir(d) && !slices.ContainsFunc(out, func(p Place) bool { return p.ID == "google" }) {
		out = append(out, Place{"google", "Google Drive", filepath.Join(d, "Sebastian")})
	}
	if oneDrive != "" && isDir(oneDrive) {
		out = append(out, Place{"onedrive", "OneDrive", filepath.Join(oneDrive, "Sebastian")})
	}
	dropbox := filepath.Join(home, "Dropbox")
	var info struct {
		Personal struct{ Path string } `json:"personal"`
		Business struct{ Path string } `json:"business"`
	}
	if data, err := os.ReadFile(filepath.Join(localAppData, "Dropbox", "info.json")); err == nil && json.Unmarshal(data, &info) == nil {
		dropbox = cmp.Or(info.Personal.Path, info.Business.Path, dropbox)
	}
	if isDir(dropbox) {
		out = append(out, Place{"dropbox", "Dropbox", filepath.Join(dropbox, "Sebastian")})
	}
	return out
}

// myDrive is the "My Drive" folder of a Google Drive, which is named in the
// system's language: the first folder that isn't hidden or the shared ones.
func myDrive(drive string) string {
	entries, _ := os.ReadDir(drive)
	for _, e := range entries {
		if n := e.Name(); e.IsDir() && !strings.HasPrefix(n, ".") && !strings.HasPrefix(n, "$") && !strings.Contains(strings.ToLower(n), "shared") && !strings.Contains(n, "共享") && n != "System Volume Information" {
			return filepath.Join(drive, n)
		}
	}
	return ""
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
