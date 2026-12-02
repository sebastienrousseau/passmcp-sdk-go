#!/bin/bash -eu
# SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastian.rousseau@gmail.com>
# SPDX-License-Identifier: Apache-2.0

# Builds the native Go fuzz targets `make fuzz` runs as libFuzzer binaries
# for ClusterFuzzLite. Each line is: package, fuzz function, binary name.
compile_native_go_fuzzer satellion.com/passmcp-sdk-go/mcp FuzzHandleJSON fuzz_handle_json
compile_native_go_fuzzer satellion.com/passmcp-sdk-go/oauth FuzzParseWWWAuthenticate fuzz_parse_www_authenticate
compile_native_go_fuzzer satellion.com/passmcp-sdk-go/attest FuzzVerifyTarget fuzz_verify_target
