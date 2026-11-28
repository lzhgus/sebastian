//go:build live

package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

// TestLiveDrive signs in to Google and syncs two folders through a "Sebastian
// test" folder of the Drive, which it trashes at the end:
//
//	go test -tags live -run TestLiveDrive -v -timeout 15m .
//
// It prints the sign-in link, to open in a browser on this computer.
func TestLiveDrive(t *testing.T) {
	ctx := context.Background()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cfg := driveConfig("http://" + ln.Addr().String())
	verifier, state := oauth2.GenerateVerifier(), rand.Text()
	codes := make(chan string, 1)
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, "Signed in: back to the test.")
		codes <- r.URL.Query().Get("code") + "|" + r.URL.Query().Get("error")
	}))
	fmt.Println("SIGN-IN:", cfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "consent")))
	var got string
	select {
	case got = <-codes:
	case <-time.After(12 * time.Minute):
		t.Fatal("no sign-in")
	}
	code, failed, _ := strings.Cut(got, "|")
	if failed != "" {
		t.Fatal("sign-in:", failed)
	}
	tok, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		t.Fatal(err)
	}
	if tok.RefreshToken == "" {
		t.Fatal("no refresh token")
	}
	fmt.Println("signed in, refresh token given")
	// As the app does: from the refresh token alone.
	api := func() *driveAPI {
		return &driveAPI{name: "Sebastian test", http: oauth2.NewClient(ctx, driveConfig("").TokenSource(ctx, &oauth2.Token{RefreshToken: tok.RefreshToken}))}
	}

	a, b := t.TempDir(), t.TempDir()
	writeFile(filepath.Join(a, "tasks", "milk.md"), []byte("---\nstatus: open\n---\n# Buy milk\n"))
	writeFile(filepath.Join(b, "projects", "trip.md"), []byte("# Seattle trip\n"))
	for _, dir := range []string{a, b, a} {
		msg, err := driveSync(ctx, dir, api())
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println(filepath.Base(dir), msg)
	}
	for _, dir := range []string{a, b} {
		for _, p := range []string{"tasks/milk.md", "projects/trip.md"} {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p))); err != nil {
				t.Errorf("%s: %v", p, err)
			}
		}
	}
	writeFile(filepath.Join(b, "tasks", "milk.md"), []byte("# Buy oat milk\n"))
	os.Remove(filepath.Join(a, "projects", "trip.md"))
	driveSync(ctx, b, api())
	driveSync(ctx, a, api())
	driveSync(ctx, b, api())
	if data, _ := os.ReadFile(filepath.Join(a, "tasks", "milk.md")); string(data) != "# Buy oat milk\n" {
		t.Errorf("the change didn't come across: %q", data)
	}
	if _, err := os.Stat(filepath.Join(b, "projects", "trip.md")); err == nil {
		t.Error("the deletion didn't come across")
	}
	d := api()
	folder, files, err := d.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("Drive has", files)
	if err := d.Trash(ctx, folder); err != nil {
		t.Error(err)
	}
	fmt.Println("the test folder is in the Drive's trash")
}
