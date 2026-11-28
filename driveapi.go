package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"golang.org/x/oauth2"
)

// Sebastian's OAuth clients at Google. Computers sign in with a desktop
// app's: the browser comes back to a server of the app's on 127.0.0.1.
// Phones sign in with a web app's, as a phone freezes an app in the
// background, server and all: the browser comes back to a page of the site
// (driveRedirect, site/auth/), which hands the answer to the app as a
// sebastian://auth link. drive_key.go, kept out of the repository, sets
// them; a build without it can't connect to Google Drive.
var driveClientID, driveClientSecret, driveWebClientID, driveWebClientSecret string

const driveRedirect = "https://sebastian.lzhgus.com/auth/"

// driveScope lets the app see only the files it made in the user's Drive.
const driveScope = "https://www.googleapis.com/auth/drive.file"

// driveSecret names the keychain's entry for the refresh token.
const driveSecret = "google-drive"

// driveConfig is the OAuth client of this platform. A refresh token is
// renewed by the client that got it, which a device keeps.
func driveConfig(redirect string) *oauth2.Config {
	id, secret := driveClientID, driveClientSecret
	if phone {
		id, secret, redirect = driveWebClientID, driveWebClientSecret, driveRedirect
	}
	return &oauth2.Config{
		ClientID:     id,
		ClientSecret: secret,
		Endpoint: oauth2.Endpoint{
			AuthURL:   "https://accounts.google.com/o/oauth2/auth",
			TokenURL:  "https://oauth2.googleapis.com/token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
		Scopes:      []string{driveScope},
		RedirectURL: redirect,
	}
}

// driveAnswers carries Google's answers to a sign-in: from the server on
// 127.0.0.1, or the sebastian://auth links the app is opened with.
var driveAnswers = make(chan url.Values, 1)

func answer(q url.Values) {
	select {
	case driveAnswers <- q:
	default: // no sign-in waits for it
	}
}

// openURL takes a sebastian://auth link, which ends a phone's sign-in.
func openURL(link string) {
	if u, err := url.Parse(link); err == nil && u.Scheme == "sebastian" && u.Host == "auth" {
		answer(u.Query())
	}
}

// signInToDrive has the user sign in to Google in the browser and allow
// Sebastian its files in their Drive, and keeps the refresh token in the
// keychain.
func signInToDrive(ctx context.Context) error {
	redirect := ""
	if !phone {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
		redirect = "http://" + ln.Addr().String()
		srv := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("state") == "" {
				http.NotFound(w, r) // the favicon
				return
			}
			says := "Google Drive is connected. Go back to Sebastian."
			if q.Get("code") == "" {
				says = "Google Drive wasn't connected (" + q.Get("error") + "). Go back to Sebastian to try again."
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprintf(w, `<!doctype html><meta name="viewport" content="width=device-width"><title>Sebastian</title><p style="font:18px system-ui;margin:3em auto;max-width:28em;padding:0 1em">%s</p>`, html.EscapeString(says))
			answer(q)
		})}
		go srv.Serve(ln)
		defer srv.Close()
	}
	cfg := driveConfig(redirect)
	if cfg.ClientID == "" {
		return errors.New("this build of Sebastian has no key for Google Drive")
	}
	verifier, state := oauth2.GenerateVerifier(), rand.Text()
	select {
	case <-driveAnswers: // one an earlier sign-in left
	default:
	}
	link := cfg.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier),
		// Consent every time, or Google gives no new refresh token.
		oauth2.SetAuthURLParam("prompt", "consent"))
	if err := mygo.Shell.OpenExternal(link); err != nil {
		return err
	}
	timeout := time.After(10 * time.Minute)
	var q url.Values
	for q.Get("state") != state { // an answer to another sign-in is left
		select {
		case q = <-driveAnswers:
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout:
			return errors.New("Google's sign-in wasn't finished: try again")
		}
	}
	code := q.Get("code")
	if code == "" {
		if q.Get("error") == "access_denied" {
			return errors.New("Google Drive wasn't allowed")
		}
		return fmt.Errorf("Google's sign-in: %s", q.Get("error"))
	}
	tok, err := cfg.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return fmt.Errorf("Google's sign-in: %w", err)
	}
	if tok.RefreshToken == "" {
		return errors.New("Google gave no lasting access: try again")
	}
	return mygo.Secrets.Set(driveSecret, []byte(tok.RefreshToken))
}

