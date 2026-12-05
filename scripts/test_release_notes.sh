#!/usr/bin/env bash
set -euo pipefail
script=$(cd "$(dirname "$0")" && pwd)/release_notes.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q
git config user.name Test
git config user.email test@example.com
git commit -qm 'initial' --allow-empty
git tag v1.9.0
git commit -qm 'older change' --allow-empty
git tag v1.10.0
git tag v99.0.0-rc.1
git checkout -qb unrelated
git commit -qm 'unreachable change' --allow-empty
git tag v99.0.0
git checkout -q -
git commit -qm 'new feature' --allow-empty
git tag v2.0.0
git tag v1.99.0
notes=$(bash "$script" v2.0.0)
grep -q '^# git-unreleased v2.0.0$' <<< "$notes"
grep -q 'new feature' <<< "$notes"
if grep -q 'older change' <<< "$notes"; then exit 1; fi
if grep -q 'initial' <<< "$notes"; then exit 1; fi
bash "$script" v1.9.0 | grep -q 'initial'
if bash "$script" v2.0.0-rc.1; then exit 1; fi
if bash "$script" v99.99.99; then exit 1; fi
