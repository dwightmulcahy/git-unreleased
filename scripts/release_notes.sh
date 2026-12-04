#!/usr/bin/env bash
set -euo pipefail
tag=${1:?Expected a stable SemVer tag}
stable='^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
[[ $tag =~ $stable ]] || { echo "Expected a stable SemVer tag" >&2; exit 1; }
commit=$(git rev-parse --verify "refs/tags/$tag^{commit}")
tags=$(git tag --merged "$commit")
previous=$(while IFS= read -r candidate; do
  [[ $candidate =~ $stable ]] || continue
  [[ $(git rev-parse "refs/tags/$candidate^{commit}") != "$commit" ]] || continue
  printf '%s\t%s\t%s\n' "${candidate#v}" "$([[ $candidate == v* ]] && echo 1 || echo 0)" "$candidate"
done <<< "$tags" | sort -t $'\t' -k1,1V -k2,2n | tail -n 1 | cut -f3)
target=$commit
[[ -z $previous ]] || target="refs/tags/$previous..$commit"
printf '# git-unreleased %s\n\n## Changes\n\n' "$tag"
git log --format='- %s (%h)' "$target"
