# Contributing

Use Python 3.10 or newer, Git and GitHub CLI. Create a virtual environment and install `requirements-dev.txt`. Run `make check` before opening a PR. Tests must mock GitHub API calls and must not require real credentials or network access.

Use a separate branch and PR for each logical change, Conventional Commits, and fresh successful CI against current main before merging. Do not commit directly to main. Add regression tests for changes and preserve CLI compatibility. Release tags are created and pushed only with explicit maintainer approval. See `docs/releasing.md` and `SECURITY.md`.
