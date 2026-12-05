# gh nab

Install anything straight from git repos. A `gh` extension: no formula repo,
no review queue, no checksums ceremony. A repo describes how it installs
(or doesn't, and nab takes its GitHub release); you install, update and pin
by tags or branches.

```bash
gh extension install s00d/gh-nab
gh nab shell-init --write          # put ~/.nab/bin on PATH once
gh nab add junegunn/fzf            # latest release asset for this OS/arch
```

### New to `gh`?

`gh` is [GitHub CLI](https://github.com/cli/cli), GitHub's official command-line tool;
nab runs as one of its extensions. You need `gh` and `git` installed:

1. Install `gh`: [installation guide](https://github.com/cli/cli#installation)
   (`brew install gh`, `winget install --id GitHub.cli`, `sudo apt install gh`, …).
2. Log in: `gh auth login` ([docs](https://cli.github.com/manual/gh_auth_login)).
   Public repos work without it, private repos and higher API limits need it.
3. Install nab: `gh extension install s00d/gh-nab`.

More: [GitHub CLI manual](https://cli.github.com/manual/),
[about extensions](https://docs.github.com/en/github-cli/github-cli/using-github-cli-extensions),
[`gh extension` commands](https://cli.github.com/manual/gh_extension).

## Commands

| command | aliases | what |
|---|---|---|
| `add <repo>[@ref]` | `a`, `i`, `install` | install; `@tag`, `@branch` or `@sha`; `-a app` for multi-app repos; `-f` reinstall |
| `remove <name>...` | `rm`, `r`, `uninstall` | uninstall (runs the `uninstall` hook) |
| `list` | `ls`, `l` | installed programs (tab-separated when piped) |
| `upgrade [name...]` | `up`, `u`, `update` | update everything not pinned |
| `outdated` | `o`, `od` | check for updates now |
| `pin <name> [ref]` | `p` | freeze, optionally at another tag/branch/sha |
| `unpin <name>` | `un`, `pu` | follow updates again |
| `info <name>` | `show`, `s` | details |
| `init` | | write a `nab.toml` template |
| `gc` | `clean` | delete old versions and unused caches |
| `shell-init [-w]` | `sh`, `path` | print or write the PATH line |

`<repo>` is `owner/repo`, `host/owner/repo` or any git URL (`git@…`, `https://gitlab.com/…`, `file:///…`).
Updating nab itself: `gh extension upgrade nab`.

## Versions

- no `@ref`: highest semver tag (stable first), or the default branch if the repo has no tags;
- `@branch`: follows the branch, every new commit is an update;
- `@tag` / `@sha`: pinned.

Every run checks for updates in the background (one `git ls-remote` per repo,
8 in parallel, at most once an hour) and shows them on the next run. Commands
never wait for the network. Settings in `~/.nab/config.toml`:

```toml
auto_update = "notify"   # off | notify | apply (update in the background)
check_interval = 3600    # seconds
```

## nab.toml

Optional. Without it nab installs the release asset of the tag that matches
your OS and architecture. With it a repo can do anything:

```toml
bins = ["tool"]                    # default: the executables found

[install.default]                  # build from source, in a checkout of the ref
run = ["make", "cp tool{exe} \"{prefix}/\""]

[install.darwin]                   # GitHub release asset, regexp narrows the pick
asset = "universal"

[install.linux-arm64]              # or any URL
url = "https://example.com/tool-{version}-{os}-{arch}.tar.gz"

[hooks.default]
pre_install = "echo before"
post_install = "\"{prefix}/tool\" completions zsh > ~/.zfunc/_tool"
uninstall = "rm -rf ~/.tool"

[macos]
fix_sign = true                    # strip quarantine, ad-hoc sign unsigned binaries
```

Sections are picked by platform, the most specific wins: `<os>-<arch>`,
`<os>`, `unix`/`windows`, `default` (os: `darwin linux windows`,
arch: `amd64 arm64`). Commands run with `sh -c` (PowerShell on Windows);
set `shell = "bash -c"` to change it.

Variables: `{name} {tag} {version} {sha} {os} {arch} {exe} {prefix} {src}
{home} {old_version}`. Paths may contain spaces: quote them.

Several programs in one repo: one `[apps.<name>]` table per program, each a
full app (`bins`, `install`, `hooks`, …). Users install only what they pick:
`gh nab add owner/repo -a cli -a server` (a menu when `-a` is missing).

## How it works

- `~/.nab/pkgs/<name>/<sha>/` holds each version; `~/.nab/bin` links to the
  current one. An update is built next to the old version and goes live by
  swapping the links, so a failed build or hook never breaks what works.
- Repos are cached as shallow blob-less clones: reading `nab.toml` costs a few
  KB; the full tree is fetched only for source builds.
- Private GitHub repos use your `gh` login.
- macOS: downloaded binaries lose the quarantine flag and get an ad-hoc
  signature when theirs is missing (otherwise arm64 kills them).
- Windows: links are hard links; a running exe is moved aside, not overwritten.
