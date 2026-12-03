# Manual release process

Merge changes after green CI, then manually tag the merged main commit (for example `git tag -a v0.1.2 -m 'Release v0.1.2'`) and push the tag. The tag is the sole release version source. CI reruns on the tagged commit; the publishing job validates stable SemVer and main ancestry, stamps the executable with the tag version, verifies its `--version`, builds the four static Go binaries (`git-unreleased-{linux,darwin}-{amd64,arm64}`) with the same version, and publishes the Python executable, the Go binaries, SHA256SUMS and release-notes.md. Source checkouts report `0.0.0-dev`; install the published asset for a versioned executable. No Docker, PyPI or automatic version bumps are used.

Download the release files you need plus SHA256SUMS into one directory. Run `sha256sum -c --ignore-missing SHA256SUMS` on Linux or `shasum -a 256 -c --ignore-missing SHA256SUMS` on macOS before installation. No release is created by merging to main.

A workflow rerun uses the original tagged commit; it cannot pick up later fixes. Do not move an already published release tag. For a failed unpublished tag, recreate it at the corrected commit or choose a new tag.
