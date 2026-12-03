// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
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
// The server serves both eras, and the era is chosen by how the client
// opens (2026-07-28 versioning, Backward Compatibility): initialize selects
// the handshake revisions, a request carrying _meta selects 2026-07-28.
// legacy reports that the request belongs to a client that opened with
// initialize; only such a request may omit _meta entirely.
func (s *Server) requestMetaError(method string, params json.RawMessage, legacy bool) *RPCError {
	if s.Revision() != Revision20260728 || handshakeMethods[method] {
		return nil
	}
	hasVersion, hasCaps := requestMetaKeys(params)
	if hasVersion && hasCaps {
		return nil
	}
	if legacy && !hasVersion && !hasCaps && method != "server/discover" {
		return nil
	}
	missing := missingMetaKeys(hasVersion, hasCaps)
	return &RPCError{
		Code:    CodeInvalidParams,
		Message: "params._meta is missing " + strings.Join(missing, " and "),
		Data:    map[string]any{"missing": missing},
	}
}

// metaProtocolVersion returns the protocol version a request's _meta
// names, and "" when it names none.
func metaProtocolVersion(params json.RawMessage) string {
	var p struct {
		Meta struct {
			Version string `json:"io.modelcontextprotocol/protocolVersion"`
		} `json:"_meta"`
	}
	_ = json.Unmarshal(params, &p)
	return p.Meta.Version
}

// negotiateHandshake picks the revision a dual-era server answers
// initialize with: the client's, when it is a handshake revision this
// server serves, and otherwise the newest handshake revision.
func negotiateHandshake(requested string) string {
	if requested == Revision20251125 || requested == Revision20250618 {
		return requested
	}
	return Revision20251125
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
