package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/lzhgus/sebastian/calendar"
	"github.com/lzhgus/sebastian/chat"
	"github.com/lzhgus/sebastian/core"
)

// What Go tells the pages.
var (
	// Changed is sent when the folder's files change, whoever changed them.
	Changed = mygo.NewEvent[string]("items:changed")
	// Summon is sent when the global shortcut calls for Sebastian.
	Summon = mygo.NewEvent[string]("summon")
	// ChatDelta is the next piece of the reply being written.
	ChatDelta = mygo.NewEvent[string]("chat:delta")
	// ChatTool is a tool call the model made, as "name arguments".
	ChatTool = mygo.NewEvent[string]("chat:tool")
	// SyncStatus is how the last sync went.
	SyncStatus = mygo.NewEvent[string]("sync:status")
	// Reveal asks the page to show the to-do with this ID, as when its
	// reminder is clicked.
	Reveal = mygo.NewEvent[string]("reveal")
	// Undo is the Edit menu's Undo or Redo, which the page carries out.
	Undo = mygo.NewEvent[string]("undo")
)

// Settings is what the user chooses.
type Settings struct {
	Dir      string `json:"dir"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	BaseURL  string `json:"baseURL"`
	AutoSync bool   `json:"autoSync"`
	// Drive is whether the folder syncs with Google Drive, rather than git.
	Drive bool `json:"drive"`

	// APIKey only comes from the page, to be saved in the system's keychain:
	// empty leaves the saved one. HasKey tells the page there is one.
	APIKey string `json:"apiKey"`
	HasKey bool   `json:"hasKey"`
	// MCP is the command that gives another agent the same tools.
	MCP string `json:"mcp"`
	// FirstRun says nothing was chosen yet, not even where to keep the to-dos.
	FirstRun bool `json:"firstRun"`
	// Remote is the git repository the folder syncs with, or "".
	Remote string `json:"remote"`
}

// Todo is an item as the pages show and edit it.
type Todo struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"`
	Title     string   `json:"title"`
	Notes     string   `json:"notes"`
	Status    string   `json:"status"`
	When      string   `json:"when"`
	Evening   bool     `json:"evening"`
	Deadline  string   `json:"deadline"`
	Project   string   `json:"project"`
	Area      string   `json:"area"`
	Heading   string   `json:"heading"`
	Tags      []string `json:"tags"`
	Reminder  string   `json:"reminder"`
	Repeat    string   `json:"repeat"`
	Order     float64  `json:"order"`     // where it is among the others, the lowest first
	Completed string   `json:"completed"` // a date, once done or canceled
	// Of a project: how many of its to-dos are done, and how many it has.
	Done  int `json:"done"`
	Total int `json:"total"`
}

// Listing is one list, with what the sidebar shows beside it.
type Listing struct {
	Today    string         `json:"today"`
	Items    []Todo         `json:"items"`
	Projects []Todo         `json:"projects"`
	Areas    []Todo         `json:"areas"`
	Counts   map[string]int `json:"counts"`
	Tags     []string       `json:"tags"`     // every tag in use
	Problems string         `json:"problems"` // the files that couldn't be read
}

// Butler is the service the pages call.
type Butler struct {
	file  string // where the settings are kept
	first bool   // no settings were saved yet

	mu   sync.Mutex
	cfg  Settings
	chat *chat.Chat
	stop context.CancelFunc // ends the watch of the folder

	syncing  sync.Mutex
	drive    *driveAPI // made at the first sync with Google Drive
	journal  journal
	calendar calendar.Store // made at the first call of Events, as it asks for access
}

func newButler() (*Butler, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, err
	}
	b := &Butler{
		file: filepath.Join(dir, "settings.json"),
		cfg:  Settings{Dir: defaultDir(dir), Provider: "anthropic", Model: chat.DefaultModel("anthropic")},
	}
	data, err := os.ReadFile(b.file)
	if err == nil {
		err = json.Unmarshal(data, &b.cfg)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%s: %w", b.file, err)
	}
	b.first = errors.Is(err, os.ErrNotExist)
	b.chat = &chat.Chat{Store: core.Store{Dir: b.cfg.Dir}}
	return b, nil
}

func (b *Butler) settings() Settings {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.cfg
}

func (b *Butler) store() core.Store { return core.Store{Dir: b.settings().Dir} }

