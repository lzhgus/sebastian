// Package core is the task model and its store: a folder of Markdown files,
// one per item, that people, git and other tools can read and edit too.
//
//	---
//	status: open
//	when: "2026-12-01"
//	tags: [home]
//	created: 2026-11-27T10:00:00Z
//	---
//	# Buy milk
//
//	Notes in Markdown, checklists included.
//
// The front matter is optional: a file that says only "Buy milk" is an open
// to-do in the Inbox. Keys this version doesn't know are kept as they are.
package core

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Kind is what an item is, which is also the folder its file is in.
type Kind string

// Kinds.
const (
	Todo    Kind = "todo"
	Project Kind = "project"
	// Area is a part of life, such as Home or Work, that projects and to-dos
	// belong to for good: it is never done.
	Area Kind = "area"
)

// Status is how far an item is.
type Status string

// Statuses.
const (
	Open     Status = "open"
	Done     Status = "done"
	Canceled Status = "canceled"
)

// What Item.When is when it isn't a date.
const (
	WhenInbox   = "inbox"
	WhenAnytime = "anytime"
	WhenSomeday = "someday"
)

// Item is a to-do or a project.
type Item struct {
	ID    string `yaml:"-"` // the file's name without ".md"
	Kind  Kind   `yaml:"-"`
	Title string `yaml:"-"` // the first line
	Notes string `yaml:"-"` // the Markdown under it

	Status Status `yaml:"status"`
	// When is when to start: WhenInbox, WhenAnytime, WhenSomeday or a date as
	// 2006-01-02. Deadline is a date, or empty.
	When     string `yaml:"when"`
	Deadline string `yaml:"deadline,omitempty"`
	// Evening sets a to-do of Today aside for later in the day.
	Evening bool   `yaml:"evening,omitempty"`
	Project string `yaml:"project,omitempty"` // a project's ID
	Area    string `yaml:"area,omitempty"`    // an area's ID, of a project or a to-do in none
	// Heading is the section of its project the to-do is under, by name.
	Heading string   `yaml:"heading,omitempty"`
	Tags    []string `yaml:"tags,omitempty,flow"`
	// Reminder is the time of day, as 15:04, to be reminded on the day of When.
	Reminder string `yaml:"reminder,omitempty"`
	// Repeat is a rule, as "every 2 weeks" or "every month after done": once
	// the to-do is done or canceled, the next one is made, and the rule moves to it.
	Repeat string `yaml:"repeat,omitempty"`
	// Order places the item among the others: by it where it is set, and else
	// by Created. See Rank.
	Order     float64   `yaml:"order,omitempty"`
	Created   time.Time `yaml:"created,omitempty"`
	Completed time.Time `yaml:"completed,omitempty"`

	// Extra is the front matter this version doesn't know, written back as read.
	Extra map[string]any `yaml:",inline"`
}

// Parse reads an item from its file's content. The ID and the kind are the
// file's name and folder, which Store.Load fills in.
func Parse(data []byte) (Item, error) {
	// Windows editors may end lines with \r\n, and start the file with a BOM.
	s := strings.TrimPrefix(strings.ReplaceAll(string(data), "\r\n", "\n"), "\ufeff")
	var it Item
	if rest, ok := strings.CutPrefix(s, "---"); ok && strings.HasPrefix(rest, "\n") {
		front, body, closed := strings.Cut(rest+"\n", "\n---\n")
		if !closed {
			return it, errors.New("front matter has no closing ---")
		}
		if err := yaml.Unmarshal([]byte(front), &it); err != nil {
			return it, err
		}
		s = body
	}
	title, notes, _ := strings.Cut(strings.TrimLeft(s, "\n"), "\n")
	it.Title = strings.TrimSpace(strings.TrimPrefix(title, "# "))
	it.Notes = strings.TrimSpace(notes)
	return it, it.check()
}

