[![gh extension](https://img.shields.io/badge/gh-extension-181717?style=for-the-badge&logo=github)](https://cli.github.com/manual/gh_extension)
[![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-blue?style=for-the-badge)](https://github.com/s00d/gh-nab)
[![GitHub release](https://img.shields.io/github/v/release/s00d/gh-nab?style=for-the-badge)](https://github.com/s00d/gh-nab/releases)
[![Downloads](https://img.shields.io/github/downloads/s00d/gh-nab/total?style=for-the-badge)](https://github.com/s00d/gh-nab/releases)
[![GitHub issues](https://img.shields.io/github/issues/s00d/gh-nab?style=for-the-badge)](https://github.com/s00d/gh-nab/issues)
[![GitHub stars](https://img.shields.io/github/stars/s00d/gh-nab?style=for-the-badge)](https://github.com/s00d/gh-nab/stargazers)
[![License](https://img.shields.io/badge/license-MIT-green?style=for-the-badge)](LICENSE)
[![Donate](https://img.shields.io/badge/Donate-Donationalerts-ff4081?style=for-the-badge)](https://www.donationalerts.com/r/s00d88)

<p align="center">
  <img src="assets/demo.gif" alt="gh nab demo" width="640"/>
</p>

# gh nab

Install anything straight from git repos. A [`gh`](https://github.com/cli/cli) extension
with no formula repo, no review queue and no checksum ceremony: a repo describes how it
installs (or doesn't, and nab takes its GitHub release), you install, update and pin by
tags or branches. Command-line tools, desktop apps, installers: whatever the repo says.
Updates happen only when you ask.

```bash
gh extension install s00d/gh-nab
gh nab add junegunn/fzf       # the release file for this OS/arch, no config needed
```

---

## Full freedom

nab doesn't judge what you install. No formula review, no audit rules, no allow-lists of
build systems, no forced sandbox, no "this cask must be notarized", no waiting for a
maintainer to merge your version bump. A repo's `nab.toml` is a list of shell commands
and nab runs them as you: build with anything, download from anywhere, copy files where
you want, call `sudo`, run an installer.

That freedom comes with responsibility: **you decide what to trust, and you answer for
what you install.** The same is true with any package manager: an app you install can do
anything once it runs, and extra checks in front of the install only slow down the people
who write and ship software. Read a repo's `nab.toml` before installing it if you don't
know the author (`gh nab add` of a repo is the same as running its script).

Want checks anyway? Add them yourself: a `post_download` hook runs on the downloaded file
before anything is installed, and stops the install when it fails
([example](#hooks-and-variables)).

---

## Installation

You need [`gh`](https://github.com/cli/cli) and `git`.

```bash
gh extension install s00d/gh-nab
```

The first `gh nab add` puts `~/.nab/bin` on your `PATH` (zsh, bash, fish rc, or the user
`PATH` on Windows); open a new terminal after it.

Update nab itself: `gh extension upgrade nab`.

### New to `gh`?

`gh` is [GitHub CLI](https://github.com/cli/cli), GitHub's official command-line tool;
nab runs as one of its extensions.

1. Install `gh`: [installation guide](https://github.com/cli/cli#installation)
   (`brew install gh`, `winget install --id GitHub.cli`, `sudo apt install gh`, …).
2. Log in: `gh auth login` ([docs](https://cli.github.com/manual/gh_auth_login)).
   Public repos work without it; private repos and higher API limits need it.
3. Install nab: `gh extension install s00d/gh-nab`.

More: [GitHub CLI manual](https://cli.github.com/manual/),
[using extensions](https://docs.github.com/en/github-cli/github-cli/using-github-cli-extensions),
[`gh extension` commands](https://cli.github.com/manual/gh_extension).

---

## Commands

| Command | Aliases | What it does |
|---|---|---|
| `add <repo>[@ref]` | `a`, `i`, `install` | install; `@tag`, `@branch`, `@sha` or `@tag-prefix`; `-a app` for multi-app repos; `-f` reinstall |
| `remove <name>...` | `rm`, `r`, `uninstall` | uninstall (runs the `uninstall` hook) |
| `list` | `ls`, `l` | installed programs (tab-separated when piped) |
| `outdated` | `o`, `od` | check every repo for updates |
| `upgrade [name...]` | `up`, `u`, `update` | update everything not pinned, or only the named ones |
| `pin <name> [ref]` | `p` | freeze, optionally at another tag, branch or sha |
| `unpin <name>` | `un`, `pu` | follow updates again |
| `info <name>` | `show`, `s` | details |
| `check [dir \| repo[@ref]]` | `c`, `lint` | check a `nab.toml`: what installs on each platform, mistakes |
| `init` | | write a `nab.toml` template |
| `gc` | `clean` | delete old versions and unused caches |
| `shell-init [-w]` | `sh`, `path` | print or write the PATH line (`add` does it on its own) |

`<repo>` is `owner/repo`, `host/owner/repo`, any git URL (`git@…`, `https://gitlab.com/…`,
`file:///…`) or a local path (`./tool`).

```bash
gh nab a s00d/tool              # latest tag
gh nab a s00d/tool@main         # follow a branch
gh nab a s00d/tool@v1.2.0       # pinned tag
gh nab a s00d/suite@server-v    # latest server-v* tag
gh nab a s00d/suite -a cli      # one program of a multi-app repo
gh nab o && gh nab up           # see what's new, then update
gh nab p tool                   # keep this version
```

---

## Versions and updates

- no `@ref`: the highest semver tag (stable first, prereleases only if there's nothing else),
  or the default branch if the repo has no tags. Tags may have any prefix (`app-v2.3.1`,
  `server-v0.3.5`, `cli/1.2.0`); updates stay with the prefix they started with, so a repo
  tagging several programs doesn't mix them;
- `@prefix`: the latest tag with that prefix, e.g. `@server-v`;
- `@branch`: follows the branch, every new commit is an update;
- `@tag` / `@sha`: pinned.

Nothing runs in the background and nothing updates by itself. `gh nab outdated` asks each
repo for its refs (one `git ls-remote`, 8 in parallel) and shows what's newer;
`gh nab upgrade` installs it. Pinned programs are skipped until `unpin`.

---

## Without nab.toml

Most repos need no config: nab reads the file names of the GitHub release and takes the
one for your machine.

- **Picks by name**: OS (`darwin`, `macos`, `osx`, `linux`, `windows`, `win64`,
  `apple-darwin`, `pc-windows-msvc`, …) and arch (`amd64`, `x86_64`, `x64`, `arm64`,
  `aarch64`, `universal`, …). Files for other systems are skipped, and so are checksums,
  signatures, sources, debug symbols and other ecosystems' packages. On Apple Silicon and
  Windows on Arm an x64 build is the fallback (Rosetta, emulation).
- **Prefers** a plain program over an installer: archive → binary → disk image or
  AppImage → system installer. musl over glibc builds, MSVC over MinGW, the main program
  over side ones (`server`, `sdk`, …).
- **Installs it the way it is meant**:

| File | What nab does | Remove |
|---|---|---|
| `tar.gz` `tar.xz` `tar.bz2` `tar.zst` `zip` | unpack, link the programs into `~/.nab/bin` | unlink |
| a bare binary, `.gz`, `.AppImage` | link it as the program | unlink |
| `.app` inside a `.dmg` or an archive | copy to `/Applications` (`~/Applications` if not writable) | delete it |
| `.pkg` | `sudo installer` | delete its files, `pkgutil --forget` |
| `.msi` | `msiexec /i` | `msiexec /x` |
| `setup.exe` (NSIS, Inno, WiX, Squirrel) | run silently | its uninstaller from Apps & features |
| `.deb` / `.rpm` | `apt-get` / `dnf` (or `dpkg`, `zypper`, `rpm`) | the same, `remove` |

`gh nab check owner/repo` shows what each platform would get before you install it.

---

## nab.toml

Optional. Without it nab installs the GitHub release asset of the tag that matches your OS
and architecture (an error if the repo has none). With it a repo can do anything.
`gh nab init` writes a commented template.

```toml
title = "Tool"                     # shown by `check` and `info`
description = "Does one thing well"
bins = ["tool"]                    # default: the repo name, else every executable

[install.default]                  # GitHub release of the tag: the asset for this OS/arch

[install.darwin]                   # a regexp narrows the pick
asset = "universal"

[install.linux-arm64]              # no prebuilt asset: build from source
requires = ["go >= 1.22", "make"]  # checked first; missing ones are listed
run = ["make", "cp tool{exe} \"{prefix}/\""]

[hooks.default]
pre_install = "echo before"
post_install = "\"{prefix}/tool\" completions zsh > ~/.zfunc/_tool"
uninstall = "rm -rf ~/.tool"

[macos]
fix_sign = true                    # strip quarantine, ad-hoc sign unsigned binaries
```

### Check it

`gh nab check` reads `./nab.toml` and shows, per platform, where the files come from;
`gh nab check owner/repo[@ref]` does the same for a published tag and matches its real
GitHub release assets. Typos like `[install.macos]` (Go says `darwin`), bad `asset`
regexps and ignored keys are reported, and the exit code is 1, so it fits in CI.

```
 tool  v1.1.0
       title  Tool
       about  Does one thing well
        bins  tool
╭────────────────┬─────────┬────────────────────────────────╮
│ PLATFORM       │ SOURCE  │ FROM                           │
├────────────────┼─────────┼────────────────────────────────┤
│ darwin-arm64 ● │ release │ tool_1.1.0_darwin_arm64.tar.gz │
│ linux-amd64    │ release │ tool_1.1.0_linux_x86_64.tar.gz │
│ linux-arm64    │ build   │ $ make (+1)                    │
│ windows-amd64  │ release │ tool-1.1.0-windows-x64.zip     │
╰────────────────┴─────────┴────────────────────────────────╯
✔ nab.toml is valid
```

### Install steps

| Keys | Source |
|---|---|
| nothing or `asset` | GitHub release asset of the tag, picked by OS and arch (`asset` is a regexp) |
| `run` only | source build: commands run in a checkout of the ref (`{src}`) |
| `url` (+ optional `run`) | a file hosted outside GitHub releases, then `run` |

Downloads are unpacked by type: `tar.gz`, `tgz`, `tar`, `zip`, `dmg` (macOS); anything
else is kept as is.

`requires` lists the tools a step needs on PATH, with a version if it matters:
`"make"`, `"go >= 1.22"`, `"node < 23"`, `"python3 = 3.12"` (any 3.12.x). nab checks them
before anything is downloaded or run and, if something is missing or too old, stops with
the list of what to install:

```
✗ error: install these first, then run it again:
    go >= 1.22 (found 1.21.3)
    cmake (not found)
```

The version is read from `<tool> --version` (or `version`, `-version`). `check` shows
what this machine lacks.

Build results go to `{prefix}`; the programs found there are linked into `~/.nab/bin`
(`bins = []` links nothing).

### Platforms

Sections are picked by platform, the most specific wins: `<os>-<arch>`, `<os>`,
`unix` / `windows`, `default` (os: `darwin linux windows`, arch: `amd64 arm64`).
Commands run with `sh -c` (PowerShell on Windows); set `shell = "bash -c"` to change it.

### Hooks and variables

Hooks, per platform like install steps:

| Hook | Runs | Fails |
|---|---|---|
| `pre_install` | before anything, in `{prefix}` | install stops |
| `post_download` | on the downloaded file (`{file}`, `{asset}`), in its folder, before unpacking; in the checkout for source builds | install stops, the old version stays |
| `post_install` | after the files are in place | install stops |
| `uninstall` | on `gh nab rm` | warns, removes anyway |

Variables: `{name} {tag} {version} {sha} {os} {arch} {exe} {prefix} {src} {home}
{old_version} {repo}` (`owner/name` on GitHub), plus `{file} {asset}` in `post_download`.
Paths may contain spaces: quote them.

Checksums or signatures, if you want them:

```toml
[hooks.unix]
post_download = "curl -fsSL https://github.com/{repo}/releases/download/{tag}/checksums.txt | grep \" {asset}$\" | shasum -a 256 -c"
```

### Several programs in one repo

One `[apps.<name>]` table per program, each a full app (`bins`, `install`, `hooks`, …).
Users install only what they pick: `gh nab add owner/repo -a cli -a server`
(a menu appears when `-a` is missing).

```toml
[apps.cli.install.default]
run = ["make cli", "cp cli{exe} \"{prefix}/\""]

[apps.server.install.default]
asset = "server"
```

### Desktop apps and installers

Nothing to write: nab puts `.app` bundles, `.pkg`, `.msi`, `setup.exe`, `.deb` and `.rpm`
where they belong by itself ([see above](#without-nabtoml)). `asset` picks one when the
release has several (`asset = '\.dmg$'`). To do it your way instead, give the step a
`run` or a `post_install` hook: then nab leaves the files in `{prefix}` and your commands
place them. Hooks run in your terminal, so `sudo` and installer prompts work.

```toml
bins = []                          # nothing to link into ~/.nab/bin

[install.darwin]
asset = '\.dmg$'

[hooks.darwin]
post_install = "rm -rf ~/Applications/Tool.app && ditto \"{prefix}/Tool.app\" ~/Applications/Tool.app"
uninstall = "rm -rf ~/Applications/Tool.app"
```

---

## How it works

- `~/.nab/pkgs/<name>/<sha>/` holds each version; `~/.nab/bin` links to the current one.
  An update is built next to the old version and goes live by swapping the links, so a
  failed build or hook never breaks what works. `gc` removes the old ones.
- Repos are cached as shallow blob-less clones: reading `nab.toml` costs a few KB; the
  full tree is fetched only for source builds.
- Private GitHub repos use your `gh` login.
- macOS: downloaded binaries lose the quarantine flag and get an ad-hoc signature when
  theirs is missing (otherwise arm64 kills them).
- Windows: links are hard links; a running exe is moved aside, not overwritten.
- `NAB_HOME` moves everything from `~/.nab` elsewhere.

---

## License

[MIT](LICENSE)
