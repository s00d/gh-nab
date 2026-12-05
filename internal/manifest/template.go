package manifest

import "strings"

const template = `# nab.toml: how to install this repo with ` + "`gh nab add OWNER/NAME`" + `
# Without this file nab installs the GitHub release asset that fits the machine.
# Check it with "gh nab check": what installs on each platform, and mistakes.
# name = "NAME"           # default: repo name
title = "NAME"
description = "What NAME does, in one line"
bins = ["NAME"]           # files to put on PATH (default: NAME, else every executable)

# The most specific section wins: <os>-<arch>, <os>, unix | windows, default.
# os: darwin linux windows   arch: amd64 arm64
# Vars: {name} {tag} {version} {sha} {os} {arch} {exe} {prefix} {src} {home} {old_version}
# Paths may contain spaces: always quote them, e.g. "{prefix}/bin".

# GitHub release of the tag: the asset that fits os/arch goes into {prefix}.
[install.default]
# asset = "universal"   # regexp, narrows the pick

# No prebuilt asset for a platform? Build from source: commands run in {src}
# (a checkout of the ref), results go to {prefix}.
# [install.linux-arm64]
# requires = ["make", "cc"]   # tools it needs, e.g. "go >= 1.22": checked first
# run = ["make", "cp NAME{exe} \"{prefix}/\""]

[hooks.default]
# pre_install = "echo before"
# post_download = "echo check {file}"   # fails: the install stops, nothing changes
# post_install = "echo after"
# uninstall = "echo bye"

[macos]
fix_sign = true   # strip quarantine + ad-hoc sign unsigned binaries

# Several apps in one repo? Replace everything above with [apps.<name>] tables,
# each one a full app; users install only what they pick: gh nab add OWNER/NAME -a cli
# [apps.cli]
# bins = ["NAME"]
# [apps.cli.install.default]
# asset = "NAME-cli"
# [apps.server.install.default]
# run = ["make server", "cp server{exe} \"{prefix}/\""]
`

// Template is a starter nab.toml for a repo called name.
func Template(name string) string { return strings.ReplaceAll(template, "NAME", name) }
