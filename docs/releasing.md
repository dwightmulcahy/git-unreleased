# Manual release process

Update the version in `git-unreleased`, commit through a PR, and merge after green CI. Then tag the merged main commit (`git tag -a v0.1.0 -m 'Release v0.1.0'` for the initial release) and push the tag. CI reruns on the tagged commit before release publishing. The workflow verifies stable SemVer, version equality and main ancestry and publishes the executable, SHA256SUMS and release-notes.md. No Docker, PyPI or automatic version bumps are used.

Download all three release files into one directory. Run `sha256sum -c SHA256SUMS` on Linux or `shasum -a 256 -c SHA256SUMS` on macOS before installation. No release is created by merging to main.

Before tagging, run `./git-unreleased --version` on the merged commit and confirm it matches the intended tag (without the `v`). A rerun uses the original tagged commit; it cannot pick up later fixes. Do not move an already published release tag.
