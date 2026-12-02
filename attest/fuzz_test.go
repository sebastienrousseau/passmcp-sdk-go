// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastian.rousseau@gmail.com>
// SPDX-License-Identifier: Apache-2.0

package attest_test

import (
	"os"
	"testing"

	"satellion.com/passmcp-sdk-go/attest"
)

// FuzzVerifyTarget hands arbitrary statements to the admission check a
// gateway runs on untrusted input. It must never panic, and it must never
// admit a statement without returning it.
func FuzzVerifyTarget(f *testing.F) {
	raw, err := os.ReadFile("../testdata/statement.json")
	if err != nil {
		f.Fatalf("read seed: %v", err)
	}
	f.Add(raw, "stdio", "passmcp-sdk-go-demo", 0.0)
	f.Add([]byte(`{}`), "http", "https://mcp.example/mcp", 50.0)
	f.Add([]byte(`{"_type":"https://in-toto.io/Statement/v1","subject":[]}`), "", "", -1.0)
	f.Fuzz(func(t *testing.T, raw []byte, transport, endpoint string, minScore float64) {
		st, err := attest.VerifyTarget(raw, transport, endpoint, minScore, "fail")
		if err == nil && st == nil {
			t.Fatal("VerifyTarget admitted a statement and returned none")
		}
	})
}
