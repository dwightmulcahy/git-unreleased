#!/usr/bin/env bash
set -euo pipefail
version=${1:?version required}
out=${2:?output directory required}
version=${version#v}
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+([+-][0-9A-Za-z.+-]+)?$ ]]; then
  echo "Invalid release version" >&2
  exit 2
fi
mkdir -p "$out"
assets=()
for os in linux darwin; do
  for arch in amd64 arm64; do
    asset="git-unreleased-$os-$arch"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath \
      -ldflags "-X main.version=$version" -o "$out/$asset" ./cmd/git-unreleased
    assets+=("$asset")
  done
done
(
  cd "$out"
  sha256sum "${assets[@]}" > SHA256SUMS
)
