#!/usr/bin/env bash
set -euo pipefail

[[ -z $(git status --porcelain) ]] || { echo "Start with a clean checkout"; exit 1; }
[[ $(git rev-parse --is-shallow-repository) == false ]] || exit 1
previous=$(git describe --tags --match 'v[0-9]*' --abbrev=0 2>/dev/null || true)
if [[ -z $previous && ${GITHUB_EVENT_NAME:-} == schedule ]]; then exit 0; fi

range=${previous:+$previous..}HEAD
git log --no-merges --format=%s "$range" | while IFS= read -r subject; do
  printf '%s\n' "$subject" | .githooks/commit-msg
done
cliff=(git-cliff --no-exec --unreleased --use-branch-tags)
while read -r sha; do cliff+=(--skip-commit "$sha"); done < <(git rev-list --merges "$range")
count=$("${cliff[@]}" --context | jq '[.[].commits[]] | length')
if [[ $count == 0 ]]; then echo "No releasable commits"; exit 0; fi
tag=$("${cliff[@]}" --bumped-version)
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
if git show-ref --verify --quiet "refs/tags/$tag"; then echo "Tag exists"; exit 1; fi
if [[ ${MODE:-} == publish ]]; then
  [[ $tag == "$EXPECTED_TAG" && $(git rev-parse HEAD) == "$EXPECTED_SHA" ]] || exit 1
fi

make check MISE=
make scan MISE=
export RELEASE_VERSION=${tag#v}
goreleaser check
goreleaser release --snapshot --clean
"${cliff[@]}" --tag "$tag" > dist/release/notes.md
(
  cd dist/release
  shasum -a 256 -c SHA256SUMS
  [[ $(wc -l < SHA256SUMS) -eq 6 ]]
  for os in darwin linux windows; do
    binary=mercadona-mcp
    if [[ $os == windows ]]; then binary+=.exe; fi
    for arch in amd64 arm64; do
      archive="mercadona-mcp_${RELEASE_VERSION}_${os}_${arch}.tar.gz"
      grep -Fq "  $archive" SHA256SUMS
      diff -u <(printf '%s\n' LICENSE README.md "$binary" | sort) <(tar -tzf "$archive" | sort)
    done
  done
)
echo "Verified $tag at $(git rev-parse HEAD)"
if [[ -n ${GITHUB_OUTPUT:-} ]]; then
  echo "tag=$tag" >> "$GITHUB_OUTPUT"
  cat dist/release/notes.md dist/release/SHA256SUMS >> "$GITHUB_STEP_SUMMARY"
fi
