// SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastian.rousseau@gmail.com>
// SPDX-License-Identifier: Apache-2.0

package oauth_test

import (
	"testing"

	"satellion.com/passmcp-sdk-go/oauth"
)

// FuzzParseWWWAuthenticate parses header values a server chooses. It must
// never panic, and a challenge the SDK formats must parse back unchanged.
func FuzzParseWWWAuthenticate(f *testing.F) {
	f.Add(`Bearer resource_metadata="https://mcp.example/.well-known/oauth-protected-resource", scope="read"`)
	f.Add(`Bearer error="invalid_token", error_description="a \"quoted\" \\ value"`)
	f.Add(`Bearer realm=x,scope=y`)
	f.Add(`Bearer`)
	f.Add(`Basic realm="x"`)
	f.Add(`Bearer scope="unterminated`)
	f.Fuzz(func(t *testing.T, header string) {
		_, _ = oauth.ParseWWWAuthenticate(header)

		want := oauth.BearerChallenge{Scope: header, ErrorDescription: header}
		got, err := oauth.ParseWWWAuthenticate(want.HeaderValue())
		if err != nil {
			t.Fatalf("formatted challenge does not parse: %v: %q", err, want.HeaderValue())
		}
		if got != want {
			t.Fatalf("round trip = %+v, want %+v", got, want)
		}
	})
}
