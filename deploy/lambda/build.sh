#!/usr/bin/env bash
# Builds the collector for the AWS Lambda custom runtime (provided.al2023) and
# packages it as deploy/lambda/collector.zip.
#
#   ./deploy/lambda/build.sh
#
# Then: cd deploy/terraform/aws && terraform apply
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$here/../.." && pwd)"
out="$here/collector.zip"

echo "building lambda bootstrap (linux/arm64)..."
( cd "$repo_root" && \
  GOOS=linux GOARCH=arm64 CGO_ENABLED=0 \
  go build -tags lambda.norpc -o "$here/bootstrap" ./cmd/lambda )

echo "packaging $out ..."
( cd "$here" && rm -f collector.zip && zip -j collector.zip bootstrap >/dev/null && rm -f bootstrap )

echo "done: $out"
