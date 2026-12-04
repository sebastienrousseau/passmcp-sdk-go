#!/bin/bash -eu
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
# SPDX-License-Identifier: Apache-2.0

# Builds the native Go fuzz targets `make fuzz` runs as libFuzzer binaries
# for ClusterFuzzLite. The targets are in-package tests because the
# builder cannot compile an external _test package.
#
# The builder links each target against its testing shim, which the module
# must require. It is added here, inside the build image only, at the
# version of the builder the image ships; go.mod in the repository is
# unchanged.
go get github.com/AdamKorcz/go-118-fuzz-build/testing@v0.0.0-20250520111509-a70c2aa677fa

# Each line is: package, fuzz function, binary name.
compile_native_go_fuzzer satellion.com/passmcp-sdk-go/mcp FuzzHandleJSON fuzz_handle_json
compile_native_go_fuzzer satellion.com/passmcp-sdk-go/oauth FuzzParseWWWAuthenticate fuzz_parse_www_authenticate
compile_native_go_fuzzer satellion.com/passmcp-sdk-go/attest FuzzVerifyTarget fuzz_verify_target