// Markdown is the content of the item's file.
func (it Item) Markdown() ([]byte, error) {
	front, err := yaml.Marshal(it)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	// A title is one line: Parse takes the rest as notes.
	fmt.Fprintf(&b, "---\n%s---\n# %s\n", front, strings.Join(strings.Fields(it.Title), " "))
	if it.Notes != "" {
		b.WriteString("\n" + it.Notes + "\n")
	}
	return []byte(b.String()), nil
}

// SetStatus completes, cancels or reopens the item, with when it was.
func (it *Item) SetStatus(s Status, now time.Time) {
	if s == it.Status {
		return
	}
	it.Status, it.Completed = s, time.Time{}
	if s != Open {
		it.Completed = now.UTC().Truncate(time.Second)
	}
}

// check fills in the defaults and refuses values the views can't place, as a
// file edited by hand or a model's tool call may have them.
func (it *Item) check() error {
	if it.Status == "" {
		it.Status = Open
	}
	if it.When == "" {
		it.When = WhenInbox
	}
	switch it.Status {
	case Open, Done, Canceled:
	default:
		return fmt.Errorf("status %q: want open, done or canceled", it.Status)
	}
	switch it.When {
	case WhenInbox, WhenAnytime, WhenSomeday:
	default:
		if !isDate(it.When) {
			return fmt.Errorf("when %q: want inbox, anytime, someday or a date as 2006-01-02", it.When)
		}
	}
	if it.Deadline != "" && !isDate(it.Deadline) {
		return fmt.Errorf("deadline %q: want a date as 2006-01-02", it.Deadline)
	}
	if _, err := time.Parse("15:04", it.Reminder); it.Reminder != "" && err != nil {
		return fmt.Errorf("reminder %q: want a time of day as 15:04", it.Reminder)
	}
	if _, _, _, err := ParseRepeat(it.Repeat); it.Repeat != "" && err != nil {
		return err
	}
	return nil
}

// Rank is where the item is among the others, the lowest first.
func (it Item) Rank() float64 {
	if it.Order != 0 {
		return it.Order
	}
	// ponytail: ranks are seconds, so a float64 halves the gap between two
	// items some twenty times before the order collapses. Renumber the list
	// then, if anyone drags that much.
	if it.Created.IsZero() { // a file written by hand: first, in the order of its name
		return 0
	}
	return float64(it.Created.Unix())
}

// ParseRepeat reads a rule: "every [n] day|week|month|year[s] [after done]".
func ParseRepeat(rule string) (n int, unit string, afterDone bool, err error) {
	f := strings.Fields(strings.ToLower(rule))
	bad := fmt.Errorf("repeat %q: want every [n] day|week|month|year[s] [after done]", rule)
	if len(f) >= 2 && f[len(f)-2] == "after" && f[len(f)-1] == "done" {
		afterDone, f = true, f[:len(f)-2]
	}
	if len(f) < 2 || f[0] != "every" {
		return 0, "", false, bad
	}
	n = 1
	if len(f) == 3 {
		if _, err := fmt.Sscan(f[1], &n); err != nil || n < 1 || n > 999 {
			return 0, "", false, bad
		}
	} else if len(f) != 2 {
		return 0, "", false, bad
	}
	unit = strings.TrimSuffix(f[len(f)-1], "s")
	if !slices.Contains([]string{"day", "week", "month", "year"}, unit) {
		return 0, "", false, bad
	}
	return n, unit, afterDone, nil
}

