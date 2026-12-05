# Changelog

## v0.2.0 (2026-12-05)

- `requires` in an install step: tools it needs on PATH, with versions (`"go >= 1.22"`, `"make"`). Checked before anything runs; the install stops with the list of what to install. `check` shows what this machine lacks.
- Tags with any prefix (`app-v2.3.1`, `server-v0.3.5`, `cli/1.2.0`) count as versions. Updates stay with the prefix they started with; `@server-v` follows the latest `server-v*` tag.
- `upgrade <name>` reports only the programs it was asked about.
- Download bars fit the terminal width (a wider line wrapped and left a row behind on every redraw).
- The PATH line printed after the first `add` uses `$HOME`.
- Version string without `+dirty`.
- Demo GIF shows real repos: a release install, an update, `check` on a desktop app.

## v0.1.1 (2026-12-05)

- After the first `add`, nab prints the line that puts `~/.nab/bin` on PATH in the current terminal (a program can't change its parent shell's PATH; new terminals get it from the rc file).
- Tests: Windows tests that run at the same time use separate registry entries.

## v0.1.0 (2026-12-05)

First version.

- `add`, `remove`, `list`, `outdated`, `upgrade`, `pin`, `unpin`, `info`, `init`, `gc`, `shell-init`, each with short aliases.
- Versions from git: latest semver tag, a branch, a tag or a commit.
- `check`: validates a `nab.toml` and shows, per platform, the release asset, URL or build it installs.
- `title` and `description` in `nab.toml`, shown by `check` and `info`.
- Works without `nab.toml` on most repos: release files are picked by OS, arch and kind (archive, binary, dmg, pkg, msi, setup.exe, AppImage, deb, rpm), and installers are run and removed the way each kind expects.
- More archive formats: `tar.xz`, `tar.bz2`, `tar.zst`, single `.gz`/`.bz2`; symlinks inside zips.
- `post_download` hook: checks on the downloaded file (checksums, signatures) that can stop the install.
- The first `add` puts `~/.nab/bin` on PATH.
- Optional `nab.toml`: GitHub release assets, URLs or source builds per platform; hooks; several programs per repo.
- Updates only on request (`outdated`, `upgrade`); nothing runs in the background.
- Atomic switch between versions; a failed update keeps the old one.
- Desktop apps and installers: `bins = []`, `.dmg` unpacking, installer assets by pattern, hooks with a terminal (`sudo` works).
- macOS quarantine removal and ad-hoc signing; Windows hard links.
