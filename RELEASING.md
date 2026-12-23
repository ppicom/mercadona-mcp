# Releases

Use Conventional Commits and squash PRs using the PR title. git-cliff reads
the commits since the last version tag and writes notes for GitHub Releases.
The public interface covers the MCP tools, CLI, configuration and token format.

| Change | Before 1.0 | From 1.0 |
| --- | --- | --- |
| `feat:` | Minor | Minor |
| `fix:`, `perf:`, `chore(deps):` | Patch | Patch |
| `!` or `BREAKING CHANGE:` footer | Minor | Major |
| Other accepted subjects | Skip | Skip |

The highest bump wins. For breaking changes, use `!` in the PR title and
include migration instructions in the description. Decide on 1.0 separately.

## Preview

Use a clean checkout with full history and tags, mise, jq and shasum.
Run `make setup`, `git fetch origin --tags` and `make release-preview`.
This runs the checks, scans all six targets, then uses GoReleaser snapshot
mode to produce archives, SHA256SUMS and notes.md in `dist/release/`.
It replaces that directory on each build. It creates no tag or release.

## GitHub setup after merge

- Enable squash-only merges with the PR title and description. Require
  up-to-date PRs with passing `check` and `title` jobs on main.
- Enable the dependency graph, Dependabot alerts and security updates.
  Dependabot checks Go modules and Actions on Monday at 06:00 Madrid time.
  Security fixes can arrive sooner. Enable repository auto-merge and set
  `DEPENDABOT_AUTOMERGE=true` only after the required checks are active.
  GitHub's metadata action classifies updates. Patch and minor updates
  qualify, including 0.x minors. Review Go toolchain changes, major and
  unclassified upgrades manually.
- Leave `RELEASE_SCHEDULE` unset through the first publication. The release
  workflow uses the built-in GitHub token. No app or separate secret is needed.

## Publish

1. After merging, run **Actions → Release → Run workflow** on `main`
   in `preview` mode. Review the run SHA, proposed tag, notes and archives.
2. Run it again in `publish` mode with the reviewed full SHA and tag
   (initially `v0.1.0`). The workflow rebuilds, checks the revision and
   publishes that run's verified archives. Use this path for urgent fixes too.
3. After checking the first release, set `RELEASE_SCHEDULE=true`. Thursday's
   scan runs at 06:00 and release at 08:00 Madrid time. Quiet weeks skip.

To pause releases, disable the variable. If publication fails, inspect GitHub
for a partial draft or tag before retrying. Check its target and assets before
finishing a draft. Never move a published tag. Ship a patch for corrections.
