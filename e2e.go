//go:build e2e

package main

// Lets a test runner or an agent drive the app, in builds made for that:
//
//	GOFLAGS=-tags=e2e mygo build -debug
//	MYGO_AUTOMATION=/tmp/sebastian.sock ./Sebastian
import (
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/plugins/automation"
)

func init() {
	name = "Sebastian E2E"
	// On the Mac's own screen, centered, leaving the other screens to whoever
	// is at the computer.
	place = func(o *mygo.WindowOptions) {
		for _, d := range mygo.Screen.Displays() {
			if d.Internal {
				a := d.WorkArea
				o.X, o.Y = a.X+max(0, a.Width-o.Width)/2, a.Y+max(0, a.Height-o.Height)/2
			}
		}
	}
}
