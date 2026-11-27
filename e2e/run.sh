#!/bin/sh
# Builds the app for tests and drives it through e2e/suite.js: every list,
# the editor's fields and popovers, the keys, Find, Sebastian, Settings, the
# trash and undo. It runs in a home folder of its own, so the user's to-dos,
# settings and key are never touched, and prints a PASS or FAIL a check.
#
#	sh e2e/run.sh
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
sock="$tmp/app.sock"
SEBASTIAN_E2E=1 GOFLAGS=-tags=e2e bunx mygo build -debug -skip-dmg -o "$tmp/build" >/dev/null 2>&1
go build -o "$tmp/drive" github.com/egoist/mygo/plugins/automation/cmd/mygo-automation
mkdir -p "$tmp/home/Sebastian"
HOME="$tmp/home" MYGO_AUTOMATION="$sock" "$tmp/build/darwin-arm64/Sebastian.app/Contents/MacOS/Sebastian" >"$tmp/app.log" 2>&1 &
app=$!
trap 'kill $app 2>/dev/null; rm -rf "$tmp"' EXIT
sleep 4
export MYGO_AUTOMATION="$sock"
"$tmp/drive" open --socket "$sock" >/dev/null
"$tmp/drive" eval '(()=>{localStorage.clear(); localStorage.setItem("list","inbox"); location.reload(); return 1})()' >/dev/null
sleep 2
# The suite runs longer than one call waits: it is started, and its result read when done.
{ printf 'globalThis.__suite = "running"; '; sed '$d' e2e/suite.js; printf '})().then((r) => (globalThis.__suite = r)); 1\n'; } >"$tmp/run.js"
"$tmp/drive" eval - <"$tmp/run.js" >/dev/null
while :; do
	sleep 5
	result=$("$tmp/drive" eval '(()=>globalThis.__suite)()')
	[ "$result" != running ] && break
done
echo "$result" | grep -E '^(PASS|FAIL|ERROR)'
! echo "$result" | grep -qE '^(FAIL|ERROR)'
