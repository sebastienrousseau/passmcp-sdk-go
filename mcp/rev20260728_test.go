// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
// SPDX-License-Identifier: Apache-2.0

package mcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func rpcErrorCode(t *testing.T, srv *mcp.Server, body string) int {
	t.Helper()
	raw, err := srv.HandleJSON(context.Background(), []byte(body))
	if err != nil {
		t.Fatalf("HandleJSON: %v", err)
	}
	var env struct {
		Error *mcp.RPCError `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	if env.Error == nil {
		return 0
	}
	return env.Error.Code
}

func TestRev20260728RequestMissingMetaIsRejected(t *testing.T) {
	srv := newRev20260728Server()
	cases := []struct {
		name, body string
		want       int
	}{
		{"no clientCapabilities", `{"jsonrpc":"2.0","id":1,"method":"tools/list",` +
			`"params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`, mcp.CodeInvalidParams},
		{"no protocolVersion", `{"jsonrpc":"2.0","id":1,"method":"tools/list",` +
			`"params":{"_meta":{"io.modelcontextprotocol/clientCapabilities":{}}}}`, mcp.CodeInvalidParams},
		{"discover without _meta", `{"jsonrpc":"2.0","id":1,"method":"server/discover"}`, mcp.CodeInvalidParams},
		{"bare request before initialize", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`, mcp.CodeInvalidParams},
		{"handshake ping", `{"jsonrpc":"2.0","id":1,"method":"ping"}`, 0},
		{"complete _meta", `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + statelessMeta + `}}`, 0},
	}
	for _, c := range cases {
		if got := rpcErrorCode(t, srv, c.body); got != c.want {
			t.Errorf("%s: error code %d, want %d", c.name, got, c.want)
		}
	}
	legacy := mcp.NewServer(mcp.ServerInfo{Name: "l", Version: "1"}, mcp.WithRevision(mcp.Revision20251125))
	legacy.RegisterTool(mcp.Tool{Name: "t", ReadOnly: true}, nil)
	if got := rpcErrorCode(t, legacy, cases[0].body); got != 0 {
		t.Errorf("2025-11-25 server: error code %d, want none", got)
	}
}

func TestRev20260728HTTPMissingMetaIs400(t *testing.T) {
	srv := newRev20260728Server()
	assertRawHTTPStatusAndCode(t, srv, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list",`+
		`"params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`,
		map[string]string{mcp.HeaderProtocolVersion: mcp.Revision20260728},
		http.StatusBadRequest, mcp.CodeInvalidParams)
	assertRawHTTPStatusAndCode(t, srv, "", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		map[string]string{mcp.HeaderProtocolVersion: mcp.Revision20260728},
		http.StatusBadRequest, mcp.CodeInvalidParams)
}

func TestRev20260728CacheHintsOnEveryListAndRead(t *testing.T) {
	srv := newRev20260728Server()
	for _, c := range rev20260728Calls {
		if c.method == "tools/call" || c.method == "prompts/get" {
			continue
		}
		res := statelessCall(t, srv, c.method, c.params)
		if string(res["ttlMs"]) != "300000" || string(res["cacheScope"]) != `"public"` {
			t.Errorf("%s: ttlMs=%s cacheScope=%s, want 300000 \"public\"", c.method, res["ttlMs"], res["cacheScope"])
		}
	}
}

func TestRev20260728HTTPMcpNameMustMatchBody(t *testing.T) {
	srv := newRev20260728Server()
	call := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"inspect",` +
		`"arguments":{"endpoint":"e","retries":1},` + statelessMeta + `}}`
	read := `{"jsonrpc":"2.0","id":1,"method":"resources/read","params":{"uri":"doc://readme",` + statelessMeta + `}}`
	hdr := func(method, name string) map[string]string {
		return map[string]string{
			mcp.HeaderProtocolVersion: mcp.Revision20260728,
			mcp.HeaderMethod:          method,
			mcp.HeaderName:            name,
		}
	}
	assertRawHTTPStatusAndCode(t, srv, "", call, hdr("tools/call", "other"), http.StatusBadRequest, mcp.CodeHeaderMismatch)
	assertRawHTTPStatusAndCode(t, srv, "", read, hdr("resources/read", "doc://other"), http.StatusBadRequest, mcp.CodeHeaderMismatch)
	assertRawHTTPStatusAndCode(t, srv, "", call, hdr("tools/call", "=?base64?!!?="), http.StatusBadRequest, mcp.CodeHeaderMismatch)
	list := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + statelessMeta + `}}`
	assertRawHTTPStatusAndCode(t, srv, "", list, hdr("tools/list", "inspect"), http.StatusBadRequest, mcp.CodeHeaderMismatch)
	assertRawHTTPStatus(t, srv, call, hdr("tools/call", "inspect"), http.StatusOK)
	assertRawHTTPStatus(t, srv, read, hdr("resources/read", "=?base64?ZG9jOi8vcmVhZG1l?="), http.StatusOK)
}

func assertRawHTTPStatus(t *testing.T, h http.Handler, body string, headers map[string]string, want int) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "https://mcp.example.com/mcp", strings.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, want, rec.Body.String())
	}
}

func TestRev20260728HTTPClientMirrorsMcpName(t *testing.T) {
	srv := newRev20260728Server()
	var names []string
	rt := handlerRoundTripper{handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(mcp.HeaderMethod) == "tools/call" || r.Header.Get(mcp.HeaderMethod) == "resources/read" {
			names = append(names, r.Header.Get(mcp.HeaderName))
		}
		srv.ServeHTTP(w, r)
	})}
	tr := mcp.NewHTTPTransport("https://mcp.example.com/mcp", rt, mcp.WithStatelessHeaders(mcp.Revision20260728))
	cli := mcp.NewClient(tr)
	ctx := context.Background()
	if _, err := cli.CallTool(ctx, "inspect", map[string]any{"endpoint": "e", "retries": 1}); err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if _, err := cli.ReadResource(ctx, "doc://réadme"); err == nil {
		t.Fatal("expected unknown resource error")
	}
	want := []string{"inspect", "=?base64?ZG9jOi8vcsOpYWRtZQ==?="}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("Mcp-Name headers = %q, want %q", names, want)
	}
}

func TestRev20260728StatelessRequestsBypassSessions(t *testing.T) {
	srv := newRev20260728Server()
	mcp.WithSessions(true)(srv)
	list := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + statelessMeta + `}}`
	req := httptest.NewRequest(http.MethodPost, "https://mcp.example.com/mcp", strings.NewReader(list))
	req.Header.Set(mcp.HeaderProtocolVersion, mcp.Revision20260728)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get(mcp.HeaderSessionID) != "" {
		t.Fatalf("stateless tools/list: status %d, Mcp-Session-Id %q, body %s",
			rec.Code, rec.Header().Get(mcp.HeaderSessionID), rec.Body.String())
	}
	assertRawHTTPStatus(t, srv, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		map[string]string{mcp.HeaderProtocolVersion: mcp.Revision20251125}, http.StatusNotFound)
}
