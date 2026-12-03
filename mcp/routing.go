// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// routingFields names, for each method whose target the 2026-07-28 HTTP
// binding mirrors into Mcp-Name, the params field that holds it.
var routingFields = map[string]string{
	"tools/call":     "name",
	"prompts/get":    "name",
	"resources/read": "uri",
}

// routingName returns the tool or prompt name, or the resource URI, that
// Mcp-Name mirrors for method, and false when method has none or params
// does not carry it as a string.
func routingName(method string, params json.RawMessage) (string, bool) {
	field, ok := routingFields[method]
	if !ok {
		return "", false
	}
	var p map[string]json.RawMessage
	if json.Unmarshal(params, &p) != nil {
		return "", false
	}
	var name string
	if json.Unmarshal(p[field], &name) != nil {
		return "", false
	}
	return name, true
}

// The 2026-07-28 Base64 sentinel form for header values that are not plain
// visible ASCII: "=?base64?" + standard Base64 + "?=".
const (
	b64Open  = "=?base64?"
	b64Close = "?="
)

func isSentinel(v string) bool {
	return len(v) >= len(b64Open)+len(b64Close) && strings.HasPrefix(v, b64Open) && strings.HasSuffix(v, b64Close)
}

// plainHeaderValue reports whether v can travel verbatim in an HTTP field:
// visible ASCII, space or tab inside (RFC 9110), no surrounding whitespace,
// and not itself shaped like the sentinel form.
func plainHeaderValue(v string) bool {
	if isSentinel(v) || strings.TrimLeft(v, " \t") != v || strings.TrimRight(v, " \t") != v {
		return false
	}
	return strings.IndexFunc(v, func(r rune) bool {
		return r != '\t' && (r < 0x20 || r > 0x7e)
	}) < 0
}

// encodeHeaderValue renders v for Mcp-Name, using the sentinel form when v
// cannot be carried verbatim.
func encodeHeaderValue(v string) string {
	if plainHeaderValue(v) {
		return v
	}
	return b64Open + base64.StdEncoding.EncodeToString([]byte(v)) + b64Close
}

// decodeHeaderValue reverses encodeHeaderValue. ok is false for a value in
// the sentinel form whose body is not valid Base64.
func decodeHeaderValue(v string) (string, bool) {
	if !isSentinel(v) {
		return v, true
	}
	raw, err := base64.StdEncoding.DecodeString(v[len(b64Open) : len(v)-len(b64Close)])
	if err != nil {
		return "", false
	}
	return string(raw), true
}

// mcpNameMismatch reports whether a non-empty Mcp-Name header disagrees with
// the target the request body names.
func mcpNameMismatch(header string, req rpcRequest) bool {
	if header == "" {
		return false
	}
	decoded, ok := decodeHeaderValue(header)
	target, hasTarget := routingName(req.Method, req.Params)
	return !ok || !hasTarget || decoded != target
}
