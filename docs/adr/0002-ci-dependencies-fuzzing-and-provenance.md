<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com> -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# 0002 - CI dependencies for fuzzing and release provenance

**Status:** Accepted · **Date:** 2026-12-02

## Context

The family keeps third-party dependencies to the strict minimum, and a new
one, CI actions and container images included, needs the maintainer's
approval by name. Two capabilities this repository needs cannot sensibly be
built in-house:

- **Coverage-guided fuzzing in CI.** `make fuzz` runs the three native Go
  fuzz targets locally, but nothing fuzzes them on each change in a clean
  image, with sanitizers, the way OSS-Fuzz does.
- **Release provenance.** Each release attaches a source archive and its
  checksums; a user needs a signed statement of which workflow built them.
  Signing goes through Sigstore, which is cryptographic infrastructure we do
  not write ourselves.

## Decision

The maintainer approved these on 2026-12-02:

| Dependency | Used by | Pin | Publisher |
|---|---|---|---|
| `google/clusterfuzzlite/actions/build_fuzzers` and `run_fuzzers` | `.github/workflows/cflite_pr.yml` | commit `884713a6c30a92e5e8544c39945cd7cb630abcd1` (tag `v1`) | Google |
| `gcr.io/oss-fuzz-base/base-builder-go` | `.clusterfuzzlite/Dockerfile` | digest `sha256:e94852ea…dbe2f0` | Google (OSS-Fuzz) |
| `github.com/AdamKorcz/go-118-fuzz-build/testing` | `.clusterfuzzlite/build.sh`, inside the build image only | `v0.0.0-20250520111509-a70c2aa677fa`, the builder version the image ships | OSS-Fuzz maintainer (AdamKorcz) |
| `actions/attest-build-provenance` | `.github/workflows/release.yml` | commit `4d101475d8b20a2381f78447822ac1eab6504dd8` (`v4.2.2`) | GitHub |

ClusterFuzzLite is the fuzzing engine because Google recommends it for
projects outside OSS-Fuzz and it runs the same libFuzzer and sanitizer
builds; the native Go fuzz targets are built with OSS-Fuzz's
`compile_native_go_fuzzer`, so there is one set of targets for `make fuzz`
and for CI.

## Consequences

- Dependabot moves the action pins (`github-actions`) and the builder
  digest (`docker`).
- The ClusterFuzzLite actions run their own images
  (`gcr.io/oss-fuzz-base/clusterfuzzlite-build-fuzzers:v1` and
  `clusterfuzzlite-run-fuzzers:v1`), which the action pins by tag, not by
  digest; pinning the action commit is the control this repository has.
- The workflow token stays read-only (`contents: read`); no SARIF upload and
  no storage repository are configured.
- No runtime or module dependency is added: `go.mod` is unchanged. The
  fuzz builder's testing shim is required only inside the build image,
  because OSS-Fuzz's Go builder links each target against it; it ships
  with ClusterFuzzLite's Go support and is approved with it.
- The fuzz targets are in-package tests (`package mcp`, not `mcp_test`),
  because the builder cannot compile an external test package.
