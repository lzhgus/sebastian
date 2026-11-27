package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/lzhgus/sebastian/core"
)

func TestTools(t *testing.T) {
	s := core.Store{Dir: t.TempDir()}
	byName := map[string]Tool{}
	for _, tool := range All() {
		if !json.Valid(tool.Schema) {
			t.Fatalf("%s: schema is not JSON: %s", tool.Name, tool.Schema)
		}
		byName[tool.Name] = tool
	}
	// call runs a tool and checks that its result, or its error, has want.
	call := func(name, args, want string) {
		t.Helper()
		got, err := byName[name].Call(s, json.RawMessage(args))
		if err != nil {
			got = "error: " + err.Error()
		}
		if !strings.Contains(got, want) {
			t.Fatalf("%s %s =\n%s\nwant it to contain %q", name, args, got, want)
		}
	}

	call("add", `{"title": "Seattle trip", "kind": "project"}`, "added project seattle-trip")
	call("add", `{"title": "Book the ferry"}`, "added todo book-the-ferry (when=inbox)")
	call("list", `{"view": "inbox"}`, "inbox: 1\nbook-the-ferry | Book the ferry | when=inbox\n")
	call("list", `{"view": "projects"}`, "seattle-trip | Seattle trip\n")

	// Sorting the inbox out: a project, a date, a tag, and the rest untouched.
	call("update", `{"id": "book-the-ferry", "project": "seattle-trip", "when": "2999-01-01", "tags": ["travel"], "notes": "- [ ] check times"}`, "when=2999-01-01")
	call("list", `{"view": "inbox"}`, "inbox: 0")
	call("list", `{"view": "upcoming", "project": "seattle-trip", "query": "FERRY"}`, "book-the-ferry | Book the ferry | when=2999-01-01 | project=seattle-trip | tags=travel")
	call("list", `{"view": "upcoming", "query": "no such text"}`, "upcoming: 0")
	call("get", `{"id": "book-the-ferry"}`, "# Book the ferry\n\n- [ ] check times\n")
	call("get", `{"id": "seattle-trip", "kind": "project"}`, "# Seattle trip")

	call("update", `{"id": "book-the-ferry", "evening": true, "heading": "Getting there"}`, "updated todo")
	call("get", `{"id": "book-the-ferry"}`, "evening: true\nproject: seattle-trip\nheading: Getting there\n")
	call("update", `{"id": "book-the-ferry", "status": "done"}`, "status=done")
	call("list", `{"view": "all"}`, "all: 0")
	call("list", `{"view": "logbook"}`, "book-the-ferry | Book the ferry | when=2999-01-01 | project=seattle-trip | tags=travel | done ")
	call("update", `{"id": "book-the-ferry", "status": "open", "project": ""}`, "status=open")
	call("list", `{"view": "all"}`, "book-the-ferry | Book the ferry | when=2999-01-01 | tags=travel\n")

	// What a model gets wrong comes back as an error it can act on.
	call("add", `{"title": " "}`, "error: a title is required")
	call("add", `{"title": "x", "due": "2026-12-01"}`, `error: json: unknown field "due"`)
	call("add", `{"title": "x", "when": "tomorrow"}`, `error: when "tomorrow"`)
	call("add", `{"title": "x", "project": "nope"}`, `error: no project "nope"`)
	call("update", `{"id": "nope", "title": "y"}`, `error: no todo "nope"`)
	call("update", `{"id": "../../etc/passwd", "title": "y"}`, "error: no todo")
	call("list", `{"view": "everything"}`, `error: view "everything"`)
	call("list", `{"view": "all"}`, "all: 1") // and none of them added anything

	// Areas, reminders and repeats; done, a repeating to-do brings the next.
	call("add", `{"kind": "area", "title": "Home"}`, "added area home")
	call("add", `{"title": "Water the plants", "when": "2999-01-01", "area": "home", "reminder": "09:30", "repeat": "every week"}`, "added todo water-the-plants")
	call("add", `{"title": "x", "repeat": "fortnightly"}`, `error: repeat "fortnightly"`)
	call("add", `{"title": "x", "reminder": "9am"}`, `error: reminder "9am"`)
	call("add", `{"title": "x", "area": "nope"}`, `error: no area "nope"`)
	call("update", `{"id": "water-the-plants", "status": "done"}`, "status=done")
	call("list", `{"view": "upcoming", "query": "plants"}`, "when=2999-01-08 | area=home | reminder=09:30 | repeat=every week")
	call("list", `{"view": "areas"}`, "home | Home")
	call("delete", `{"id": "water-the-plants-2"}`, "deleted todo")
	call("delete", `{"id": "book-the-ferry"}`, "deleted todo book-the-ferry")
	call("delete", `{"id": "book-the-ferry"}`, `error: no todo "book-the-ferry"`)
	call("list", `{"view": "all"}`, "all: 0")
}
