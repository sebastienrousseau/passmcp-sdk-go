<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com> -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# Changelog

All notable changes to passmcp-sdk-go are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and versions are
[Semantic Versioning](https://semver.org/) shaped.

**This repository carries passmcp's version.** It is in lockstep with
[passmcp](https://github.com/sebastienrousseau/passmcp) ([ADR 0013](https://github.com/sebastienrousseau/passmcp/blob/main/docs/adr/0013-language-sdks-are-apache-satellites.md)):
it starts at `Status: Unreleased` on `feat/v0.0.10` and joins the family
release stream with its first signed tag.

## [Unreleased]

## [0.0.11] - 2026-12-03

### Added

- **Releases carry the source archive, its checksums and SLSA
  provenance**: each GitHub release now attaches
  `passmcp-sdk-go-<version>.tar.gz`, `checksums.txt` and
  `checksums.txt.intoto.jsonl`, the build provenance for both. Check an
  archive with
  `gh attestation verify <file> --owner sebastienrousseau`. Releases
  before this one carry no assets.

- **ClusterFuzzLite fuzzes every pull request**: the three native Go fuzz
  targets `make fuzz` runs are built with libFuzzer and AddressSanitizer
  in OSS-Fuzz's Go image (`.clusterfuzzlite/`) and fuzzed for five minutes
  in code-change mode by `.github/workflows/cflite_pr.yml`. The CI
  dependencies this adds, and the release provenance action, are recorded
  in [ADR 0002](docs/adr/0002-ci-dependencies-fuzzing-and-provenance.md).

- **Stricter static analysis**: a committed `.golangci.yml` adds
  `gosec`, `errorlint`, `bodyclose`, `noctx`, `revive`, `nilerr`,
  `copyloopvar`, `makezero`, `nestif` and `maintidx` to the standard set.
  `make lint` and CI run it.
- **Complexity ceilings with a baseline that only shrinks**: `make
  complexity` (part of `make check` and CI) holds every function to
  cyclomatic 10, cognitive 15 and 60 lines, and every file to 500 lines,
  against `scripts/complexity-baseline.txt`. A new or worse offender fails;
  an improvement fails until the baseline records it. One function is
  recorded: `normalizeOrigin` (cyclomatic 12).

### Fixed

- **Every `2026-07-28` result carries `resultType`**: `server/discover`
  answered `resultType: "discover"`, a value no revision defines, and
  `tools/call`, `resources/read` and `prompts/get` results carried none.
  Every result now carries `"complete"` unless the handler set its own.
  Results of the removed `initialize` and `ping` keep their older shape.
- **Every `2026-07-28` result names its server**: results carry
  `io.modelcontextprotocol/serverInfo` under `_meta`, as the revision
  recommends; only `server/discover` did before.
- **The client sends the `_meta` every `2026-07-28` request requires**:
  `io.modelcontextprotocol/protocolVersion` and
  `io.modelcontextprotocol/clientCapabilities`, plus `clientInfo`. A
  conforming server rejects a request without them. `initialize`, and
  clients on an older revision, are unchanged.
- **The server rejects a `2026-07-28` request missing its `_meta`**: a
  request that names the revision (in `_meta`, in the `MCP-Protocol-Version`
  header, or by calling `server/discover`) but omits the protocol version or
  the client capabilities is answered `-32602`, with HTTP `400` over
  Streamable HTTP. The server used to answer it, assuming capabilities the
  client never declared.
- **Handshake-era traffic only after `initialize`**: a request without
  `_meta` was served as a handshake-revision request whatever came before
  it. As the `2026-07-28` backward-compatibility rules say, a dual-era
  server selects the handshake revisions only when the client opens with
  `initialize`: over stdio a request without `_meta` before `initialize` is
  now answered `-32602`. `initialize` on a `2026-07-28` server now answers
  with a handshake revision (the client's `2025-11-25` or `2025-06-18`,
  else `2025-11-25`) instead of `2026-07-28`, which has no handshake.
- **`MCP-Protocol-Version` is required over Streamable HTTP**: on a
  `2026-07-28` server every POST but `initialize` must carry the header,
  and it must match the `_meta` protocol version; otherwise the server
  answers HTTP `400` with `-32020` (HeaderMismatch). A request whose header
  names a handshake revision is served as that revision's traffic.
  `HTTPTransport` now sends the header without `WithStatelessHeaders`: the
  revision in the body's `_meta`, or after `initialize` the negotiated one.
- **SEP-2549 cache hints on `server/discover` and `resources/read`**:
  `server/discover` stated `ttlMs` and `cacheScope` only under `_meta`, and
  `resources/read` stated neither. Both now carry them at the top level of the
  result, as the list methods already did.
- **`Mcp-Name` is validated and mirrored**: `ServeHTTP` now answers HTTP `400`
  with `-32020` (HeaderMismatch) when an `Mcp-Name` header disagrees with the
  tool or prompt name or resource URI in the body, decoding the Base64
  sentinel form (`=?base64?...?=`). Only `MCP-Method` was checked before.
  `HTTPTransport` with `WithStatelessHeaders` now sends `Mcp-Name` for
  `tools/call`, `prompts/get` and `resources/read`, encoding values HTTP
  cannot carry verbatim.
- **`WithSessions` no longer blocks `2026-07-28` clients**: with sessions
  enabled, every request without an `Mcp-Session-Id` got HTTP `404`, so a
  `2026-07-28` client, which has no session, could not call the server.
  Requests carrying `2026-07-28` `_meta` now bypass the session check and get
  no session id; handshake-revision clients keep the session lifecycle.
- **Authorization server issuer compared exactly**:
  `oauth.ValidateAuthorizationServerMetadata` trimmed trailing slashes before
  comparing the metadata `issuer` with the expected one, so
  `https://as.example.com/tenant/` matched `https://as.example.com/tenant`.
  RFC 8414 requires them to be identical; the comparison is now exact. A
  caller that relied on the normalisation must pass the issuer exactly as the
  authorization server publishes it.

### Security

- **Go 1.26.11 is the minimum toolchain**, from 1.26.9. The `go`
  directive moves so no build resolves a standard library affected by
  GO-2026-6809 (`crypto/x509`, fixed in 1.26.10) or GO-2026-6859
  (`net/http`, fixed in 1.26.11). govulncheck reported both as reachable
  from this module under 1.26.9.

## [0.0.10] - 2026-11-13

### Added

- **Initial Go MCP client and server core (`satellion.com/passmcp-sdk-go/mcp`)**
  covering MCP revisions `2025-06-18`, `2025-11-25`, and `2026-07-28`:
  capability-gated JSON-RPC 2.0 dispatch (`initialize`, `ping`, stateless
  `server/discover`, `tools/list`, `tools/call` with `inputSchema` validation
  and `structuredContent`, `resources/list`, `resources/templates/list`,
  `resources/read`, `prompts/list`, `prompts/get`), SEP-2164 unknown-resource
  errors (`-32602` with `error.data.uri` on `2026-07-28`), SEP-2549 list cache
  hints (`ttlMs` and `cacheScope`), and read-only-by-default client tool
  execution policy (`readOnlyHint: true`).
- **Complete `stdio` and Streamable `http` transports**: newline-delimited
  UTF-8 `ServeStdio` and `StdioTransport` (in-memory streams and spawned child
  processes), plus `ServeHTTP` and `HTTPTransport` with strict `OriginGuard`
  checking, RFC 9728 `401` `WWW-Authenticate` Bearer challenges, `-32020`
  mirrored routing header validation, stateless `404` `-32601` responses, and
  optional `Mcp-Session-Id` session management.
- **OAuth 2.1, S256 PKCE, and metadata discovery (`satellion.com/passmcp-sdk-go/oauth`)**:
  RFC 7636 `GenerateVerifier`, `ComputeS256Challenge`, and constant-time
  `VerifyS256`, `WWW-Authenticate` Bearer challenge builder and parser,
  RFC 9728 Protected Resource Metadata URL derivation and resource-binding
  validation, and RFC 8414 Authorization Server Metadata validation.
- **Offline `passmcp` attestation verifier (`satellion.com/passmcp-sdk-go/attest`)**
  for `https://in-toto.io/Statement/v1` statements carrying
  `https://satellion.com/attestation/mcp-evaluation/v1`, plus runnable
  `examples/quickstart` and `examples/stdio-server` verified live under
  `passmcp check --stdio` with zero failures and zero warnings.
