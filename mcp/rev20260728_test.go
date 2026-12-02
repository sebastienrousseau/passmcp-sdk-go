// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastian.rousseau@gmail.com>
// SPDX-License-Identifier: Apache-2.0

package mcp_test

import (
	"context"
	"encoding/json"
	"testing"

	"satellion.com/passmcp-sdk-go/mcp"
)

const statelessMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28",` +
	`"io.modelcontextprotocol/clientCapabilities":{}}`

func newRev20260728Server() *mcp.Server {
	srv := buildStrictTypedServer()
	srv.RegisterResource(mcp.Resource{URI: "doc://readme", Name: "readme"},
		func(_ context.Context, uri string) (mcp.ResourceContents, error) {
			return mcp.ResourceContents{URI: uri, Text: "hello"}, nil
		})
	return srv
}

// statelessCall sends one 2026-07-28 request carrying the required _meta
// and returns the decoded result object.
func statelessCall(t *testing.T, srv *mcp.Server, method, params string) map[string]json.RawMessage {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"` + method + `","params":{` + params
	if params != "" {
		body += ","
	}
	body += statelessMeta + `}}`
	raw, err := srv.HandleJSON(context.Background(), []byte(body))
	if err != nil {
		t.Fatalf("%s: HandleJSON: %v", method, err)
	}
	var env struct {
		Result map[string]json.RawMessage `json:"result"`
		Error  *mcp.RPCError              `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err != nil || env.Error != nil || env.Result == nil {
		t.Fatalf("%s: response %s (err=%v)", method, raw, err)
	}
	return env.Result
}

var rev20260728Calls = []struct{ method, params string }{
	{"server/discover", ""},
	{"tools/list", ""},
	{"tools/call", `"name":"inspect","arguments":{"endpoint":"e","retries":1}`},
	{"resources/list", ""},
	{"resources/templates/list", ""},
	{"resources/read", `"uri":"doc://readme"`},
	{"prompts/list", ""},
	{"prompts/get", `"name":"audit","arguments":{"server_name":"s"}`},
}

func TestRev20260728EveryResultCarriesResultTypeComplete(t *testing.T) {
	srv := newRev20260728Server()
	for _, c := range rev20260728Calls {
		res := statelessCall(t, srv, c.method, c.params)
		if got := string(res["resultType"]); got != `"complete"` {
			t.Errorf("%s: resultType = %s, want \"complete\"", c.method, got)
		}
	}
}

func TestRev20260728EveryResultCarriesServerInfoMeta(t *testing.T) {
	srv := newRev20260728Server()
	for _, c := range rev20260728Calls {
		res := statelessCall(t, srv, c.method, c.params)
		var meta map[string]json.RawMessage
		_ = json.Unmarshal(res["_meta"], &meta)
		var info mcp.ServerInfo
		if err := json.Unmarshal(meta[mcp.MetaServerInfo], &info); err != nil || info.Name != "typed-srv" {
			t.Errorf("%s: _meta[%s] = %s", c.method, mcp.MetaServerInfo, meta[mcp.MetaServerInfo])
		}
	}
}

// recordingDispatcher forwards to a server and keeps every request body.
type recordingDispatcher struct {
	next     mcp.Dispatcher
	requests []map[string]json.RawMessage
}

func (r *recordingDispatcher) HandleJSON(ctx context.Context, raw []byte) ([]byte, error) {
	var req map[string]json.RawMessage
	_ = json.Unmarshal(raw, &req)
	r.requests = append(r.requests, req)
	return r.next.HandleJSON(ctx, raw)
}

func requestMeta(req map[string]json.RawMessage) map[string]json.RawMessage {
	var params struct {
		Meta map[string]json.RawMessage `json:"_meta"`
	}
	_ = json.Unmarshal(req["params"], &params)
	return params.Meta
}

func TestRev20260728ClientSendsRequiredMeta(t *testing.T) {
	rec := &recordingDispatcher{next: newRev20260728Server()}
	cli := mcp.NewClient(rec)
	ctx := context.Background()
	if _, err := cli.Discover(ctx); err != nil {
		t.Fatalf("Discover: %v", err)
	}
	if _, err := cli.CallTool(ctx, "inspect", map[string]any{"endpoint": "e", "retries": 1}); err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if _, err := cli.ReadResource(ctx, "doc://readme"); err != nil {
		t.Fatalf("ReadResource: %v", err)
	}
	for _, req := range rec.requests {
		meta := requestMeta(req)
		if string(meta["io.modelcontextprotocol/protocolVersion"]) != `"2026-07-28"` ||
			meta["io.modelcontextprotocol/clientCapabilities"] == nil ||
			meta["io.modelcontextprotocol/clientInfo"] == nil {
			t.Errorf("%s: params._meta = %v", req["method"], meta)
		}
	}

	legacy := &recordingDispatcher{next: mcp.NewServer(mcp.ServerInfo{Name: "l", Version: "1"},
		mcp.WithRevision(mcp.Revision20251125))}
	if _, err := mcp.NewClient(legacy, mcp.WithClientRevision(mcp.Revision20251125)).Connect(ctx); err != nil {
		t.Fatalf("legacy Connect: %v", err)
	}
	if meta := requestMeta(legacy.requests[0]); meta != nil {
		t.Errorf("handshake initialize carries _meta %v", meta)
	}
}
