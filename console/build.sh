#!/bin/bash
# Build the airdrops.io nodes console.
# Usage: ./build.sh owner/repo [branch-or-tag] [team-public-key]
# With a public key the console runs only scripts signed by the team (airdropsionodes sign).
set -e
REPO="${1:?Usage: ./build.sh owner/repo [branch-or-tag] [team-public-key]}"
REF="${2:-main}"
KEY="${3:-}"
VERSION="${VERSION:-1.1.0}"
cd "$(dirname "$0")"
for ARCH in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$ARCH go build -trimpath \
    -ldflags="-s -w -X main.version=$VERSION -X main.defaultRepo=$REPO -X main.defaultBranch=$REF -X main.trustedKey=$KEY" \
    -o "dist/airdropsionodes-linux-$ARCH" .
done
sha256sum dist/* > dist/SHA256SUMS
echo "Built: $(ls dist | tr '\n' ' ')"
[ -z "$KEY" ] && echo "Note: no public key, so scripts are hash-checked only, not signature-checked."
echo "Server install:"
echo "  wget -O airdropsionodes https://github.com/$REPO/releases/latest/download/airdropsionodes-linux-amd64 && chmod +x airdropsionodes && ./airdropsionodes"
