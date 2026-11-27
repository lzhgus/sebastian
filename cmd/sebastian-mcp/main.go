// Sebastian-mcp gives an agent the tools over the to-dos, as an MCP server on
// its standard input and output:
//
//	claude mcp add sebastian -- sebastian-mcp -dir ~/Sebastian
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"io"
	"log"
	"os"

	"github.com/lzhgus/sebastian/core"
	"github.com/lzhgus/sebastian/tools"
)

func main() {
	dir := flag.String("dir", core.DefaultDir(), "the folder of the to-dos")
	flag.Parse()
	log.SetPrefix("sebastian-mcp: ") // the log goes to standard error: the output is the protocol's
	if err := serve(os.Stdin, os.Stdout, core.Store{Dir: *dir}); err != nil {
		log.Fatal(err)
	}
}

type request struct {
	ID     json.RawMessage `json:"id"` // absent in a notification, which gets no answer
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// serve answers the requests in r until it ends: JSON-RPC messages, one a line.
//
// ponytail: this is the part of MCP that serving tools takes (initialize,
// ping, tools/list, tools/call), by hand rather than with the SDK. Take the
// SDK when the server needs resources, prompts or the HTTP transport.
func serve(r io.Reader, w io.Writer, store core.Store) error {
	in, out := json.NewDecoder(r), json.NewEncoder(w)
	for {
		var req request
		if err := in.Decode(&req); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			// What follows a line that isn't JSON can't be told apart from it.
			out.Encode(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{-32700, "parse error: " + err.Error()}})
			return err
		}
		if req.ID == nil {
			continue
		}
		res := response{JSONRPC: "2.0", ID: req.ID}
		res.Result, res.Error = handle(req, store)
		if err := out.Encode(res); err != nil {
			return err
		}
	}
}

func handle(req request, store core.Store) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		json.Unmarshal(req.Params, &p)
		if p.ProtocolVersion == "" {
			p.ProtocolVersion = "2025-06-18"
		}
		return map[string]any{
			// The client's version: tools are the same in every one so far.
			"protocolVersion": p.ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "sebastian", "version": "0.1.0"},
			"instructions":    "The user's to-dos and projects. Start with list: it prints today's date and the ids the other tools take. To sort the inbox out, list it and the projects, propose where each to-do goes, and update them once the user agrees.",
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		type tool struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			InputSchema json.RawMessage `json:"inputSchema"`
		}
		list := []tool{}
		for _, t := range tools.All() {
			list = append(list, tool{t.Name, t.Description, t.Schema})
		}
		return map[string]any{"tools": list}, nil
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcError{-32602, err.Error()}
		}
		for _, t := range tools.All() {
			if t.Name != p.Name {
				continue
			}
			// A tool's failure is a result the model reads, not the protocol's error.
			text, err := t.Call(store, p.Arguments)
			if err != nil {
				text = err.Error()
			}
			return map[string]any{
				"content": []map[string]any{{"type": "text", "text": text}},
				"isError": err != nil,
			}, nil
		}
		return nil, &rpcError{-32602, "unknown tool: " + p.Name}
	}
	return nil, &rpcError{-32601, "method not found: " + req.Method}
}
