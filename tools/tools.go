// Package tools is what an assistant can do with the items: the same five
// calls for the app's own chat and, through the MCP server, for other agents.
package tools

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lzhgus/sebastian/core"
)

// Tool is one call: its JSON Schema is of the arguments Call takes.
type Tool struct {
	Name        string
	Description string
	Schema      json.RawMessage
	Call        func(s core.Store, arguments json.RawMessage) (string, error)
}

const fields = `
	"title": {"type": "string"},
	"notes": {"type": "string", "description": "Markdown. Checklists are '- [ ] step' lines."},
	"when": {"type": "string", "description": "When to start: inbox (not decided), anytime, someday, or a date as YYYY-MM-DD. A date puts it in Today on that day."},
	"evening": {"type": "boolean", "description": "With when on today's date: set aside for this evening."},
	"deadline": {"type": "string", "description": "The date it is due, as YYYY-MM-DD. Empty for none."},
	"heading": {"type": "string", "description": "The section of its project it is under, by name. Empty for none."},
	"project": {"type": "string", "description": "The id of a project. Empty for none."},
	"area": {"type": "string", "description": "The id of an area (such as Home or Work), for a project, or a to-do in no project. Empty for none."},
	"reminder": {"type": "string", "description": "A time of day as HH:MM to be reminded at, on the day of when. Empty for none."},
	"repeat": {"type": "string", "description": "For a to-do that comes back: every [n] day|week|month|year[s], with ' after done' to count from when it is done instead of its last date. Done or canceled, the next one is made. Empty for none."},
	"tags": {"type": "array", "items": {"type": "string"}}`

const ref = `
	"id": {"type": "string", "description": "As list prints it."},
	"kind": {"type": "string", "enum": ["todo", "project", "area"], "description": "todo unless said."}`

// All is every tool.
func All() []Tool {
	return []Tool{
		{
			Name:        "list",
			Description: "Lists to-dos as 'id | title | fields', under a line with today's date. Views: inbox (to sort out), today, upcoming, anytime, someday, logbook (done and canceled, latest first), all (every open to-do), projects, areas.",
			Schema: json.RawMessage(`{"type": "object", "required": ["view"], "properties": {
	"view": {"type": "string", "enum": ["inbox", "today", "upcoming", "anytime", "someday", "logbook", "all", "projects", "areas"]},
	"project": {"type": "string", "description": "Only the to-dos of this project id."},
	"query": {"type": "string", "description": "Only those whose title or notes have this text."}}}`),
			Call: list,
		},
		{
			Name:        "get",
			Description: "Returns one item in full, notes included, as its Markdown file.",
			Schema:      json.RawMessage(`{"type": "object", "required": ["id"], "properties": {` + ref + `}}`),
			Call:        get,
		},
		{
			Name:        "add",
			Description: "Adds a to-do, or a project or an area with that kind. Without when it goes to the Inbox. Returns its id.",
			Schema: json.RawMessage(`{"type": "object", "required": ["title"], "properties": {
	"kind": {"type": "string", "enum": ["todo", "project", "area"]},` + fields + `}}`),
			Call: add,
		},
		{
			Name:        "update",
			Description: "Changes the fields given of one item and leaves the others. Status done completes it, canceled cancels it, open brings it back.",
			Schema: json.RawMessage(`{"type": "object", "required": ["id"], "properties": {` + ref + `,
	"status": {"type": "string", "enum": ["open", "done", "canceled"]},` + fields + `}}`),
			Call: update,
		},
		{
			Name:        "delete",
			Description: "Moves one item to the trash. Prefer update with status canceled, which keeps it in the logbook.",
			Schema:      json.RawMessage(`{"type": "object", "required": ["id"], "properties": {` + ref + `}}`),
			Call:        del,
		},
	}
}

