# Sebastian

A to-do list with a butler. The lists are Inbox, Today, Upcoming, Anytime,
Someday, Logbook, Trash, projects, and areas to keep projects in. The to-dos are Markdown
files in a folder of yours, and a model of your choosing reads and changes
them when you ask, which is how the Inbox gets sorted out.

There is no server and no account. Written in Go with
[MyGo](https://github.com/egoist/mygo).

**[Download for Mac](https://sebastian.lzhgus.com/download/latest)**, macOS 12
or newer, Apple silicon and Intel, or from the terminal:

```sh
curl -fsSL https://sebastian.lzhgus.com/download/install.sh | sh
```

**[Download for Windows](https://sebastian.lzhgus.com/download/latest-windows)**,
Windows 10 or newer ([Arm](https://sebastian.lzhgus.com/download/latest-windows-arm64)),
or from PowerShell:

```powershell
irm https://sebastian.lzhgus.com/download/install.ps1 | iex
```

The Windows installer isn't signed yet, so SmartScreen asks first: More info,
then Run anyway. On Windows the keys are Ctrl's where the Mac's are ⌘, and the
calendar's events aren't shown.

## Run it

With Go 1.27.4+ and [Bun](https://bun.sh):

```sh
bun install
bun run dev      # the app, reloading as the code changes
bun run build    # Sebastian.app and a disk image, in build/
go test ./...
sh e2e/run.sh    # the app itself, driven through every feature, in a home of its own
```

| Keys | |
|---|---|
| `⌘K`, or any letter | Go to a list, a project or a to-do by a few letters of its name, or ask Sebastian |
| `⌘J` | Open or close Sebastian |
| `⌘N`, Space, or + in the bar under the list | A new to-do, under the one selected and on its day and heading, or at the top (in Upcoming, tomorrow's) |
| `↑` `↓`, Return, Esc | Choose a to-do, open it, put it away |
| `⇧` with a click or an arrow, `⌘`-click, `⌘A` | Pick more to-dos, for the keys below to act on all |
| `⌘↑` `⌘↓`, or drag | Move them up or down; dragged onto a list of the sidebar, they go there |
| `⌘T` `⌘E` `⌘R` `⌘O` | Today, This Evening, Anytime, Someday |
| `⌘S` `⌘⇧D` `⌘⇧T` `⌘⇧C` `⌘⇧M` | When, deadline, tags, checklist, move to a project |
| `⌘.`, `⌥⌘K` | Complete, or bring back; cancel |
| `⌘D`, `⌫` | Duplicate, move to the trash |
| `⌘Z`, `⌘⇧Z` | Undo and redo what was changed in the app |
| `⌘1`–`⌘6` | The lists, from the Inbox to the Logbook |
| `⌘/`, `⌘,` | The sidebar, Settings |
| `⌥⌘N`, `⌘P` | Another window, print the list |
| `⌘⇧Space` | From anywhere: the window, with the cursor in the line to Sebastian |
| `⌃⌥Space` | From anywhere: Quick Entry, a small window to jot a to-do into the Inbox |

When takes what is typed, as `tomorrow`, `fri`, `next week`, `in 3 days`,
`dec 5` or `12/5`, and in Chinese, as `明天`, `下周三` or `3天后`; or a day
picked from the month. A reminder is a time on that day, told by a
notification while the app runs (closing the window leaves it running). The
icon's badge counts what is for today. Settings › To-dos can show the
calendar's events in Today and Upcoming, which macOS asks you to allow.

Settings › Appearance has the themes, light and dark. They are
[kero](https://github.com/egoist/kero)'s, under its MIT license (`src/themes.ts`).

## The folder

To-dos are in `~/Sebastian` until you choose another folder in Settings:

```
tasks/buy-milk.md
projects/seattle-trip.md
areas/home.md
```

```markdown
---
status: open
when: "2026-12-01"
deadline: "2026-12-05"
project: seattle-trip
tags: [travel]
reminder: "09:00"
repeat: every 2 weeks
created: 2026-11-27T10:00:00Z
---
# Book the ferry

Notes in Markdown.

- [ ] check the times
```

`when` is `inbox`, `anytime`, `someday` or a date; `evening: true` sets a
to-do of today aside for the evening, and `heading` is the section of its
project it is under. `area` is the area of a project, or of a to-do in no
project. `repeat` is `every [n] day|week|month|year[s]`, with `after done` to
count from the day it is done: once it is done or canceled, the next one is
made and the rule moves to it. `order` is where a to-do was dragged to. The checklist is the `- [ ]` lines of the notes. What is
deleted goes to `trash/` in the folder. The front matter is
optional: a file that says only `Buy milk` is a to-do in the Inbox. A file is
named after its title when it is made and keeps the name afterwards. Edit the
files with anything: the app shows the change as it happens, and keeps the
front matter it doesn't know.

The first time it opens, the app asks where to keep them, and Settings ›
To-dos can move them later (they are copied to a folder that has none, and
left where they were):

- **This Mac** (This PC on Windows): `~/Sebastian`.
- **iCloud Drive, Google Drive, OneDrive or Dropbox**, those installed: a
  `Sebastian` folder in the drive, which the drive's app syncs.
- **Synced with Google Drive**, on computers and phones alike: you sign in to
  Google in the browser, and the app itself syncs the folder with a
  `Sebastian` folder at the top of your Drive, as things change, on coming
  back to the app and every two minutes. It sees only the files it made
  there, so it doesn't share them with the Google Drive app's folder. A
  to-do two devices changed keeps both: the other's version is beside it, as
  `x-conflict.md`.
- **A private GitHub repository**: the folder becomes a git repository, and
  the [GitHub CLI](https://cli.github.com) you are signed in to (`gh auth
  login`) makes the repository; or give the address of one you made. The app
  then commits, pulls with a rebase and pushes, with the git on the computer,
  as things change, on coming back to the app and every two minutes. Two
  computers that changed the same to-do stop the sync, with both changes
  kept, for `git pull` in the folder to settle.

Pick one way to sync: a git repository in a cloud drive gets its `.git`
folder synced twice over, which can break it. On phones the to-dos are in
the app's own storage, synced with Google Drive.

## Sebastian

Choose a provider in Settings and paste its key: Anthropic, OpenAI, Google,
OpenRouter, or any server with OpenAI's API, such as Ollama. The key is kept
in the system's keychain, and the model is picked from those the provider
lists for it.

A conversation is for one errand: closing Sebastian ends it, and what came of
it is in the lists.

Other agents get the same five tools (`list`, `get`, `add`, `update`,
`delete`) from the MCP server, which needs no key of its own:

```sh
go install ./cmd/sebastian-mcp
claude mcp add sebastian -- sebastian-mcp -dir ~/Sebastian
```

## Releasing

Bump `version` in `mygo.config.ts`, then `scripts/release.sh`: it builds the
universal app, signs it with the Developer ID, has Apple notarize it, builds
the Windows installers (NSIS: `brew install makensis`), and uploads them and
the updates to the R2 bucket behind
[sebastian.lzhgus.com](https://sebastian.lzhgus.com) (`site/`, `functions/`,
`wrangler.toml`), the manifest last. Installed apps find it within a day, or
at once from Sebastian › Check for Updates…. The site deploys
when `site/` or `functions/` changes on `main`.

Google Drive's sign-in needs the app's OAuth clients at Google, with the
`drive.file` scope: a desktop app's for computers, which come back to
127.0.0.1, and a web app's for phones, which come back to
`https://sebastian.lzhgus.com/auth/` (`site/auth/`) and from there to the app
as a `sebastian://auth` link. `drive_key.go` sets them, and the repository
leaves it out:

```go
package main

func init() {
	driveClientID, driveClientSecret = "….apps.googleusercontent.com", "…"
	driveWebClientID, driveWebClientSecret = "….apps.googleusercontent.com", "…"
}
```

## License

MIT. The themes are [kero](https://github.com/egoist/kero)'s, under its MIT
license.
