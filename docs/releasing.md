# Manual release process

Merge changes after green CI, manually tag the merged main commit (e.g. `git tag -a v0.4.0 -m 'Release v0.4.0'`) and push the tag. CI reruns on the tagged commit, validates stable SemVer and main ancestry, builds four static Go binaries with linker-stamped versions, verifies the native Linux executable and checksums, and publishes binaries, SHA256SUMS and release-notes.md. Source builds report dev. No automatic version bumps are used.

Verify downloaded binaries against SHA256SUMS before installation. No release is created by merging to main.

A workflow rerun uses the original tagged commit. Do not move published tags. For a failed unpublished tag, recreate it at the corrected commit or choose a new tag.
