package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lzhgus/sebastian/core"
)

func TestServe(t *testing.T) {
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":"a","method":"tools/call","params":{"name":"add","arguments":{"title":"Buy milk"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"list","arguments":{"view":"inbox"}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"update","arguments":{"id":"nope"}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"nope"}}`,
		`{"jsonrpc":"2.0","id":7,"method":"resources/list"}`,
		`{"jsonrpc":"2.0","id":8,"method":"ping"}`,
	}, "\n")
	var out bytes.Buffer
	if err := serve(strings.NewReader(in), &out, core.Store{Dir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	// One answer a request, in order, and none for the notification.
	want := []string{
		`"id":1,"result":{"capabilities":{"tools":{}},"instructions":`,
		`"id":2,"result":{"tools":[{"name":"list",`,
		`"id":"a","result":{"content":[{"text":"added todo buy-milk (when=inbox)","type":"text"}],"isError":false}`,
		`buy-milk | Buy milk | when=inbox`,
		`"isError":true`,
		`"id":6,"error":{"code":-32602,"message":"unknown tool: nope"}`,
		`"id":7,"error":{"code":-32601,`,
		`"id":8,"result":{}`,
	}
	if len(lines) != len(want) {
		t.Fatalf("%d answers, want %d:\n%s", len(lines), len(want), out.String())
	}
	for i, line := range lines {
		if !json.Valid([]byte(line)) || !strings.Contains(line, `"jsonrpc":"2.0"`) || !strings.Contains(line, want[i]) {
			t.Errorf("answer %d = %s\nwant it to contain %s", i, line, want[i])
		}
	}
	if !strings.Contains(lines[0], `"protocolVersion":"2025-06-18"`) {
		t.Errorf("initialize = %s", lines[0])
	}
}
