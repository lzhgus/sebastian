package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsPlaces(t *testing.T) {
	tmp := t.TempDir()
	home, local, g := filepath.Join(tmp, "home"), filepath.Join(tmp, "local"), filepath.Join(tmp, "G")
	box := filepath.Join(tmp, "Box", "Dropbox")
	for _, d := range []string{
		filepath.Join(home, "iCloudDrive"), filepath.Join(home, "OneDrive"), filepath.Join(local, "Dropbox"), box,
		filepath.Join(g, ".shortcut-targets-by-id"), filepath.Join(g, "Shared drives"), filepath.Join(g, "我的云端硬盘"),
	} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(local, "Dropbox", "info.json"), []byte(`{"personal":{"path":`+quote(box)+`}}`), 0o644)

	got := map[string]string{}
	for _, p := range windowsPlaces(home, local, filepath.Join(home, "OneDrive"), []string{filepath.Join(tmp, "F"), g}) {
		got[p.ID] = p.Dir
	}
	want := map[string]string{
		"icloud":   filepath.Join(home, "iCloudDrive", "Sebastian"),
		"google":   filepath.Join(g, "我的云端硬盘", "Sebastian"),
		"onedrive": filepath.Join(home, "OneDrive", "Sebastian"),
		"dropbox":  filepath.Join(box, "Sebastian"),
	}
	for id, dir := range want {
		if got[id] != dir {
			t.Errorf("%s: got %q, want %q", id, got[id], dir)
		}
	}
	if _, ok := got["mac"]; !ok {
		t.Error("no place on this computer")
	}
	// Without the drives' apps, only this computer.
	if n := len(windowsPlaces(filepath.Join(tmp, "nobody"), "", "", nil)); n != 1 {
		t.Errorf("got %d places without drives, want 1", n)
	}
}

func quote(s string) string { b, _ := json.Marshal(s); return string(b) }
