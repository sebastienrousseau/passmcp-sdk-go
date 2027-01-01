# SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
# SPDX-License-Identifier: Apache-2.0

# ClusterFuzzLite build image: OSS-Fuzz's Go builder, pinned by digest so a
# fuzzing run builds with the toolchain this file names. Dependabot's docker
# ecosystem moves the digest.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:6ff90cb6a48d67fd9cd0129ddf9b2e38270c22795c2d33f67fc0a703b948dc11
COPY . $SRC/passmcp-sdk-go
WORKDIR $SRC/passmcp-sdk-go
COPY .clusterfuzzlite/build.sh $SRC/
