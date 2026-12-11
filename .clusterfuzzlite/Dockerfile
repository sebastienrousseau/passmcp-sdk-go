# SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
# SPDX-License-Identifier: Apache-2.0

# ClusterFuzzLite build image: OSS-Fuzz's Go builder, pinned by digest so a
# fuzzing run builds with the toolchain this file names. Dependabot's docker
# ecosystem moves the digest.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:09aa2a034d12b1300ceb22e8b5daadce1d20d6d781cfa76513116c14a337cda4
COPY . $SRC/passmcp-sdk-go
WORKDIR $SRC/passmcp-sdk-go
COPY .clusterfuzzlite/build.sh $SRC/
