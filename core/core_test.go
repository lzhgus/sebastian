package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRoundTripKeepsWhatItDoesNotKnow(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	// As another tool might write it: an unquoted date, a key of its own.
	write(t, s.Dir, "tasks/milk.md", "---\nwhen: 2026-12-01\ntags: [home, errands]\ncolor: red\n---\n# Buy milk\n\nOat, not soy.\n\n- [ ] check the date\n")

	items, err := s.Load()
	if err != nil || len(items) != 1 {
		t.Fatalf("Load = %d items, %v", len(items), err)
	}
	it := items[0]
	const notes = "Oat, not soy.\n\n- [ ] check the date"
	if it.ID != "milk" || it.Kind != Todo || it.Title != "Buy milk" || it.Notes != notes ||
		it.Status != Open || it.When != "2026-12-01" || !slices.Equal(it.Tags, []string{"home", "errands"}) {
		t.Fatalf("read %+v", it)
	}

	it.Status, it.Completed = Done, time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	if err := s.Save(&it); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(s.Dir, "tasks/milk.md"))
	if !strings.Contains(string(raw), "color: red") {
		t.Fatalf("lost the unknown key:\n%s", raw)
	}
	items, err = s.Load()
	if err != nil || len(items) != 1 {
		t.Fatalf("second Load = %d items, %v", len(items), err)
	}
	got := items[0]
	if got.Status != Done || got.Title != "Buy milk" || got.Notes != notes || got.When != "2026-12-01" ||
		!got.Completed.Equal(it.Completed) || got.Created.IsZero() {
		t.Fatalf("read back %+v from:\n%s", got, raw)
	}
}

func TestBareFileIsAnInboxTodo(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	write(t, s.Dir, "tasks/dentist.md", "Call the dentist\r\nask about Friday\r\n")
	items, err := s.Load()
	if err != nil || len(items) != 1 {
		t.Fatalf("Load = %d items, %v", len(items), err)
	}
	if it := items[0]; it.Title != "Call the dentist" || it.Notes != "ask about Friday" || it.Status != Open || it.When != WhenInbox {
		t.Fatalf("read %+v", it)
	}
}

func TestLoadNamesBadFilesAndKeepsTheRest(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	write(t, s.Dir, "tasks/good.md", "# Fine\n")
	write(t, s.Dir, "tasks/bad.md", "---\nstatus: maybe\n---\n# Broken\n")
	write(t, s.Dir, "tasks/open.md", "---\nstatus: open\n# Never closed\n")
	write(t, s.Dir, "tasks/.hidden.md", "# Not an item\n")
	write(t, s.Dir, "projects/trip.md", "# Seattle trip\n")

	items, err := s.Load()
	if len(items) != 2 || items[0].ID+items[1].ID != "goodtrip" || items[1].Kind != Project {
		t.Fatalf("items = %+v", items)
	}
	if err == nil || !strings.Contains(err.Error(), "tasks/bad.md") || !strings.Contains(err.Error(), "tasks/open.md") {
		t.Fatalf("err = %v", err)
	}
}

func TestSave(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	for _, bad := range []Item{
		{Kind: Todo, ID: "../escape"},
		{Kind: Todo, ID: ".hidden"},
		{Kind: "note"},
		{Kind: Todo, When: "tomorrow"},
		{Kind: Todo, Deadline: "soon"},
		{Kind: Todo, Status: "maybe"},
	} {
		if err := s.Save(&bad); err == nil {
			t.Errorf("Save(%+v) = nil", bad)
		}
	}
	if entries, _ := os.ReadDir(s.Dir); len(entries) != 0 {
		t.Fatalf("refused items left %d entries", len(entries))
	}

	it := Item{Kind: Todo, Title: "Two\nlines"}
	if err := s.Save(&it); err != nil {
		t.Fatal(err)
	}
	if it.ID != "two-lines" || it.Created.IsZero() {
		t.Fatalf("new item %+v", it)
	}
	entries, _ := os.ReadDir(filepath.Join(s.Dir, "tasks"))
	if len(entries) != 1 || entries[0].Name() != "two-lines.md" {
		t.Fatalf("tasks/ has %v", entries)
	}
	items, err := s.Load()
	if err != nil || len(items) != 1 || items[0].Title != "Two lines" || items[0].Notes != "" {
		t.Fatalf("Load = %+v, %v", items, err)
	}

	// The file keeps its name when the title changes, and goes on Delete.
	it.Title = "One line"
	if err := s.Save(&it); err != nil || it.ID != "two-lines" {
		t.Fatalf("renamed to %q, %v", it.ID, err)
	}
	if err := s.Delete(Todo, it.ID); err != nil {
		t.Fatal(err)
	}
	if items, err := s.Load(); err != nil || len(items) != 0 {
		t.Fatalf("after Delete: %+v, %v", items, err)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "trash", "tasks", "two-lines.md")); err != nil {
		t.Fatalf("the deleted file is not in the trash: %v", err)
	}
}

