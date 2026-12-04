// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"bytes"
	"encoding/json"
)

// ResultTypeComplete is the 2026-07-28 resultType of a finished result.
const ResultTypeComplete = "complete"

// handshakeMethods are the methods 2026-07-28 removed. Their results keep
// the shape of the revisions that define them.
var handshakeMethods = map[string]bool{"initialize": true, "ping": true}

// stampResult adds what 2026-07-28 asks of every result: resultType,
// defaulting to "complete" when the handler did not set one, and the
// server's identity under _meta (io.modelcontextprotocol/serverInfo).
func (s *Server) stampResult(method string, res any) (any, error) {
	if s.Revision() != Revision20260728 || handshakeMethods[method] {
		return res, nil
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return nil, err
	}
	// Only an object result can carry resultType and _meta; anything else
	// (null, an array) is returned as the handler shaped it.
	if !bytes.HasPrefix(raw, []byte("{")) {
		return res, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	if _, ok := obj["resultType"]; !ok {
		obj["resultType"] = json.RawMessage(`"` + ResultTypeComplete + `"`)
	}
	obj["_meta"] = s.metaWithServerInfo(obj["_meta"])
	return obj, nil
}

// metaWithServerInfo returns raw (a result's _meta object, possibly absent)
// with io.modelcontextprotocol/serverInfo added when the handler left it out.
// Both values it marshals came from valid JSON, so marshalling cannot fail.
func (s *Server) metaWithServerInfo(raw json.RawMessage) json.RawMessage {
	meta := map[string]json.RawMessage{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &meta); err != nil || meta == nil {
			return raw
		}
	}
	if _, ok := meta[MetaServerInfo]; !ok {
		meta[MetaServerInfo], _ = json.Marshal(s.Info())
	}
	out, _ := json.Marshal(meta)
	return out
}
