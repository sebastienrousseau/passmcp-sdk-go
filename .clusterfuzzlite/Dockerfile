# SPDX-FileCopyrightText: 2026 Sebastien Rousseau <sebastienrousseau@users.noreply.github.com>
# SPDX-License-Identifier: Apache-2.0

# ClusterFuzzLite build image: OSS-Fuzz's Go builder, pinned by digest so a
# fuzzing run builds with the toolchain this file names. Dependabot's docker
# ecosystem moves the digest.
FROM gcr.io/oss-fuzz-base/base-builder-go@sha256:d9b016b7e598a5eb005c642bf806ee1154fcc8e93655b57f62eea4d76d553325
COPY . $SRC/passmcp-sdk-go
WORKDIR $SRC/passmcp-sdk-go
COPY .clusterfuzzlite/build.sh $SRC/
