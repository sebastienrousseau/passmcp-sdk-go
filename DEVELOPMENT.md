<!-- SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com> -->
<!-- SPDX-License-Identifier: Apache-2.0 -->

# Development

Local equivalents of every CI gate for `passmcp-sdk-go` (Go 1.26+).

## Gates

| Gate | Command |
|---|---|
| Full check suite | `make check` |
| Unit & conformance tests | `make test` |
| Linter / static analysis | `make lint` |
| Complexity ceilings against `scripts/complexity-baseline.txt` (needs `jq`) | `make complexity` |
| Fuzz targets (`FUZZTIME`, default 10s each) | `make fuzz` |
| ClusterFuzzLite build (CI fuzzes each PR for 5 minutes; needs Docker on linux/amd64) | `docker build -f .clusterfuzzlite/Dockerfile .` |
| REUSE / SPDX compliance | `reuse lint` |
| Ecosystem manifest check | `make family` |
| Lockstep version check | `make lockstep` |
| Runnable example | `make example` |