func view(it core.Item) Todo {
	t := Todo{
		ID: it.ID, Kind: string(it.Kind), Title: it.Title, Notes: it.Notes, Status: string(it.Status),
		When: it.When, Evening: it.Evening, Deadline: it.Deadline, Project: it.Project, Area: it.Area, Heading: it.Heading,
		Tags: append([]string{}, it.Tags...), Reminder: it.Reminder, Repeat: it.Repeat, Order: it.Rank(),
	}
	if !it.Completed.IsZero() {
		t.Completed = it.Completed.Local().Format(time.DateOnly)
	}
	return t
}

// List returns a list: inbox, today, upcoming, anytime, someday, logbook,
// trash, all, project:<id> for a project's to-dos, those done after the
// others, or area:<id> for the open to-dos of an area that are in no project.
func (b *Butler) List(name string) (Listing, error) {
	items, bad := b.store().Load()
	today := time.Now().Format(time.DateOnly)
	l := Listing{Today: today, Items: []Todo{}, Projects: []Todo{}, Areas: []Todo{}, Tags: []string{}, Counts: map[string]int{
		"inbox": len(core.Inbox(items)),
		"today": len(core.Today(items, today)),
	}}
	if bad != nil {
		l.Problems = bad.Error()
	}
	list, ok := core.View(items, name, today)
	if name == "all" { // every open to-do, for finding one by its title
		ok = true
		for _, it := range items {
			if it.Kind == core.Todo && it.Status == core.Open {
				list = append(list, it)
			}
		}
	}
	if id, isProject := strings.CutPrefix(name, "project:"); isProject {
		ok = true
		for _, it := range items {
			if it.Kind == core.Todo && it.Project == id {
				list = append(list, it)
			}
		}
		slices.SortStableFunc(list, func(a, b core.Item) int {
			return cmp.Compare(btoi(a.Status != core.Open), btoi(b.Status != core.Open))
		})
	}
	if id, isArea := strings.CutPrefix(name, "area:"); isArea {
		ok = true
		for _, it := range items {
			if it.Kind == core.Todo && it.Area == id && it.Project == "" && it.Status == core.Open {
				list = append(list, it)
			}
		}
	}
	if name == "trash" {
		ok = true
		var err error
		if list, err = b.store().Trash(); err != nil {
			bad = errors.Join(bad, err)
			l.Problems = bad.Error()
		}
	}
	if !ok {
		return l, fmt.Errorf("no list %q", name)
	}
	for _, it := range list {
		l.Items = append(l.Items, view(it))
	}
	for _, it := range items {
		for _, tag := range it.Tags {
			if it.Status == core.Open && !slices.Contains(l.Tags, tag) {
				l.Tags = append(l.Tags, tag)
			}
		}
		if it.Kind == core.Area {
			l.Areas = append(l.Areas, view(it))
		}
		if it.Kind != core.Project || it.Status != core.Open {
			continue
		}
		p := view(it)
		for _, todo := range items {
			if todo.Kind == core.Todo && todo.Project == it.ID && todo.Status != core.Canceled {
				p.Total++
				p.Done += btoi(todo.Status == core.Done)
			}
		}
		l.Projects = append(l.Projects, p)
	}
	slices.Sort(l.Tags)
	return l, nil
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Add adds a to-do where the list it was typed in puts it: Today's start
// today, a project's are the project's, and the rest go to the Inbox. It
// returns the to-do's ID.
func (b *Butler) Add(title, list string) (string, error) {
	if strings.TrimSpace(title) == "" {
		return "", errors.New("a to-do needs a title")
	}
	it := core.Item{Kind: core.Todo, Title: title}
	switch {
	case list == "today":
		it.When = time.Now().Format(time.DateOnly)
	case list == "anytime", list == "someday":
		it.When = list
	case strings.HasPrefix(list, "project:"):
		it.Project, it.When = strings.TrimPrefix(list, "project:"), core.WhenAnytime
	case strings.HasPrefix(list, "area:"):
		it.Area, it.When = strings.TrimPrefix(list, "area:"), core.WhenAnytime
	}
	err := b.do(func(s core.Store) error { return s.Save(&it) })
	return it.ID, err
}

// do makes a change that ⌘Z undoes.
func (b *Butler) do(change func(core.Store) error) error {
	s := b.store()
	return b.journal.do(s.Dir, func() error { return change(s) })
}

// Undo undoes the last change made in the app, or with redo redoes the last
// undone. It reports whether there was one.
func (b *Butler) Undo(redo bool) (bool, error) {
	return b.journal.back(b.store().Dir, redo)
}

// find is the index of the item among the items, with an error that says
// why when it isn't there.
func find(items []core.Item, bad error, kind, id string) (int, error) {
	i := slices.IndexFunc(items, func(it core.Item) bool { return string(it.Kind) == kind && it.ID == id })
	if i < 0 {
		return i, errors.Join(fmt.Errorf("no %s %q: it may have been changed elsewhere", kind, id), bad)
	}
	return i, nil
}

// Duplicate makes a copy of an open item, and returns the copy's ID.
func (b *Butler) Duplicate(kind, id string) (string, error) {
	var copy core.Item
	err := b.do(func(s core.Store) error {
		items, bad := s.Load()
		i, err := find(items, bad, kind, id)
		if err != nil {
			return err
		}
		copy = items[i]
		copy.ID, copy.Created, copy.Completed, copy.Status, copy.Order = "", time.Time{}, time.Time{}, core.Open, 0
		return s.Save(&copy)
	})
	return copy.ID, err
}

// AddProject adds a project, or with kind area an area, and returns its ID.
func (b *Butler) AddProject(kind, title string) (string, error) {
	if strings.TrimSpace(title) == "" {
		return "", errors.New("it needs a name")
	}
	it := core.Item{Kind: core.Kind(kind), Title: title, When: core.WhenAnytime}
	err := b.do(func(s core.Store) error { return s.Save(&it) })
	return it.ID, err
}

// Save saves what the page changes of some items, as one change to undo.
func (b *Butler) Save(ts []Todo) error {
	today := time.Now().Format(time.DateOnly)
	return b.do(func(s core.Store) error {
		items, bad := s.Load()
		for _, t := range ts {
			i, err := find(items, bad, t.Kind, t.ID)
			if err != nil {
				return err
			}
			it := &items[i]
			it.Title, it.Notes, it.When, it.Deadline, it.Project, it.Area, it.Tags = t.Title, t.Notes, t.When, t.Deadline, t.Project, t.Area, t.Tags
			it.Heading, it.Reminder, it.Repeat = t.Heading, t.Reminder, t.Repeat
			// The evening is today's: a to-do put off to another day starts with its morning.
			it.Evening = t.Evening && t.When == today
			if t.Order != it.Rank() { // moved: else the file keeps no order of its own
				it.Order = t.Order
			}
			if err := s.Save(it); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetStatus completes items with done, cancels them with canceled, and
// brings them back with open.
func (b *Butler) SetStatus(kind string, ids []string, status string) error {
	return b.do(func(s core.Store) error {
		items, bad := s.Load()
		for _, id := range ids {
			i, err := find(items, bad, kind, id)
			if err != nil {
				return err
			}
			items[i].SetStatus(core.Status(status), time.Now())
			if err := s.Save(&items[i]); err != nil {
				return err
			}
		}
		return nil
	})
}

// Remove moves items to the folder's trash.
func (b *Butler) Remove(kind string, ids []string) error {
	return b.do(func(s core.Store) error {
		for _, id := range ids {
			if err := s.Delete(core.Kind(kind), id); err != nil {
				return err
			}
		}
		return nil
	})
}

// PutBack takes an item out of the trash, to where it was.
func (b *Butler) PutBack(kind, id string) error {
	return b.do(func(s core.Store) error { return s.PutBack(core.Kind(kind), id) })
}

// EmptyTrash deletes what is in the trash, which ⌘Z still brings back.
func (b *Butler) EmptyTrash() error {
	return b.do(func(s core.Store) error { return s.EmptyTrash() })
}

// step is a checklist line of a to-do's notes.
var step = regexp.MustCompile(`(?m)^[ \t]*[-*] \[( |x|X)\] ?(.*)$\n?`)

// ConvertToProject makes a to-do a project, of which its checklist's steps
// are the to-dos, and returns the project's ID.
func (b *Butler) ConvertToProject(id string) (string, error) {
	var p core.Item
	err := b.do(func(s core.Store) error {
		items, bad := s.Load()
		i, err := find(items, bad, string(core.Todo), id)
		if err != nil {
			return err
		}
		t := items[i]
		p = core.Item{
			Kind: core.Project, Title: t.Title, Notes: strings.TrimSpace(step.ReplaceAllString(t.Notes, "")),
			When: t.When, Deadline: t.Deadline, Area: t.Area, Tags: t.Tags,
		}
		if p.When == core.WhenInbox {
			p.When = core.WhenAnytime
		}
		if p.Area == "" && t.Project != "" {
			if j, err := find(items, nil, string(core.Project), t.Project); err == nil {
				p.Area = items[j].Area
			}
		}
		if err := s.Save(&p); err != nil {
			return err
		}
		for _, m := range step.FindAllStringSubmatch(t.Notes, -1) {
			todo := core.Item{Kind: core.Todo, Title: m[2], Project: p.ID, When: core.WhenAnytime}
			if strings.TrimSpace(todo.Title) == "" {
				continue
			}
			if m[1] != " " {
				todo.SetStatus(core.Done, time.Now())
			}
			if err := s.Save(&todo); err != nil {
				return err
			}
		}
		return s.Delete(core.Todo, id)
	})
	return p.ID, err
}

// Ask says text to Sebastian and returns the reply. The window that asked
// gets the reply as it is written, and the tool calls as they are made.
func (b *Butler) Ask(ctx context.Context, text string) (string, error) {
	cfg := b.settings()
	key, err := mygo.Secrets.Get(keyName(cfg.Provider))
	if err != nil && !errors.Is(err, mygo.ErrSecretNotFound) {
		return "", err
	}
	b.mu.Lock()
	c := b.chat
	b.mu.Unlock()
	win := mygo.CallerWindow(ctx)
	return c.Send(ctx,
		chat.Config{Provider: cfg.Provider, Model: cfg.Model, BaseURL: cfg.BaseURL, APIKey: string(key)},
		text,
		func(delta string) { ChatDelta.Emit(win, delta) },
		func(name, arguments string) { ChatTool.Emit(win, name+" "+arguments) },
	)
}

// NewChat starts the conversation over.
func (b *Butler) NewChat() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.chat.Reset()
}

func keyName(provider string) string { return "api-key-" + provider }

// Models lists the models a provider has for the key: the one given, as
// while it is being typed in Settings, or else the saved one.
func (b *Butler) Models(ctx context.Context, provider, baseURL, apiKey string) ([]string, error) {
	if apiKey == "" {
		key, err := mygo.Secrets.Get(keyName(provider))
		if err != nil && !errors.Is(err, mygo.ErrSecretNotFound) {
			return nil, err
		}
		apiKey = string(key)
	}
	return chat.ListModels(ctx, chat.Config{Provider: provider, BaseURL: baseURL, APIKey: apiKey})
}

// Settings returns the settings, without the key.
func (b *Butler) Settings() Settings {
	s := b.settings()
	_, err := mygo.Secrets.Get(keyName(s.Provider))
	s.HasKey = err == nil
	s.MCP = fmt.Sprintf("claude mcp add sebastian -- sebastian-mcp -dir %q", s.Dir)
	b.mu.Lock()
	s.FirstRun = b.first
	b.mu.Unlock()
	if isDir(filepath.Join(s.Dir, ".git")) {
		s.Remote = remote(s.Dir)
	}
	return s
}

// SaveSettings saves the settings, and the key when one is given.
func (b *Butler) SaveSettings(s Settings) error {
	s.Dir = strings.TrimSpace(s.Dir)
	if s.Dir == "" {
		return errors.New("choose the folder to keep the to-dos in")
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	if err := bring(b.settings().Dir, s.Dir); err != nil {
		return fmt.Errorf("bringing the to-dos to %s: %w", s.Dir, err)
	}
	if s.APIKey != "" {
		if err := mygo.Secrets.Set(keyName(s.Provider), []byte(s.APIKey)); err != nil {
			return err
		}
	}
	s.APIKey, s.HasKey, s.MCP, s.FirstRun, s.Remote = "", false, "", false, ""
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(b.file), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(b.file, data, 0o600); err != nil {
		return err
	}
	b.mu.Lock()
	moved := s.Dir != b.cfg.Dir
	b.cfg = s
	b.first = false
	if moved {
		// Another folder is other to-dos: the conversation about the old ones ends.
		b.chat = &chat.Chat{Store: core.Store{Dir: s.Dir}}
		b.journal.clear()
	}
	b.mu.Unlock()
	go b.watch()
	return nil
}

// ChooseFolder asks for a folder and returns it, or "" when none is chosen.
func (b *Butler) ChooseFolder(ctx context.Context) (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:      mygo.CallerWindow(ctx),
		Title:       "Where to keep the to-dos",
		DefaultPath: b.settings().Dir,
		Directory:   true,
		ButtonLabel: "Choose",
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

// Sync exchanges the folder's changes with Google Drive, or else commits
// them and exchanges them with its git remote.
func (b *Butler) Sync() (string, error) {
	b.syncing.Lock()
	defer b.syncing.Unlock()
	cfg := b.settings()
	if !cfg.Drive {
		return gitSync(cfg.Dir)
	}
	if b.drive == nil {
		d, err := newDriveAPI()
		if err != nil {
			return "", err
		}
		b.drive = d
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return driveSync(ctx, cfg.Dir, b.drive)
}

// ConnectDrive has the user sign in to Google and makes the folder sync with
// a Sebastian folder in their Drive, which their other devices connect to as
// well. It syncs at once, turns on syncing as things change, and returns how
// the sync went.
func (b *Butler) ConnectDrive(ctx context.Context) (string, error) {
	cfg := b.settings()
	for _, p := range b.Places() {
		// Sebastian in a cloud drive's folder: that drive's app syncs it already.
		if p.ID != "mac" && strings.HasPrefix(cfg.Dir, filepath.Dir(p.Dir)+string(filepath.Separator)) {
			return "", fmt.Errorf("the folder is in %s, which syncs it already: keep the to-dos on this device (Settings › To-dos), then connect Google Drive", p.Label)
		}
	}
	if err := signInToDrive(ctx); err != nil {
		return "", err
	}
	b.syncing.Lock()
	b.drive = nil // the new sign-in's
	b.syncing.Unlock()
	cfg.Drive, cfg.AutoSync = true, true
	b.mu.Lock()
	b.cfg.Drive = true // for the sync, before the settings are saved
	b.mu.Unlock()
	msg, err := b.Sync()
	if err != nil {
		b.mu.Lock()
		b.cfg.Drive = false // not connected after all
		b.mu.Unlock()
		return "", err
	}
	return msg, b.SaveSettings(cfg)
}

// DisconnectDrive stops the sync with Google Drive and forgets the sign-in.
// The files stay, here and in the Drive.
func (b *Butler) DisconnectDrive() error {
	if err := mygo.Secrets.Delete(driveSecret); err != nil {
		log.Println("forgetting Google Drive's sign-in:", err)
	}
	b.syncing.Lock()
	b.drive = nil
	b.syncing.Unlock()
	cfg := b.settings()
	cfg.Drive, cfg.AutoSync = false, false
	return b.SaveSettings(cfg)
}

// watch tells the pages when the folder changes, whoever changes it: the
// app, the MCP server, an editor, git or a cloud drive. With AutoSync it
// also syncs, with Google Drive or git: at the start, once changes have been
// quiet for a while, on coming back to the app, and every two minutes for what
// other devices sent.
func (b *Butler) watch() {
	b.mu.Lock()
	if b.stop != nil {
		b.stop()
	}
	ctx, cancel := context.WithCancel(context.Background())
	b.stop = cancel
	cfg := b.cfg
	b.mu.Unlock()

	if err := os.MkdirAll(cfg.Dir, 0o755); err != nil {
		log.Println(err)
		return
	}
	w, err := mygo.WatchFiles(ctx, cfg.Dir, mygo.FileWatchOptions{
		Recursive: true,
		// Not .git, nor the files being written.
		Ignore: func(p string, _ bool) bool { return p != "." && strings.HasPrefix(path.Base(p), ".") },
	})
	if err != nil {
		log.Println("watching", cfg.Dir, err)
		return
	}
	changes := make(chan struct{}, 1)
	go func() {
		defer w.Close()
		for {
			if _, err := w.Next(ctx); err != nil {
				return
			}
			Changed.Broadcast("")
			b.badge()
			select {
			case changes <- struct{}{}:
			default:
			}
		}
	}()
	if !cfg.AutoSync {
		return
	}
	sync := func() {
		msg, err := b.Sync()
		if err != nil {
			msg = err.Error()
		}
		SyncStatus.Broadcast(msg)
	}
	sync()
	last := time.Now()
	now := time.NewTicker(2 * time.Minute)
	defer now.Stop()
	var quiet <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-changes:
			quiet = time.After(20 * time.Second)
		case <-quiet:
			quiet = nil
			sync()
			last = time.Now()
		case <-now.C:
			sync()
			last = time.Now()
		case <-active:
			// Not again for each switch between windows.
			if time.Since(last) > 30*time.Second {
				sync()
				last = time.Now()
			}
		}
	}
}

// active hears of the app coming to the front: on a phone, back from the
// background, where it was frozen.
var active = make(chan struct{}, 1)

func becameActive() {
	select {
	case active <- struct{}{}:
	default:
	}
}

// badge shows on the app's icon how many to-dos are for today.
func (b *Butler) badge() {
	items, _ := b.store().Load()
	mygo.App.SetBadgeCount(len(core.Today(items, time.Now().Format(time.DateOnly))))
}

// remind tells of the to-dos whose reminder is due, while the app runs: one
// whose time passed while it didn't goes untold, its to-do being in Today.
func (b *Butler) remind() {
	b.badge()
	since := time.Now()
	for now := range time.Tick(15 * time.Second) {
		items, _ := b.store().Load()
		today := now.Format(time.DateOnly)
		for _, it := range core.Today(items, today) {
			at, err := time.ParseInLocation("2006-01-02 15:04", today+" "+it.Reminder, time.Local)
			if err != nil || it.When != today || !at.After(since) || at.After(now) {
				continue
			}
			n := mygo.NewNotification(mygo.NotificationOptions{ID: "reminder-" + it.ID, Title: it.Title, Body: strings.TrimSpace(step.ReplaceAllString(it.Notes, ""))})
			id := it.ID
			n.OnClick(func() { Reveal.Emit(show(), id) })
			if err := n.Show(); err != nil {
				log.Println("reminder:", err)
			}
		}
		if now.Day() != since.Day() {
			b.badge() // a new day brings its to-dos
		}
		since = now
	}
}

// Done closes the window that calls it, as Quick Entry does once it has
// added its to-do.
func (b *Butler) Done(ctx context.Context) { mygo.CallerWindow(ctx).Close() }

// Events returns the calendar's events from the day from up to and
// including the day to, for Today and Upcoming, once Settings turns them on.
func (b *Butler) Events(ctx context.Context, from, to string) ([]Event, error) {
	b.mu.Lock()
	if b.calendar == nil {
		s, err := calendar.NewStore()
		if err != nil {
			b.mu.Unlock()
			return nil, err
		}
		b.calendar = s
	}
	s := b.calendar
	b.mu.Unlock()
	evs, err := s.Events(ctx, from, to)
	// One holiday is in several calendars.
	seen := map[string]bool{}
	out := []Event{}
	for _, e := range evs {
		if !seen[e.Title+e.Start] {
			seen[e.Title+e.Start] = true
			out = append(out, Event{e.Title, e.Start, e.End, e.AllDay, e.Calendar, e.Color})
		}
	}
	return out, err
}

// Event is a calendar's event, as the pages show it: Start and End are
// 2006-01-02T15:04, or the dates alone of an event all day long.
type Event struct {
	Title    string `json:"title"`
	Start    string `json:"start"`
	End      string `json:"end"`
	AllDay   bool   `json:"allDay"`
	Calendar string `json:"calendar"`
	Color    string `json:"color"`
}

// OpenLink opens a link of a to-do's notes in the browser, or the app for it.
func (b *Butler) OpenLink(url string) error {
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "mailto:") {
		return fmt.Errorf("%q isn't a web or mail link", url)
	}
	return mygo.Shell.OpenExternal(url)
}

// NewWindow opens another window of the lists.
func (b *Butler) NewWindow() { mygo.RunOnMain(func() { open() }) }

// ConnectGitHub makes the folder sync with a git repository: the one at url,
// or else a new private one on GitHub named name. It syncs at once, turns on
// syncing as things change, and returns how the sync went.
func (b *Butler) ConnectGitHub(name, url string) (string, error) {
	cfg := b.settings()
	if _, err := connect(cfg.Dir, strings.TrimSpace(name), strings.TrimSpace(url)); err != nil {
		return "", err
	}
	msg, err := b.Sync()
	if err != nil {
		return "", err
	}
	cfg.AutoSync = true
	return msg, b.SaveSettings(cfg)
}
