# Changelog

## Unreleased

First version.

- `add`, `remove`, `list`, `outdated`, `upgrade`, `pin`, `unpin`, `info`, `init`, `gc`, `shell-init`, each with short aliases.
- Versions from git: latest semver tag, a branch, a tag or a commit.
- `check`: validates a `nab.toml` and shows, per platform, the release asset, URL or build it installs.
- `title` and `description` in `nab.toml`, shown by `check` and `info`.
- Optional `nab.toml`: GitHub release assets, URLs or source builds per platform; hooks; several programs per repo.
- Updates only on request (`outdated`, `upgrade`); nothing runs in the background.
- Atomic switch between versions; a failed update keeps the old one.
- Desktop apps and installers: `bins = []`, `.dmg` unpacking, installer assets by pattern, hooks with a terminal (`sudo` works).
- macOS quarantine removal and ad-hoc signing; Windows hard links.