// next is the to-do that follows a repeating one done or canceled: on the
// rule's next day after the last one, or after the day it was done.
func (it Item) next() Item {
	n, unit, afterDone, _ := ParseRepeat(it.Repeat)
	done := it.Completed.Local().Format(time.DateOnly)
	dated := isDate(it.When)
	base := done
	if !afterDone && dated {
		base = it.When
	} else if !afterDone && it.Deadline != "" {
		base = it.Deadline
	}
	// The first of the rule's days after the one it was done on: one missed
	// for a while isn't followed by a backlog.
	next := step(base, n, unit)
	for k := 2; next <= done; k++ {
		next = step(base, k*n, unit)
	}
	nx := it
	nx.ID, nx.Status, nx.Created, nx.Completed, nx.Order = "", Open, time.Time{}, time.Time{}, 0
	nx.Notes = strings.NewReplacer("- [x] ", "- [ ] ", "- [X] ", "- [ ] ").Replace(it.Notes)
	switch {
	case dated && it.Deadline != "":
		nx.When, nx.Deadline = next, step(next, days(it.When, it.Deadline), "day")
	case it.Deadline != "":
		nx.Deadline = next
	default:
		nx.When = next
	}
	return nx
}

// step is the date n units after the date d, at the end of a month that is
// shorter than d's day: a month after January 31 is February's last day.
func step(d string, n int, unit string) string {
	t, _ := time.Parse(time.DateOnly, d)
	switch unit {
	case "day":
		t = t.AddDate(0, 0, n)
	case "week":
		t = t.AddDate(0, 0, 7*n)
	case "month", "year":
		if unit == "year" {
			n *= 12
		}
		first := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, time.UTC)
		t = first.AddDate(0, 0, min(t.Day(), first.AddDate(0, 1, -1).Day())-1)
	}
	return t.Format(time.DateOnly)
}

func days(from, to string) int {
	a, _ := time.Parse(time.DateOnly, from)
	b, _ := time.Parse(time.DateOnly, to)
	return int(b.Sub(a).Hours() / 24)
}

func isDate(s string) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil
}

// The lists of to-dos, in the order of items. today is a date as 2006-01-02,
// which dates compare with as text.

// Inbox is what has no place yet.
func Inbox(items []Item) []Item {
	return pick(items, func(it Item) bool { return it.Status == Open && it.When == WhenInbox })
}

// Today is what starts today or should have, and what is due.
func Today(items []Item, today string) []Item {
	return pick(items, func(it Item) bool {
		return it.Status == Open && (started(it, today) || it.Deadline != "" && it.Deadline <= today)
	})
}

// Upcoming is what starts after today, soonest first.
func Upcoming(items []Item, today string) []Item {
	out := pick(items, func(it Item) bool { return it.Status == Open && isDate(it.When) && it.When > today })
	slices.SortStableFunc(out, func(a, b Item) int { return strings.Compare(a.When, b.When) })
	return out
}

// Anytime is what can be done now, Today's included.
func Anytime(items []Item, today string) []Item {
	return pick(items, func(it Item) bool {
		return it.Status == Open && (it.When == WhenAnytime || started(it, today))
	})
}

// Someday is what waits for a decision.
func Someday(items []Item) []Item {
	return pick(items, func(it Item) bool { return it.Status == Open && it.When == WhenSomeday })
}

// Logbook is what is done or canceled, the latest first.
func Logbook(items []Item) []Item {
	out := pick(items, func(it Item) bool { return it.Status != Open })
	slices.SortStableFunc(out, func(a, b Item) int { return b.Completed.Compare(a.Completed) })
	return out
}

// View is the list of that name: inbox, today, upcoming, anytime, someday or
// logbook. It reports whether there is one.
func View(items []Item, name, today string) ([]Item, bool) {
	switch name {
	case "inbox":
		return Inbox(items), true
	case "today":
		return Today(items, today), true
	case "upcoming":
		return Upcoming(items, today), true
	case "anytime":
		return Anytime(items, today), true
	case "someday":
		return Someday(items), true
	case "logbook":
		return Logbook(items), true
	}
	return nil, false
}

func started(it Item, today string) bool { return isDate(it.When) && it.When <= today }

func pick(items []Item, keep func(Item) bool) []Item {
	var out []Item
	for _, it := range items {
		if it.Kind == Todo && keep(it) {
			out = append(out, it)
		}
	}
	return out
}
