# git-unreleased

Read-only GitHub release backlog audit for your repositories. Requires GitHub CLI: the token from `gh auth token` is read once and the REST API is called directly over reused connections (`GH_HOST` selects GitHub Enterprise Server); without a token every request falls back to `gh api --paginate --slurp`. Releases ship static Go binaries for macOS and Linux (Intel and ARM); the original Python 3.10+ script is still published and kept in parity.

## Install

With [Homebrew](https://brew.sh) (macOS or Linux), which installs the Go binary for your platform and `gh`:

```sh
brew install dwightmulcahy/tap/git-unreleased
gh auth login
```

Upgrade with `brew upgrade git-unreleased`. A release reaches the tap within minutes when the repository has the `HOMEBREW_TAP_TOKEN` secret (a fine-grained token for `dwightmulcahy/homebrew-tap` with Contents read and write); otherwise at the tap's next daily sync.

### Manual

Authenticate with `gh auth login`, then download `git-unreleased-<os>-<arch>` (`os`: `darwin` or `linux`; `arch`: `amd64` or `arm64`) and `SHA256SUMS` from the latest GitHub release, verify, and install:

```sh
sha256sum -c --ignore-missing SHA256SUMS   # macOS: shasum -a 256 -c --ignore-missing SHA256SUMS
mkdir -p ~/.local/bin
install -m 755 git-unreleased-<os>-<arch> ~/.local/bin/git-unreleased
```

The Python script `git-unreleased` (Python 3.10+) is also attached to each release and can be installed the same way; from a source checkout it reports `0.0.0-dev`.

Ensure `~/.local/bin` is in your PATH. Run `git unreleased` anywhere. The default owner is the authenticated GitHub user; `--owner` filters repositories owned by that account. It does not enumerate organization memberships.

## Examples

```sh
git unreleased --details
git unreleased --repo hotpot --links
git unreleased --pending-only
git unreleased --pr-only
git unreleased --pr-only --details
git unreleased --json
git unreleased --all
```

Use `git unreleased --help` for all flags. Archived repositories and forks are skipped unless requested. Progress is sent to stderr; JSON is sent to stdout. `NO_COLOR`, `--no-color`, `--no-progress` and `--no-hyperlinks` control presentation.

## Behavior

The OPEN PRs column counts all open pull requests (including drafts and non-default target branches). The default report includes a dedicated open-PR section, even for repositories without unreleased commits or tags. Use `--pr-only` to select repositories with open PRs, and `--details` for PR numbers, titles, draft indicators and links. `--pending-only` retains the unreleased-commit filter. JSON adds `open_pr_count`, `open_prs`, `pr_error`, and aggregate PR counts; an unknown count is null (`?` in tables), never zero. PR lookup errors preserve release results but cause exit 1.

The latest published stable release is preferred; if absent, the highest stable full SemVer tag is used. Floating aliases and prereleases are ignored in the fallback. GitHub's comparison API counts commits on the default branch, including merge commits. Version suggestions are heuristics based on commit messages; review them manually. Diverged branches need special attention. Repositories with no release or qualifying tag are reported separately. Exit 1 indicates scan errors; exit 0 indicates a completed scan, even when releases are pending. JSON can contain private repository names and commit messages; treat it accordingly.

## Development

```sh
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements-dev.txt
python -m ruff check git-unreleased tests scripts
python -m pytest -q --cov=. --cov-report=term-missing --cov-fail-under=100
```

See [release process](docs/releasing.md) and [security](SECURITY.md).

CI runs the full test suite and coverage gate on Ubuntu. The [Homebrew tap](https://github.com/dwightmulcahy/homebrew-tap) separately validates generated formula installation and smoke tests on macOS and Linux.

## Filter by unreleased commit significance

`git unreleased --min-bump minor` selects repositories with features or breaking changes. Levels are `review`, `patch`, `minor`, `major` (inclusive). Patch includes fixes, dependencies, refactors, build and unclassified changes; review includes maintenance commits.

`git unreleased --type fix,feature` selects repositories with either classification. Repeat `--type` to add alternatives. Combine with `--min-bump` to require both conditions. Types: breaking, feature, fix, dependency, refactor, build, docs, ci, test, chore, style, other. Matching repositories retain all commits. Scan errors remain visible, and the scanned count reflects actual scans.
