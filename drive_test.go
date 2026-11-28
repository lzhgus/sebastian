package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeDrive is a Drive folder in memory.
type fakeDrive struct {
	folder string
	files  map[string]string // ID → path
	data   map[string][]byte // ID → what it holds
	n      int
}

func newFakeDrive() *fakeDrive {
	return &fakeDrive{folder: "folder1", files: map[string]string{}, data: map[string][]byte{}}
}

func (d *fakeDrive) List(context.Context) (string, map[string]remoteFile, error) {
	out := map[string]remoteFile{}
	for id, p := range d.files {
		out[p] = remoteFile{id, sum(d.data[id])}
	}
	return d.folder, out, nil
}

func (d *fakeDrive) Get(_ context.Context, id string) ([]byte, error) { return d.data[id], nil }

func (d *fakeDrive) Put(_ context.Context, p, id string, data []byte) (remoteFile, error) {
	if id == "" {
		d.n++
		id = fmt.Sprint("f", d.n)
		d.files[id] = p
	}
	d.data[id] = data
	return remoteFile{id, sum(data)}, nil
}

func (d *fakeDrive) Trash(_ context.Context, id string) error {
	delete(d.files, id)
	delete(d.data, id)
	return nil
}

func sum(data []byte) string {
	s := md5.Sum(data)
	return hex.EncodeToString(s[:])
}

// Two devices of one Drive: what one adds, changes or deletes reaches the
// other; a to-do both changed keeps both versions; a Drive folder made anew
// deletes nothing.
func TestDriveSync(t *testing.T) {
	ctx := context.Background()
	drive := newFakeDrive()
	root := t.TempDir()
	a, b := filepath.Join(root, "a"), filepath.Join(root, "b")
	write := func(dir, p, content string) {
		t.Helper()
		if err := writeFile(filepath.Join(dir, filepath.FromSlash(p)), []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	read := func(dir, p string) string {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil {
			return "(none)"
		}
		return string(data)
	}
	sync := func(dir string) string {
		t.Helper()
		msg, err := driveSync(ctx, dir, drive)
		if err != nil {
			t.Fatal(err)
		}
		return msg
	}
	want := func(dir, p, content string) {
		t.Helper()
		if got := read(dir, p); got != content {
			t.Errorf("%s %s = %q, want %q", filepath.Base(dir), p, got, content)
		}
	}

	// Both start with a to-do of their own: put together, nothing lost.
	write(a, "tasks/milk.md", "Buy milk")
	write(b, "tasks/ferry.md", "Book the ferry")
	write(b, ".git/HEAD", "ref: main") // dot folders stay here
	sync(a)
	sync(b)
	sync(a)
	for _, dir := range []string{a, b} {
		want(dir, "tasks/milk.md", "Buy milk")
		want(dir, "tasks/ferry.md", "Book the ferry")
	}
	want(a, ".git/HEAD", "(none)")

	// A change and a deletion go across.
	write(a, "tasks/milk.md", "Buy oat milk")
	os.Remove(filepath.Join(b, "tasks", "ferry.md"))
	sync(a)
	sync(b)
	sync(a)
	for _, dir := range []string{a, b} {
		want(dir, "tasks/milk.md", "Buy oat milk")
		want(dir, "tasks/ferry.md", "(none)")
	}
	if len(drive.files) != 1 {
		t.Errorf("Drive has %d files, want 1", len(drive.files))
	}

	// Both change one to-do: ours stays, theirs is beside it, on both.
	write(a, "tasks/milk.md", "Buy milk at noon")
	write(b, "tasks/milk.md", "Buy milk tonight")
	sync(a)
	if msg := sync(b); !strings.Contains(msg, "tasks/milk-conflict.md") {
		t.Errorf("the sync said %q, not where the other version is", msg)
	}
	sync(b)
	sync(a)
	for _, dir := range []string{a, b} {
		want(dir, "tasks/milk.md", "Buy milk tonight")
		want(dir, "tasks/milk-conflict.md", "Buy milk at noon")
	}

	// A change here and a deletion there: the change wins.
	write(a, "tasks/milk.md", "Buy milk, two")
	os.Remove(filepath.Join(b, "tasks", "milk.md"))
	sync(b)
	sync(a)
	sync(b)
	want(b, "tasks/milk.md", "Buy milk, two")

	// The Drive folder deleted and made anew: the files go up again.
	*drive = *newFakeDrive()
	drive.folder = "folder2"
	sync(a)
	want(a, "tasks/milk.md", "Buy milk, two")
	if len(drive.files) != 2 {
		t.Errorf("Drive has %d files after a new folder, want 2", len(drive.files))
	}
}

// driveServer stands in for Drive's API, as much of it as driveAPI uses.
func driveServer(t *testing.T) *httptest.Server {
	type file struct {
		driveFile
		data    []byte
		trashed bool
	}
	var files []*file
	byID := func(id string) *file {
		for _, f := range files {
			if f.ID == id {
				return f
			}
		}
		return nil
	}
	add := func(name, typ, parent string, data []byte) *file {
		f := &file{driveFile: driveFile{ID: fmt.Sprint("id", len(files)+1), Name: name, MimeType: typ, Parents: []string{parent}, MD5: sum(data)}, data: data}
		files = append(files, f)
		return f
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/upload"), "/drive/v3/files")
		id = strings.TrimPrefix(id, "/")
		body, _ := io.ReadAll(r.Body)
		reply := func(v any) { json.NewEncoder(w).Encode(v) }
		switch {
		case r.Method == "GET" && id == "":
			q := r.URL.Query().Get("q")
			var out []driveFile
			for _, f := range files {
				top := strings.Contains(q, "'root' in parents")
				if !f.trashed && (!top || f.Name == "Sebastian" && f.Parents[0] == "root") {
					out = append(out, f.driveFile)
				}
			}
			reply(map[string]any{"files": out})
		case r.Method == "GET" && r.URL.Query().Get("alt") == "media":
			w.Write(byID(id).data)
		case r.Method == "POST" && r.URL.Query().Get("uploadType") == "multipart":
			_, params, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			mr := multipart.NewReader(bytes.NewReader(body), params["boundary"])
			var meta driveFile
			p, _ := mr.NextPart()
			json.NewDecoder(p).Decode(&meta)
			p, _ = mr.NextPart()
			data, _ := io.ReadAll(p)
			reply(add(meta.Name, "text/markdown", meta.Parents[0], data).driveFile)
		case r.Method == "POST":
			var meta driveFile
			json.Unmarshal(body, &meta)
			reply(add(meta.Name, meta.MimeType, meta.Parents[0], nil).driveFile)
		case r.Method == "PATCH" && strings.HasPrefix(r.URL.Path, "/upload"):
			f := byID(id)
			f.data, f.MD5 = body, sum(body)
			reply(f.driveFile)
		case r.Method == "PATCH":
			byID(id).trashed = strings.Contains(string(body), `"trashed":true`)
			reply(byID(id).driveFile)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
			http.Error(w, "no", 400)
		}
	}))
}

