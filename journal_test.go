package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lzhgus/sebastian/core"
)

func TestJournalUndoesAndRedoes(t *testing.T) {
	s := core.Store{Dir: t.TempDir()}
	var j journal
	it := core.Item{Kind: core.Todo, Title: "Buy milk"}
	if err := j.do(s.Dir, func() error { return s.Save(&it) }); err != nil {
		t.Fatal(err)
	}
	it.Title = "Buy oat milk"
	j.do(s.Dir, func() error { return s.Save(&it) })
	j.do(s.Dir, func() error { return s.Delete(core.Todo, it.ID) })
	j.do(s.Dir, func() error { return nil }) // changes nothing, so isn't journaled

	title := func() string {
		items, _ := s.Load()
		if len(items) == 0 {
			return ""
		}
		return items[0].Title
	}
	for _, want := range []string{"Buy oat milk", "Buy milk", ""} {
		if ok, err := j.back(s.Dir, false); !ok || err != nil || title() != want {
			t.Fatalf("undo: %v %v, title %q, want %q", ok, err, title(), want)
		}
	}
	if ok, _ := j.back(s.Dir, false); ok {
		t.Fatal("undid more than was done")
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "trash", "tasks", "buy-milk.md")); err == nil {
		t.Fatal("the trash kept what the undone delete put there")
	}
	for _, want := range []string{"Buy milk", "Buy oat milk", ""} {
		if ok, err := j.back(s.Dir, true); !ok || err != nil || title() != want {
			t.Fatalf("redo: %v %v, title %q, want %q", ok, err, title(), want)
		}
	}
}