func TestNewItemsAreNamedAfterTheirTitles(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	for _, tc := range []struct{ title, id string }{
		{"Buy milk", "buy-milk"},
		{"buy MILK!", "buy-milk-2"},
		{"  Buy… milk?  ", "buy-milk-3"},
		{"订感恩节火鸡: 12 磅", "订感恩节火鸡-12-磅"},
		{"../../etc/passwd", "etc-passwd"},
		{strings.Repeat("长", 80), strings.Repeat("长", 50)},
	} {
		it := Item{Kind: Todo, Title: tc.title}
		if err := s.Save(&it); err != nil || it.ID != tc.id {
			t.Errorf("%q saved as %q, %v; want %q", tc.title, it.ID, err, tc.id)
		}
	}
	// A title with nothing to name a file after gets a random name.
	it := Item{Kind: Project, Title: "???"}
	if err := s.Save(&it); err != nil || len(it.ID) != 10 {
		t.Errorf("%q saved as %q, %v", it.Title, it.ID, err)
	}
	if items, err := s.Load(); err != nil || len(items) != 7 {
		t.Fatalf("Load = %d items, %v", len(items), err)
	}
}

func TestViews(t *testing.T) {
	const today = "2026-11-27"
	at := func(day int) time.Time { return time.Date(2026, 11, day, 0, 0, 0, 0, time.UTC) }
	items := []Item{
		{ID: "inbox", Kind: Todo, Status: Open, When: WhenInbox},
		{ID: "anytime", Kind: Todo, Status: Open, When: WhenAnytime},
		{ID: "someday", Kind: Todo, Status: Open, When: WhenSomeday},
		{ID: "today", Kind: Todo, Status: Open, When: today},
		{ID: "overdue", Kind: Todo, Status: Open, When: "2026-11-20"},
		{ID: "due", Kind: Todo, Status: Open, When: WhenSomeday, Deadline: today},
		{ID: "later", Kind: Todo, Status: Open, When: "2026-12-24"},
		{ID: "soon", Kind: Todo, Status: Open, When: "2026-11-28"},
		{ID: "done", Kind: Todo, Status: Done, When: today, Completed: at(25)},
		{ID: "canceled", Kind: Todo, Status: Canceled, When: WhenAnytime, Completed: at(26)},
		{ID: "project", Kind: Project, Status: Open, When: today},
	}
	for name, tc := range map[string]struct {
		got  []Item
		want string
	}{
		"Inbox":    {Inbox(items), "inbox"},
		"Today":    {Today(items, today), "today overdue due"},
		"Upcoming": {Upcoming(items, today), "soon later"},
		"Anytime":  {Anytime(items, today), "anytime today overdue"},
		"Someday":  {Someday(items), "someday due"},
		"Logbook":  {Logbook(items), "canceled done"},
	} {
		var ids []string
		for _, it := range tc.got {
			ids = append(ids, it.ID)
		}
		if got := strings.Join(ids, " "); got != tc.want {
			t.Errorf("%s = %q, want %q", name, got, tc.want)
		}
	}
}