// toServer sends Google's requests to the stand-in.
type toServer string

func (s toServer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme, r.URL.Host = "http", strings.TrimPrefix(string(s), "http://")
	return http.DefaultTransport.RoundTrip(r)
}

// driveAPI against a stand-in for Drive: folders made as needed, files by
// their paths, changes and deletions.
func TestDriveAPI(t *testing.T) {
	srv := driveServer(t)
	defer srv.Close()
	ctx := context.Background()
	api := func() *driveAPI {
		return &driveAPI{name: "Sebastian", http: &http.Client{Transport: toServer(srv.URL)}}
	}
	a, b := t.TempDir(), t.TempDir()
	writeFile(filepath.Join(a, "tasks", "milk.md"), []byte("Buy milk"))
	writeFile(filepath.Join(a, "trash", "tasks", "old.md"), []byte("Old"))
	for _, dir := range []string{a, b} {
		if _, err := driveSync(ctx, dir, api()); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"tasks/milk.md", "trash/tasks/old.md"} {
		if data, _ := os.ReadFile(filepath.Join(b, filepath.FromSlash(p))); string(data) == "" {
			t.Errorf("%s didn't reach the other device", p)
		}
	}
	writeFile(filepath.Join(b, "tasks", "milk.md"), []byte("Buy oat milk"))
	os.Remove(filepath.Join(b, "trash", "tasks", "old.md"))
	driveSync(ctx, b, api())
	driveSync(ctx, a, api())
	if data, _ := os.ReadFile(filepath.Join(a, "tasks", "milk.md")); string(data) != "Buy oat milk" {
		t.Errorf("the change didn't come back: %q", data)
	}
	if _, err := os.Stat(filepath.Join(a, "trash", "tasks", "old.md")); err == nil {
		t.Error("the deletion didn't come back")
	}
	_, files, _ := api().List(ctx)
	if len(files) != 1 || files["tasks/milk.md"].ID == "" {
		t.Errorf("Drive has %v", files)
	}
}
