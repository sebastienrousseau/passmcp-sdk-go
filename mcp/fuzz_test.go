// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastian.rousseau@gmail.com>
// SPDX-License-Identifier: Apache-2.0

package mcp_test

import (
	"context"
	"encoding/json"
	"testing"

	"satellion.com/passmcp-sdk-go/mcp"
)

// FuzzHandleJSON feeds arbitrary bytes to the JSON-RPC entry point every
// transport shares. Whatever arrives, the server must not panic, and any
// reply it writes must be one JSON-RPC 2.0 object.
func FuzzHandleJSON(f *testing.F) {
	for _, seed := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"f","version":"0"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{"text":"x"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"resources/read","params":{"uri":"file:///missing"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"1.0","id":"a","method":""}`,
		`[]`,
		`{`,
	} {
		f.Add([]byte(seed))
	}
	srv := mcp.NewServer(mcp.ServerInfo{Name: "fuzz", Version: "0.0.0"})
	srv.RegisterTool(mcp.Tool{
		Name:        "echo",
		InputSchema: map[string]any{"type": "object"},
	}, func(_ context.Context, args map[string]any) (mcp.CallToolResult, error) {
		text, _ := args["text"].(string)
		return mcp.TextResult(text), nil
	})
	f.Fuzz(func(t *testing.T, raw []byte) {
		out, err := srv.HandleJSON(context.Background(), raw)
		if err != nil || out == nil {
			return
		}
		var reply struct {
			JSONRPC string `json:"jsonrpc"`
		}
		if jerr := json.Unmarshal(out, &reply); jerr != nil {
			t.Fatalf("reply is not JSON: %v: %q", jerr, out)
		}
		if reply.JSONRPC != "2.0" {
			t.Fatalf("reply jsonrpc = %q, want 2.0: %q", reply.JSONRPC, out)
		}
	})
}
