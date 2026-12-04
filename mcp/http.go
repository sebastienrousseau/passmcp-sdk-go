// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"satellion.com/passmcp-sdk-go/oauth"
)

// MCP Streamable HTTP routing and session headers.
const (
	HeaderProtocolVersion = "MCP-Protocol-Version"
	HeaderMethod          = "MCP-Method"
	HeaderName            = "Mcp-Name"
	HeaderSessionID       = "Mcp-Session-Id"
)

// HTTPError describes a non-2xx Streamable HTTP transport failure.
type HTTPError struct {
	StatusCode      int
	WWWAuthenticate string
}

// Error formats the HTTP status code.
func (e *HTTPError) Error() string {
	return fmt.Sprintf("mcp: unexpected HTTP status %d", e.StatusCode)
}

// ServeHTTP implements Streamable HTTP for MCP: Origin allowlist, optional
// RFC 9728 Bearer authentication, POST-only method guard, mirrored routing
// header validation (-32020), optional Mcp-Session-Id lifecycle, 202 Accepted
// for notifications, and 404 Not Found for -32601 on stateless 2026-07-28.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !s.originGuard.Allowed(r.Header.Get("Origin")) {
		http.Error(w, "forbidden origin", http.StatusForbidden)
		return
	}
	if !s.authorizeHTTP(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBodyBytes))
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	s.servePOSTBody(w, r, body)
}

func (s *Server) authorizeHTTP(w http.ResponseWriter, r *http.Request) bool {
	s.mu.RLock()
	authFn := s.bearerAuth
	resMeta := s.resourceMetadataURL
	s.mu.RUnlock()
	if authFn == nil {
		return true
	}
	token, ok := extractBearerToken(r.Header.Get("Authorization"))
	if ok && authFn(token) {
		return true
	}
	challenge := oauth.BearerChallenge{ResourceMetadata: resMeta}
	w.Header().Set("WWW-Authenticate", challenge.HeaderValue())
	http.Error(w, "unauthorized", http.StatusUnauthorized)
	return false
}

func extractBearerToken(header string) (string, bool) {
	trimmed := strings.TrimSpace(header)
	if len(trimmed) <= 7 || !strings.EqualFold(trimmed[:7], "Bearer ") {
		return "", false
	}
	tok := strings.TrimSpace(trimmed[7:])
	return tok, tok != ""
}

func (s *Server) servePOSTBody(w http.ResponseWriter, r *http.Request, body []byte) {
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSONRPCError(w, http.StatusBadRequest, json.RawMessage("null"), CodeParseError, "Parse error")
		return
	}
	if !s.validateHTTPHeaders(w, r, req) {
		return
	}
	if !s.validateRequestMeta(w, r, req) {
		return
	}
	if !s.enforceHTTPSession(w, r, req) {
		return
	}
	resp, err := s.handleJSON(r.Context(), body, true)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if len(resp) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	status := s.httpStatusForResponse(resp)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(resp)
}

func (s *Server) validateHTTPHeaders(w http.ResponseWriter, r *http.Request, req rpcRequest) bool {
	hdrVer := strings.TrimSpace(r.Header.Get(HeaderProtocolVersion))
	if hdrVer != "" && !isSupportedRevision(hdrVer) {
		writeJSONRPCError(w, http.StatusBadRequest, normalizeID(req.ID), CodeUnsupportedProtocolVersion, "unsupported MCP-Protocol-Version")
		return false
	}
	if msg := s.versionHeaderProblem(hdrVer, req); msg != "" {
		writeJSONRPCError(w, http.StatusBadRequest, normalizeID(req.ID), CodeHeaderMismatch, msg)
		return false
	}
	hdrMethod := strings.TrimSpace(r.Header.Get(HeaderMethod))
	if hdrMethod != "" && hdrMethod != req.Method {
		writeJSONRPCError(w, http.StatusBadRequest, normalizeID(req.ID), CodeHeaderMismatch, "HeaderMismatch: MCP-Method disagrees with JSON-RPC method")
		return false
	}
	if mcpNameMismatch(r.Header.Get(HeaderName), req) {
		writeJSONRPCError(w, http.StatusBadRequest, normalizeID(req.ID), CodeHeaderMismatch, "HeaderMismatch: Mcp-Name disagrees with the request target")
		return false
	}
	return true
}