// newDriveAPI is the Drive of the user who signed in, or an error saying to
// sign in.
func newDriveAPI() (*driveAPI, error) {
	tok, err := mygo.Secrets.Get(driveSecret)
	if err != nil {
		return nil, errors.New("Google Drive isn't connected: connect it in Settings › To-dos")
	}
	ctx := context.Background()
	return &driveAPI{name: "Sebastian", http: oauth2.NewClient(ctx, driveConfig("").TokenSource(ctx, &oauth2.Token{RefreshToken: string(tok)}))}, nil
}

// driveAPI is a Sebastian folder at the top of the user's Drive, through
// Drive's API (v3). With the drive.file scope it lists only the files the
// app made, on any device.
type driveAPI struct {
	name    string // of the folder, Sebastian
	http    *http.Client
	folders map[string]string // the folders' IDs by path, "" for Sebastian, from List
}

const (
	driveFiles  = "https://www.googleapis.com/drive/v3/files"
	driveUpload = "https://www.googleapis.com/upload/drive/v3/files"
	folderType  = "application/vnd.google-apps.folder"
)

type driveFile struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	MimeType string   `json:"mimeType"`
	Parents  []string `json:"parents"`
	MD5      string   `json:"md5Checksum"`
}

func (d *driveAPI) List(ctx context.Context) (string, map[string]remoteFile, error) {
	var top struct{ Files []driveFile }
	q := url.Values{
		"q":       {fmt.Sprintf("name = '%s' and mimeType = '%s' and 'root' in parents and trashed = false", d.name, folderType)},
		"orderBy": {"createdTime"}, // the first one made, should two devices both make one
		"fields":  {"files(id)"},
	}
	if err := d.call(ctx, "GET", driveFiles+"?"+q.Encode(), nil, "", &top); err != nil {
		return "", nil, err
	}
	var root string
	if len(top.Files) > 0 {
		root = top.Files[0].ID
	} else {
		f, err := d.mkdir(ctx, d.name, "root")
		if err != nil {
			return "", nil, err
		}
		root = f
	}

	// Every file the app can see, which drive.file makes the app's own.
	byID := map[string]driveFile{}
	for page := ""; ; {
		var res struct {
			Files         []driveFile
			NextPageToken string
		}
		q := url.Values{
			"q":        {"trashed = false"},
			"pageSize": {"1000"},
			"fields":   {"nextPageToken, files(id, name, mimeType, parents, md5Checksum)"},
		}
		if page != "" {
			q.Set("pageToken", page)
		}
		if err := d.call(ctx, "GET", driveFiles+"?"+q.Encode(), nil, "", &res); err != nil {
			return "", nil, err
		}
		for _, f := range res.Files {
			byID[f.ID] = f
		}
		if page = res.NextPageToken; page == "" {
			break
		}
	}
	// A file's path is the names up to the Sebastian folder; files elsewhere
	// are left out.
	var pathOf func(id string, depth int) (string, bool)
	pathOf = func(id string, depth int) (string, bool) {
		if id == root {
			return "", true
		}
		f, ok := byID[id]
		if !ok || len(f.Parents) == 0 || depth > 16 {
			return "", false
		}
		parent, ok := pathOf(f.Parents[0], depth+1)
		return path.Join(parent, f.Name), ok
	}
	d.folders = map[string]string{"": root}
	files := map[string]remoteFile{}
	for id, f := range byID {
		p, ok := pathOf(id, 0)
		switch {
		case !ok || id == root:
		case f.MimeType == folderType:
			d.folders[p] = id
		default:
			files[p] = remoteFile{id, f.MD5}
		}
	}
	return root, files, nil
}

