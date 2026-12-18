# SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
# SPDX-License-Identifier: Apache-2.0

# ClusterFuzzLite build image: OSS-Fuzz's Go builder, pinned by digest so a
# fuzzing run builds with the toolchain this file names. Dependabot's docker
# ecosystem moves the digest.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:4f1b29681a20534bf9f387417a754f1e35958e0a73e2873fbeb7cd289e0519d4
COPY . $SRC/passmcp-sdk-go
WORKDIR $SRC/passmcp-sdk-go
COPY .clusterfuzzlite/build.sh $SRC/
