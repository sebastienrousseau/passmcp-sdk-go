// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
// SPDX-License-Identifier: Apache-2.0

package mcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"satellion.com/passmcp-sdk-go/mcp"
)

const bareToolsList = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

// A dual-era server selects legacy semantics only when the client opens
// with initialize (2026-07-28 versioning, Backward Compatibility). Before
// that, a request without _meta is a malformed 2026-07-28 request.
func TestDualEraStdioBareRequestNeedsInitialize(t *testing.T) {
	srv := newRev20260728Server()
	if got := rpcErrorCode(t, srv, bareToolsList); got != mcp.CodeInvalidParams {
		t.Fatalf("bare tools/list before initialize: code %d, want %d", got, mcp.CodeInvalidParams)
	}
	init := `{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-11-25",` +
		`"capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`
	if got := rpcErrorCode(t, srv, init); got != 0 {
		t.Fatalf("initialize: code %d", got)
	}
	if got := rpcErrorCode(t, srv, bareToolsList); got != 0 {
		t.Fatalf("bare tools/list after initialize: code %d, want none", got)
	}
}

// A dual-era server answers initialize with a handshake revision, never
// with 2026-07-28, which has no handshake.
func TestDualEraInitializeNegotiatesHandshakeRevision(t *testing.T) {
	srv := newRev20260728Server()
	for requested, want := range map[string]string{
		mcp.Revision20251125: mcp.Revision20251125,
		mcp.Revision20250618: mcp.Revision20250618,
		mcp.Revision20260728: mcp.Revision20251125,
		"1999-01-01":         mcp.Revision20251125,
	} {
		body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` + requested +
			`","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`
		raw, err := srv.HandleJSON(context.Background(), []byte(body))
		if err != nil {
			t.Fatal(err)
		}
		var env struct {
			Result mcp.InitializeResult `json:"result"`
		}
		if err := json.Unmarshal(raw, &env); err != nil || env.Result.ProtocolVersion != want {
			t.Errorf("requested %s: negotiated %q, want %q (%s)", requested, env.Result.ProtocolVersion, want, raw)
		}
	}
}

func TestDualEraHTTPHeaderRules(t *testing.T) {
	srv := newRev20260728Server()
	stateless := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{` + statelessMeta + `}}`
	// A POST without MCP-Protocol-Version is a header validation failure.
	assertRawHTTPStatusAndCode(t, srv, "", bareToolsList, nil, http.StatusBadRequest, mcp.CodeHeaderMismatch)
	assertRawHTTPStatusAndCode(t, srv, "", stateless, nil, http.StatusBadRequest, mcp.CodeHeaderMismatch)
	// The header must match the protocol version in _meta.
	assertRawHTTPStatusAndCode(t, srv, "", stateless,
		map[string]string{mcp.HeaderProtocolVersion: mcp.Revision20251125},
		http.StatusBadRequest, mcp.CodeHeaderMismatch)
	// initialize opens the legacy era and carries no header.
	assertRawHTTPStatus(t, srv, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25",`+
		`"capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`, nil, http.StatusOK)
	// A legacy request names its negotiated revision in the header.
	assertRawHTTPStatus(t, srv, bareToolsList,
		map[string]string{mcp.HeaderProtocolVersion: mcp.Revision20251125}, http.StatusOK)
	assertRawHTTPStatus(t, srv, stateless,
		map[string]string{mcp.HeaderProtocolVersion: mcp.Revision20260728, mcp.HeaderMethod: "tools/list"}, http.StatusOK)
}

// The client sends the headers the server now requires without being told
// to: the revision in _meta on 2026-07-28, the negotiated one after
// initialize.
func TestDualEraHTTPClientsSendProtocolVersion(t *testing.T) {
	srv := newRev20260728Server()
	rt := handlerRoundTripper{handler: srv}
	ctx := context.Background()

	modern := mcp.NewClient(mcp.NewHTTPTransport("https://mcp.example.com/mcp", rt))
	if _, err := modern.ListTools(ctx); err != nil {
		t.Fatalf("2026-07-28 ListTools: %v", err)
	}
	legacy := mcp.NewClient(mcp.NewHTTPTransport("https://mcp.example.com/mcp", rt),
		mcp.WithClientRevision(mcp.Revision20251125))
	if _, err := legacy.Connect(ctx); err != nil {
		t.Fatalf("legacy Connect: %v", err)
	}
	if _, err := legacy.ListTools(ctx); err != nil {
		t.Fatalf("legacy ListTools: %v", err)
	}
}
