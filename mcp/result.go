// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastian.rousseau@gmail.com>
// SPDX-License-Identifier: Apache-2.0

package mcp

import "encoding/json"

// ResultTypeComplete is the 2026-07-28 resultType of a finished result.
const ResultTypeComplete = "complete"

// handshakeMethods are the methods 2026-07-28 removed. Their results keep
// the shape of the revisions that define them.
var handshakeMethods = map[string]bool{"initialize": true, "ping": true}

// stampResult adds what 2026-07-28 requires on every result: resultType,
// defaulting to "complete" when the handler did not set one.
func (s *Server) stampResult(method string, res any) (any, error) {
	if s.Revision() != Revision20260728 || handshakeMethods[method] {
		return res, nil
	}
	raw, err := json.Marshal(res)
	if err != nil {
		return nil, err
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return res, nil
	}
	if _, ok := obj["resultType"]; !ok {
		obj["resultType"] = json.RawMessage(`"` + ResultTypeComplete + `"`)
	}
	return obj, nil
}