func TestRepeat(t *testing.T) {
	done := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 12, 0, 0, 0, time.Local) }
	for _, c := range []struct {
		it             Item
		when, deadline string
	}{
		// On schedule: the next of the rule's days after the one it was done on.
		{Item{When: "2026-01-31", Repeat: "every month", Completed: done(2026, 1, 31)}, "2026-02-28", ""},
		{Item{When: "2026-11-02", Repeat: "every week", Completed: done(2026, 11, 20)}, "2026-11-23", ""},
		{Item{When: "2026-11-02", Deadline: "2026-11-04", Repeat: "every 2 weeks", Completed: done(2026, 11, 2)}, "2026-11-16", "2026-11-18"},
		// After done: counted from the day it was done.
		{Item{When: "2026-11-02", Repeat: "every 3 days after done", Completed: done(2026, 11, 20)}, "2026-11-23", ""},
		// No start date: the deadline repeats.
		{Item{When: WhenAnytime, Deadline: "2026-11-30", Repeat: "every month", Completed: done(2026, 11, 29)}, WhenAnytime, "2026-12-30"},
		{Item{When: WhenAnytime, Repeat: "every year", Completed: done(2026, 2, 28)}, "2027-02-28", ""},
	} {
		c.it.Status, c.it.Notes = Done, "- [x] one"
		nx := c.it.next()
		if nx.When != c.when || nx.Deadline != c.deadline || nx.Status != Open || nx.Notes != "- [ ] one" || nx.Repeat != c.it.Repeat {
			t.Errorf("%s from %s: next %+v, want when %s, deadline %s", c.it.Repeat, c.it.When, nx, c.when, c.deadline)
		}
	}
	for _, rule := range []string{"every", "every 0 days", "each week", "every fortnight", "every 2 weeks after"} {
		if _, _, _, err := ParseRepeat(rule); err == nil {
			t.Errorf("ParseRepeat(%q) took it", rule)
		}
	}

	// Done, the rule moves to the next one, which a save makes.
	s := Store{Dir: t.TempDir()}
	it := Item{Kind: Todo, Title: "Water the plants", When: "2026-11-27", Repeat: "every week"}
	if err := s.Save(&it); err != nil {
		t.Fatal(err)
	}
	it.SetStatus(Done, done(2026, 11, 27))
	if err := s.Save(&it); err != nil {
		t.Fatal(err)
	}
	items, _ := s.Load()
	slices.SortFunc(items, func(a, b Item) int { return strings.Compare(string(a.Status), string(b.Status)) })
	if len(items) != 2 || items[0].Repeat != "" || items[0].Status != Done || items[1].When != "2026-12-04" || items[1].Repeat != "every week" {
		t.Fatalf("after done: %+v", items)
	}
}

func TestOrderAndTrash(t *testing.T) {
	s := Store{Dir: t.TempDir()}
	a := Item{Kind: Todo, Title: "a", Created: time.Unix(100, 0)}
	b := Item{Kind: Todo, Title: "b", Created: time.Unix(200, 0)}
	c := Item{Kind: Todo, Title: "c", Created: time.Unix(300, 0), Order: 150} // dragged between a and b
	for _, it := range []*Item{&a, &b, &c} {
		if err := s.Save(it); err != nil {
			t.Fatal(err)
		}
	}
	items, _ := s.Load()
	if got := []string{items[0].ID, items[1].ID, items[2].ID}; !slices.Equal(got, []string{"a", "c", "b"}) {
		t.Fatalf("order %v", got)
	}
	if err := s.Delete(Todo, "c"); err != nil {
		t.Fatal(err)
	}
	if trash, _ := s.Trash(); len(trash) != 1 || trash[0].ID != "c" {
		t.Fatalf("trash %+v", trash)
	}
	if err := s.PutBack(Todo, "c"); err != nil {
		t.Fatal(err)
	}
	if items, _ := s.Load(); len(items) != 3 {
		t.Fatalf("put back: %d items", len(items))
	}
	if err := s.Delete(Todo, "c"); err != nil {
		t.Fatal(err)
	}
	if err := s.EmptyTrash(); err != nil {
		t.Fatal(err)
	}
	if trash, err := s.Trash(); len(trash) != 0 || err != nil {
		t.Fatalf("emptied: %+v, %v", trash, err)
	}
}

// A file a Windows editor saved: a BOM, and \r\n at the ends of the lines.
func TestParseWindowsFile(t *testing.T) {
	it, err := Parse([]byte("\ufeff---\r\nstatus: open\r\nwhen: \"2026-12-01\"\r\n---\r\n# Renew passport\r\n\r\n- [ ] the form\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if it.Title != "Renew passport" || it.When != "2026-12-01" || it.Notes != "- [ ] the form" {
		t.Errorf("got %q, when %q, notes %q", it.Title, it.When, it.Notes)
	}
}
