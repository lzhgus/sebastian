// Package calendar reads the events of the user's calendars. It is a MyGo
// native module (see AGENTS.md): Store is implemented with EventKit in the
// Swift package in swift/, on macOS; elsewhere NewStore returns
// errors.ErrUnsupported.
package calendar

import (
	"context"

	"github.com/egoist/mygo/native"
)

// Store reads the events of the user's calendars.
//
//mygo:native
type Store interface {
	// Events returns the events from the day from up to and including the
	// day to, both "2006-01-02" in local time, across all calendars, sorted
	// by start. It asks for access to the calendars the first time; when
	// the user denies it, it returns ErrAccessDenied.
	Events(ctx context.Context, from, to string) ([]Event, error)
}

// Event is one calendar event on a day.
type Event struct {
	// Title is the event's title.
	Title string
	// Start is "2006-01-02T15:04" in local time, or "2006-01-02" when the
	// event lasts all day.
	Start string
	// End is in the format of Start; for an event lasting all day, it is
	// its last day.
	End    string
	AllDay bool
	// Calendar is the title of the event's calendar.
	Calendar string
	// Color is the color of the event's calendar, as "#rrggbb".
	Color string
}

var (
	// ErrAccessDenied is returned when the user has not allowed the app to
	// read their calendars (System Settings > Privacy & Security >
	// Calendars).
	ErrAccessDenied = native.NewError("calendar access denied")
	// ErrInvalidDate is returned for a day that is not "2006-01-02".
	ErrInvalidDate = native.NewError("invalid date: want YYYY-MM-DD")
)
