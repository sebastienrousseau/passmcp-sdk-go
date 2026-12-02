// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastian.rousseau@gmail.com>
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"encoding/json"
	"strings"
)

// requestMetaError returns the -32602 a 2026-07-28 server owes a request
// whose params._meta omits the protocol version or the client
// capabilities, and nil for any other request.
//
// A request counts as a 2026-07-28 request when its _meta carries either
// key, when it is server/discover, or when headerVersion (the HTTP
// MCP-Protocol-Version header, empty over stdio) names the revision. A
// request with none of these comes from a client on a handshake revision,
// which this server still serves.
func (s *Server) requestMetaError(method string, params json.RawMessage, headerVersion string) *RPCError {
	if s.Revision() != Revision20260728 || handshakeMethods[method] {
		return nil
	}
	hasVersion, hasCaps := requestMetaKeys(params)
	stateless := hasVersion || hasCaps || method == "server/discover" || headerVersion == Revision20260728
	if !stateless || (hasVersion && hasCaps) {
		return nil
	}
	missing := missingMetaKeys(hasVersion, hasCaps)
	return &RPCError{
		Code:    CodeInvalidParams,
		Message: "params._meta is missing " + strings.Join(missing, " and "),
		Data:    map[string]any{"missing": missing},
	}
}

func missingMetaKeys(hasVersion, hasCaps bool) []string {
	var missing []string
	if !hasVersion {
		missing = append(missing, MetaProtocolVersion)
	}
	if !hasCaps {
		missing = append(missing, MetaClientCapabilities)
	}
	return missing
}

// requestMetaKeys reports which of the two required 2026-07-28 keys a
// request's params._meta carries.
func requestMetaKeys(params json.RawMessage) (hasVersion, hasCaps bool) {
	var p struct {
		Meta map[string]json.RawMessage `json:"_meta"`
	}
	_ = json.Unmarshal(params, &p)
	_, hasVersion = p.Meta[MetaProtocolVersion]
	_, hasCaps = p.Meta[MetaClientCapabilities]
	return hasVersion, hasCaps
}
