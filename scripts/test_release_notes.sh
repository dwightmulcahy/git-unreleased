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
git commit -qm 'new feature' --allow-empty
git tag v2.0.0
git tag v1.99.0
notes=$(bash "$script" v2.0.0)
grep -q '^# git-unreleased v2.0.0$' <<< "$notes"
grep -q 'new feature' <<< "$notes"
! grep -q 'older change' <<< "$notes"
! grep -q 'initial' <<< "$notes"
bash "$script" v1.9.0 | grep -q 'initial'
if bash "$script" v2.0.0-rc.1; then exit 1; fi