// versionHeaderProblem returns why a 2026-07-28 server rejects a POST's
// MCP-Protocol-Version header, or "". Every POST but the initialize that
// opens a handshake-era client carries the header, and it names the same
// revision as the body's _meta. This server serves no client older than
// 2025-06-18, so a missing header is not read as 2025-03-26.
func (s *Server) versionHeaderProblem(hdrVer string, req rpcRequest) string {
	if s.Revision() != Revision20260728 || req.Method == "initialize" {
		return ""
	}
	if hdrVer == "" {
		return "HeaderMismatch: MCP-Protocol-Version is required"
	}
	if metaVer := metaProtocolVersion(req.Params); metaVer != "" && metaVer != hdrVer {
		return "HeaderMismatch: MCP-Protocol-Version disagrees with _meta protocolVersion"
	}
	return ""
}

// validateRequestMeta answers HTTP 400 with -32602 for a 2026-07-28 request
// whose params._meta lacks the protocol version or client capabilities. A
// request whose header names a handshake revision is that era's traffic.
func (s *Server) validateRequestMeta(w http.ResponseWriter, r *http.Request, req rpcRequest) bool {
	if len(req.ID) == 0 {
		return true
	}
	hdrVer := strings.TrimSpace(r.Header.Get(HeaderProtocolVersion))
	legacy := hdrVer != "" && hdrVer != Revision20260728
	if rpcErr := s.requestMetaError(req.Method, req.Params, legacy); rpcErr != nil {
		writeJSONRPCError(w, http.StatusBadRequest, req.ID, rpcErr.Code, rpcErr.Message)
		return false
	}
	return true
}

func isSupportedRevision(rev string) bool {
	return rev == Revision20260728 || rev == Revision20251125 || rev == Revision20250618
}

func (s *Server) enforceHTTPSession(w http.ResponseWriter, r *http.Request, req rpcRequest) bool {
	s.mu.RLock()
	enabled := s.sessionsEnabled
	s.mu.RUnlock()
	if !enabled || s.isStatelessRequest(req) {
		return true
	}
	if req.Method == "initialize" && len(req.ID) > 0 {
		w.Header().Set(HeaderSessionID, s.issueSessionID())
		return true
	}
	sid := strings.TrimSpace(r.Header.Get(HeaderSessionID))
	if !s.hasSession(sid) {
		http.Error(w, "unknown or missing Mcp-Session-Id", http.StatusNotFound)
		return false
	}
	return true
}

// isStatelessRequest reports whether req is a 2026-07-28 request, which
// carries its own context in _meta and has no session to belong to.
func (s *Server) isStatelessRequest(req rpcRequest) bool {
	hasVersion, _ := requestMetaKeys(req.Params)
	return hasVersion && s.Revision() == Revision20260728
}

func (s *Server) httpStatusForResponse(resp []byte) int {
	if s.Revision() != Revision20260728 {
		return http.StatusOK
	}
	var env struct {
		Error *RPCError `json:"error"`
	}
	if json.Unmarshal(resp, &env) == nil && env.Error != nil && env.Error.Code == CodeMethodNotFound {
		return http.StatusNotFound
	}
	return http.StatusOK
}

func writeJSONRPCError(w http.ResponseWriter, status int, id json.RawMessage, code int, msg string) {
	payload, _ := marshalError(id, code, msg, nil)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(payload)
}

// HTTPTransportOption configures a client HTTPTransport.
type HTTPTransportOption func(*HTTPTransport)

// WithBearerToken attaches an Authorization: Bearer header to outgoing HTTP requests.
func WithBearerToken(token string) HTTPTransportOption {
	return func(t *HTTPTransport) {
		t.bearerToken = strings.TrimSpace(token)
	}
}

// WithSessionID seeds the initial Mcp-Session-Id header sent on HTTP requests.
func WithSessionID(sessionID string) HTTPTransportOption {
	return func(t *HTTPTransport) {
		t.sessionID = strings.TrimSpace(sessionID)
	}
}

// WithStatelessHeaders mirrors MCP-Protocol-Version and MCP-Method onto every
// outgoing HTTP request per the 2026-07-28 HTTP binding.
func WithStatelessHeaders(revision string) HTTPTransportOption {
	return func(t *HTTPTransport) {
		t.statelessRevision = strings.TrimSpace(revision)
	}
}

