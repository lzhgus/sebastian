// Sebastian is a to-do list a butler helps with: lists over a folder of
// Markdown files, and a model of the user's choosing that sorts them out.
//
//	bun run dev    # live reload
//	bun run build  # the app, in build/
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

// name is the app's, which decides where its settings and its key are kept.
// A build for tests takes another (e2e.go), and so leaves the user's alone.
var name = "Sebastian"

// quick is the Quick Entry window, or nil while it is closed. Only the main
// thread, where the app's callbacks run, reads and writes it.
var quick *mygo.Window

// place may move a window before it opens: a build for tests puts its
// windows on the Mac's own screen (e2e.go), out of the way of the others.
var place = func(*mygo.WindowOptions) {}

func main() {
	app := mygo.App
	app.SetName(name) // first: the settings are found by it

	butler, err := newButler()
	if err != nil {
		log.Fatal(err)
	}
	mygo.Bind(butler)
	// sebastian://auth ends a phone's sign-in to Google Drive (driveapi.go).
	app.OnOpenURL(openURL)
	app.OnDidBecomeActive(becameActive)
	// A newer version, from sebastian.lzhgus.com: checked a day apart, and
	// from the menu. Builds that cannot update, as in development, never check.
	mygo.Use(updater.Plugin)

	app.WhenReady(func() {
		app.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
			{Label: "Sebastian", Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleAbout},
				updater.MenuItem(),
				mygo.Separator(),
				{Role: mygo.RoleServices},
				mygo.Separator(),
				{Role: mygo.RoleHide},
				{Role: mygo.RoleHideOthers},
				{Role: mygo.RoleUnhide},
				mygo.Separator(),
				{Role: mygo.RoleQuit},
			}},
			{Label: "File", Submenu: []*mygo.MenuItem{
				{Label: "New Window", Accelerator: "Alt+CmdOrCtrl+N", Click: func(*mygo.MenuItem, *mygo.Window) { open() }},
				{Label: "Quick Entry", Accelerator: "Ctrl+Alt+Space", Click: func(*mygo.MenuItem, *mygo.Window) { quickEntry() }},
				{Type: mygo.MenuItemSeparator},
				{Label: "Print…", Accelerator: "CmdOrCtrl+P", Click: func(_ *mygo.MenuItem, w *mygo.Window) {
					if w != nil {
						w.Page().Print()
					}
				}},
				{Role: mygo.RoleClose},
			}},
			// Undo and Redo ask the page, which undoes its typing in a field, and
			// else the last change to the to-dos.
			{Label: "Edit", Submenu: []*mygo.MenuItem{
				{Label: "Undo", Accelerator: "CmdOrCtrl+Z", Click: func(*mygo.MenuItem, *mygo.Window) { undo("undo") }},
				{Label: "Redo", Accelerator: "Shift+CmdOrCtrl+Z", Click: func(*mygo.MenuItem, *mygo.Window) { undo("redo") }},
				{Type: mygo.MenuItemSeparator},
				{Role: mygo.RoleCut},
				{Role: mygo.RoleCopy},
				{Role: mygo.RolePaste},
				{Role: mygo.RoleSelectAll},
			}},
			{Role: mygo.RoleViewMenu},
			{Role: mygo.RoleWindowMenu},
		}))
		show()
		// From anywhere: the window, with the cursor in the line to Sebastian.
		if err := mygo.GlobalShortcut.Register("CmdOrCtrl+Shift+Space", func() {
			Summon.Emit(show(), "")
		}); err != nil {
			log.Println("the shortcut to summon Sebastian:", err)
		}
		// From anywhere: a small window to jot a to-do down into the Inbox. Not
		// ⌃Space, which switches the input source on many Macs.
		if err := mygo.GlobalShortcut.Register("Ctrl+Alt+Space", quickEntry); err != nil {
			log.Println("the shortcut for Quick Entry:", err)
		}
		go butler.watch()
		go butler.remind()
	})
	// Closing the window leaves the app there for the shortcut.
	app.OnWindowAllClosed(func() {})
	app.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			show()
		}
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// show brings a window of the lists to the front, opening one when there is none.
func show() *mygo.Window {
	for _, w := range mygo.Windows() {
		if w != quick {
			w.Show()
			w.Focus()
			return w
		}
	}
	return open()
}

// open opens another window of the lists.
func open() *mygo.Window {
	opts := mygo.WindowOptions{
		Title:          "Sebastian",
		Width:          1080,
		Height:         720,
		MinWidth:       560,
		MinHeight:      420,
		TitleBarStyle:  mygo.TitleBarHidden,
		TitleBarHeight: 52,
		// The page's wash lets a little of the desktop through, blurred.
		Transparent: true,
		Vibrancy:    mygo.VibrancySidebar,
		URL:         "/",
	}
	place(&opts)
	w := mygo.NewWindow(opts)
	w.Show()
	w.Focus()
	return w
}

// quickEntry opens the Quick Entry window, over whatever app is in front.
func quickEntry() {
	if quick == nil {
		opts := mygo.WindowOptions{
			Title:          "Quick Entry",
			Width:          560,
			Height:         240,
			MinWidth:       420,
			MinHeight:      200,
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 28,
			AlwaysOnTop:    true,
			Transparent:    true,
			Vibrancy:       mygo.VibrancySidebar,
			URL:            "/?quick",
		}
		place(&opts)
		quick = mygo.NewWindow(opts)
		quick.OnClosed(func() { quick = nil })
	}
	quick.Show()
	quick.Focus()
}

// undo asks the window in front to undo or redo, if one is.
func undo(what string) {
	if w := mygo.FocusedWindow(); w != nil {
		Undo.Emit(w, what)
	}
}