func (d *driveAPI) Get(ctx context.Context, id string) ([]byte, error) {
	var data []byte
	err := d.call(ctx, "GET", driveFiles+"/"+id+"?alt=media", nil, "", &data)
	return data, err
}

func (d *driveAPI) Put(ctx context.Context, p, id string, data []byte) (remoteFile, error) {
	var f driveFile
	if id != "" {
		err := d.call(ctx, "PATCH", driveUpload+"/"+id+"?uploadType=media&fields=id,md5Checksum", bytes.NewReader(data), "text/markdown", &f)
		return remoteFile{f.ID, f.MD5}, err
	}
	parent, err := d.dir(ctx, path.Dir(p))
	if err != nil {
		return remoteFile{}, err
	}
	// A new file: its name and folder, then what it holds, in one request.
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	meta, _ := json.Marshal(map[string]any{"name": path.Base(p), "parents": []string{parent}})
	for _, part := range []struct {
		typ  string
		data []byte
	}{{"application/json; charset=UTF-8", meta}, {"text/markdown", data}} {
		pw, err := w.CreatePart(textproto.MIMEHeader{"Content-Type": {part.typ}})
		if err != nil {
			return remoteFile{}, err
		}
		pw.Write(part.data)
	}
	w.Close()
	err = d.call(ctx, "POST", driveUpload+"?uploadType=multipart&fields=id,md5Checksum", &body, "multipart/related; boundary="+w.Boundary(), &f)
	return remoteFile{f.ID, f.MD5}, err
}

func (d *driveAPI) Trash(ctx context.Context, id string) error {
	return d.call(ctx, "PATCH", driveFiles+"/"+id+"?fields=id", strings.NewReader(`{"trashed":true}`), "application/json", nil)
}

// dir returns the ID of the folder at p, making it and those above it as needed.
func (d *driveAPI) dir(ctx context.Context, p string) (string, error) {
	if p == "." {
		p = ""
	}
	if id, ok := d.folders[p]; ok {
		return id, nil
	}
	parent, err := d.dir(ctx, path.Dir(p))
	if err != nil {
		return "", err
	}
	id, err := d.mkdir(ctx, path.Base(p), parent)
	if err != nil {
		return "", err
	}
	d.folders[p] = id
	return id, nil
}

func (d *driveAPI) mkdir(ctx context.Context, name, parent string) (string, error) {
	meta, _ := json.Marshal(map[string]any{"name": name, "mimeType": folderType, "parents": []string{parent}})
	var f driveFile
	err := d.call(ctx, "POST", driveFiles+"?fields=id", bytes.NewReader(meta), "application/json", &f)
	return f.ID, err
}

// call makes a request of Drive's API and reads the answer into out: JSON,
// or the bytes themselves when out is a *[]byte.
func (d *driveAPI) call(ctx context.Context, method, link string, body io.Reader, typ string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, link, body)
	if err != nil {
		return err
	}
	if typ != "" {
		req.Header.Set("Content-Type", typ)
	}
	res, err := d.http.Do(req)
	if err != nil {
		var re *oauth2.RetrieveError
		if errors.As(err, &re) && re.ErrorCode == "invalid_grant" {
			return errors.New("Google Drive's access was taken back: connect it again in Settings › To-dos")
		}
		return fmt.Errorf("Google Drive: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		var e struct{ Error struct{ Message string } }
		if json.Unmarshal(data, &e) == nil && e.Error.Message != "" {
			return fmt.Errorf("Google Drive: %s", e.Error.Message)
		}
		return fmt.Errorf("Google Drive: %s", res.Status)
	}
	switch out := out.(type) {
	case nil:
		return nil
	case *[]byte:
		*out = data
		return nil
	default:
		return json.Unmarshal(data, out)
	}
}
