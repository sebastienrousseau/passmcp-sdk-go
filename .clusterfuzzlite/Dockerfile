# SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
# SPDX-License-Identifier: Apache-2.0

# ClusterFuzzLite build image: OSS-Fuzz's Go builder, pinned by digest so a
# fuzzing run builds with the toolchain this file names. Dependabot's docker
# ecosystem moves the digest.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:e94852ea1a2ab50a3a817f26c5583c3cb891ae2a38f3dcff630fe7f787dbe2f0
COPY . $SRC/passmcp-sdk-go
WORKDIR $SRC/passmcp-sdk-go
COPY .clusterfuzzlite/build.sh $SRC/