// arguments is every tool's: each reads the fields its schema names. A nil
// pointer is a field the call left out, which update leaves as it is.
type arguments struct {
	ID       string       `json:"id"`
	Kind     core.Kind    `json:"kind"`
	View     string       `json:"view"`
	Query    string       `json:"query"`
	Title    *string      `json:"title"`
	Notes    *string      `json:"notes"`
	When     *string      `json:"when"`
	Deadline *string      `json:"deadline"`
	Evening  *bool        `json:"evening"`
	Heading  *string      `json:"heading"`
	Project  *string      `json:"project"`
	Area     *string      `json:"area"`
	Reminder *string      `json:"reminder"`
	Repeat   *string      `json:"repeat"`
	Tags     *[]string    `json:"tags"`
	Status   *core.Status `json:"status"`
}

// parse reads a model's arguments. A field no tool has is an error it can
// correct, rather than a change that silently didn't happen.
func parse(raw json.RawMessage) (arguments, error) {
	a := arguments{Kind: core.Todo}
	if len(bytes.TrimSpace(raw)) == 0 {
		return a, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	err := dec.Decode(&a)
	return a, err
}

func (a arguments) apply(it *core.Item, items []core.Item) error {
	if a.Title != nil {
		it.Title = *a.Title
	}
	if a.Notes != nil {
		it.Notes = *a.Notes
	}
	if a.When != nil {
		it.When = *a.When
	}
	if a.Deadline != nil {
		it.Deadline = *a.Deadline
	}
	if a.Evening != nil {
		it.Evening = *a.Evening
	}
	if a.Heading != nil {
		it.Heading = *a.Heading
	}
	if a.Tags != nil {
		it.Tags = *a.Tags
	}
	if a.Reminder != nil {
		it.Reminder = *a.Reminder
	}
	if a.Repeat != nil {
		it.Repeat = *a.Repeat
	}
	if a.Status != nil {
		it.SetStatus(*a.Status, time.Now())
	}
	if a.Area != nil {
		if *a.Area != "" && find(items, core.Area, *a.Area) == nil {
			return fmt.Errorf("no area %q: list the areas for their ids", *a.Area)
		}
		it.Area = *a.Area
	}
	if a.Project != nil {
		if *a.Project != "" && find(items, core.Project, *a.Project) == nil {
			return fmt.Errorf("no project %q: list the projects for their ids", *a.Project)
		}
		it.Project = *a.Project
	}
	return nil
}

func find(items []core.Item, kind core.Kind, id string) *core.Item {
	i := slices.IndexFunc(items, func(it core.Item) bool { return it.Kind == kind && it.ID == id })
	if i < 0 {
		return nil
	}
	return &items[i]
}

// load is the items and the one the arguments refer to. A file that can't be
// read fails only the call that is about it.
func load(s core.Store, a arguments) ([]core.Item, *core.Item, error) {
	items, bad := s.Load()
	it := find(items, a.Kind, a.ID)
	if it == nil {
		if bad != nil {
			return nil, nil, fmt.Errorf("no %s %q among those readable: %w", a.Kind, a.ID, bad)
		}
		return nil, nil, fmt.Errorf("no %s %q: list for the ids", a.Kind, a.ID)
	}
	return items, it, nil
}

// ponytail: a list prints at most this many items and says how many it left
// out. Page it when a logbook that long needs reading.
const most = 100

func list(s core.Store, raw json.RawMessage) (string, error) {
	a, err := parse(raw)
	if err != nil {
		return "", err
	}
	// ponytail: every call reads the folder again, which a few thousand files
	// take milliseconds for. Keep the items in memory when that shows.
	items, bad := s.Load()
	now := time.Now()
	today := now.Format(time.DateOnly)
	out, ok := core.View(items, a.View, today)
	switch {
	case ok:
	case a.View == "all":
		out = slices.DeleteFunc(slices.Clone(items), func(it core.Item) bool { return it.Kind != core.Todo || it.Status != core.Open })
	case a.View == "projects":
		out = slices.DeleteFunc(slices.Clone(items), func(it core.Item) bool { return it.Kind != core.Project || it.Status != core.Open })
	case a.View == "areas":
		out = slices.DeleteFunc(slices.Clone(items), func(it core.Item) bool { return it.Kind != core.Area })
	default:
		return "", fmt.Errorf("view %q: want inbox, today, upcoming, anytime, someday, logbook, all, projects or areas", a.View)
	}
	query := strings.ToLower(a.Query)
	out = slices.DeleteFunc(out, func(it core.Item) bool {
		return a.Project != nil && *a.Project != "" && it.Project != *a.Project ||
			query != "" && !strings.Contains(strings.ToLower(it.Title+"\n"+it.Notes), query)
	})

	var b strings.Builder
	fmt.Fprintf(&b, "today is %s, %s. %s: %d", today, now.Weekday(), a.View, len(out))
	if len(out) > most {
		fmt.Fprintf(&b, ", the first %d shown", most)
		out = out[:most]
	}
	b.WriteByte('\n')
	for _, it := range out {
		fmt.Fprintf(&b, "%s | %s", it.ID, it.Title)
		if it.Kind == core.Todo {
			fmt.Fprintf(&b, " | when=%s", it.When)
		}
		if it.Deadline != "" {
			fmt.Fprintf(&b, " | deadline=%s", it.Deadline)
		}
		if it.Project != "" {
			fmt.Fprintf(&b, " | project=%s", it.Project)
		}
		if it.Area != "" {
			fmt.Fprintf(&b, " | area=%s", it.Area)
		}
		if it.Reminder != "" {
			fmt.Fprintf(&b, " | reminder=%s", it.Reminder)
		}
		if it.Repeat != "" {
			fmt.Fprintf(&b, " | repeat=%s", it.Repeat)
		}
		if len(it.Tags) > 0 {
			fmt.Fprintf(&b, " | tags=%s", strings.Join(it.Tags, ","))
		}
		if it.Status != core.Open {
			fmt.Fprintf(&b, " | %s %s", it.Status, it.Completed.Local().Format(time.DateOnly))
		}
		b.WriteByte('\n')
	}
	if bad != nil {
		fmt.Fprintf(&b, "files that could not be read, and are not listed:\n%v\n", bad)
	}
	return b.String(), nil
}

func get(s core.Store, raw json.RawMessage) (string, error) {
	a, err := parse(raw)
	if err != nil {
		return "", err
	}
	_, it, err := load(s, a)
	if err != nil {
		return "", err
	}
	data, err := it.Markdown()
	return string(data), err
}

func add(s core.Store, raw json.RawMessage) (string, error) {
	a, err := parse(raw)
	if err != nil {
		return "", err
	}
	if a.Title == nil || strings.TrimSpace(*a.Title) == "" {
		return "", fmt.Errorf("a title is required")
	}
	items, _ := s.Load() // for the projects: an unreadable file doesn't stop an addition
	it := core.Item{Kind: a.Kind}
	if err := a.apply(&it, items); err != nil {
		return "", err
	}
	if err := s.Save(&it); err != nil {
		return "", err
	}
	return fmt.Sprintf("added %s %s (when=%s)", it.Kind, it.ID, it.When), nil
}

func update(s core.Store, raw json.RawMessage) (string, error) {
	a, err := parse(raw)
	if err != nil {
		return "", err
	}
	items, it, err := load(s, a)
	if err != nil {
		return "", err
	}
	if err := a.apply(it, items); err != nil {
		return "", err
	}
	if err := s.Save(it); err != nil {
		return "", err
	}
	return fmt.Sprintf("updated %s %s (status=%s, when=%s)", it.Kind, it.ID, it.Status, it.When), nil
}

func del(s core.Store, raw json.RawMessage) (string, error) {
	a, err := parse(raw)
	if err != nil {
		return "", err
	}
	if _, _, err := load(s, a); err != nil {
		return "", err
	}
	if err := s.Delete(a.Kind, a.ID); err != nil {
		return "", err
	}
	return fmt.Sprintf("deleted %s %s", a.Kind, a.ID), nil
}