// HTTPTransport implements Dispatcher over Streamable HTTP POST.
type HTTPTransport struct {
	endpoint          string
	client            *http.Client
	bearerToken       string
	statelessRevision string

	mu        sync.RWMutex
	sessionID string
	// negotiated is the handshake revision an initialize response named;
	// every later request carries it in MCP-Protocol-Version.
	negotiated string
}

// NewHTTPTransport constructs a Streamable HTTP client transport.
func NewHTTPTransport(endpoint string, roundTripper http.RoundTripper, opts ...HTTPTransportOption) *HTTPTransport {
	t := &HTTPTransport{
		endpoint: endpoint,
		client:   &http.Client{Transport: roundTripper},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(t)
		}
	}
	return t
}

// SessionID returns the most recent Mcp-Session-Id observed or configured.
func (t *HTTPTransport) SessionID() string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.sessionID
}

// HandleJSON sends a single JSON-RPC 2.0 request or notification over HTTP POST.
func (t *HTTPTransport) HandleJSON(ctx context.Context, raw []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	t.applyRequestHeaders(req, raw)
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if sid := strings.TrimSpace(resp.Header.Get(HeaderSessionID)); sid != "" {
		t.mu.Lock()
		t.sessionID = sid
		t.mu.Unlock()
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRequestBodyBytes))
	if err != nil {
		return nil, err
	}
	out, err := decodeHTTPResponse(resp, body)
	if err == nil {
		t.recordNegotiated(raw, out)
	}
	return out, err
}

// recordNegotiated keeps the protocol version an initialize response names.
func (t *HTTPTransport) recordNegotiated(raw, resp []byte) {
	var peek rpcRequest
	if json.Unmarshal(raw, &peek) != nil || peek.Method != "initialize" {
		return
	}
	var env struct {
		Result struct {
			ProtocolVersion string `json:"protocolVersion"`
		} `json:"result"`
	}
	if json.Unmarshal(resp, &env) == nil && env.Result.ProtocolVersion != "" {
		t.mu.Lock()
		t.negotiated = env.Result.ProtocolVersion
		t.mu.Unlock()
	}
}

// protocolVersionFor returns the MCP-Protocol-Version for an outgoing
// message and whether it travels on the 2026-07-28 binding, which also
// mirrors MCP-Method and Mcp-Name: the configured stateless revision, else
// the revision the body's _meta names, else the negotiated one.
func (t *HTTPTransport) protocolVersionFor(raw []byte) (string, bool) {
	if t.statelessRevision != "" {
		return t.statelessRevision, true
	}
	var peek rpcRequest
	if json.Unmarshal(raw, &peek) == nil {
		if v := metaProtocolVersion(peek.Params); v != "" {
			return v, true
		}
	}
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.negotiated, false
}

func (t *HTTPTransport) applyRequestHeaders(req *http.Request, raw []byte) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if t.bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+t.bearerToken)
	}
	if sid := t.SessionID(); sid != "" {
		req.Header.Set(HeaderSessionID, sid)
	}
	version, stateless := t.protocolVersionFor(raw)
	if version != "" {
		req.Header.Set(HeaderProtocolVersion, version)
	}
	if stateless {
		setRoutingHeaders(req.Header, raw)
	}
}

// setRoutingHeaders mirrors the body's method into MCP-Method and, for a
// method with a named target, the name or URI into Mcp-Name.
func setRoutingHeaders(h http.Header, raw []byte) {
	var peek rpcRequest
	if json.Unmarshal(raw, &peek) != nil || peek.Method == "" {
		return
	}
	h.Set(HeaderMethod, peek.Method)
	if name, ok := routingName(peek.Method, peek.Params); ok {
		h.Set(HeaderName, encodeHeaderValue(name))
	}
}

func decodeHTTPResponse(resp *http.Response, body []byte) ([]byte, error) {
	if resp.StatusCode == http.StatusAccepted {
		return nil, nil
	}
	if resp.StatusCode == http.StatusOK {
		return body, nil
	}
	if (resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusNotFound) &&
		strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") && len(body) > 0 {
		return body, nil
	}
	return nil, &HTTPError{
		StatusCode:      resp.StatusCode,
		WWWAuthenticate: resp.Header.Get("WWW-Authenticate"),
	}
}
