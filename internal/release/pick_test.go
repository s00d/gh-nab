package release

import (
	"strings"
	"testing"
)

// Asset lists shaped like real releases of popular projects.
var releases = map[string][]string{
	"ripgrep": {
		"ripgrep-14.1.0-aarch64-apple-darwin.tar.gz", "ripgrep-14.1.0-aarch64-apple-darwin.tar.gz.sha256",
		"ripgrep-14.1.0-aarch64-unknown-linux-gnu.tar.gz", "ripgrep-14.1.0-arm-unknown-linux-gnueabihf.tar.gz",
		"ripgrep-14.1.0-armv7-unknown-linux-musleabi.tar.gz", "ripgrep-14.1.0-i686-pc-windows-msvc.zip",
		"ripgrep-14.1.0-i686-unknown-linux-gnu.tar.gz", "ripgrep-14.1.0-powerpc64-unknown-linux-gnu.tar.gz",
		"ripgrep-14.1.0-s390x-unknown-linux-gnu.tar.gz", "ripgrep-14.1.0-x86_64-apple-darwin.tar.gz",
		"ripgrep-14.1.0-x86_64-pc-windows-gnu.zip", "ripgrep-14.1.0-x86_64-pc-windows-msvc.zip",
		"ripgrep-14.1.0-x86_64-unknown-linux-musl.tar.gz", "ripgrep_14.1.0-1_amd64.deb",
	},
	"fzf": {
		"fzf-0.56.0-darwin_amd64.tar.gz", "fzf-0.56.0-darwin_arm64.tar.gz", "fzf-0.56.0-linux_amd64.tar.gz",
		"fzf-0.56.0-linux_arm64.tar.gz", "fzf-0.56.0-linux_armv7.tar.gz", "fzf-0.56.0-linux_loong64.tar.gz",
		"fzf-0.56.0-linux_ppc64le.tar.gz", "fzf-0.56.0-windows_amd64.zip", "fzf-0.56.0-windows_arm64.zip",
		"fzf-0.56.0-freebsd_amd64.tar.gz", "fzf-0.56.0-android_arm64.tar.gz", "fzf_0.56.0_checksums.txt",
	},
	"gh": {
		"gh_2.62.0_checksums.txt", "gh_2.62.0_linux_386.deb", "gh_2.62.0_linux_386.rpm", "gh_2.62.0_linux_386.tar.gz",
		"gh_2.62.0_linux_amd64.deb", "gh_2.62.0_linux_amd64.rpm", "gh_2.62.0_linux_amd64.tar.gz",
		"gh_2.62.0_linux_arm64.deb", "gh_2.62.0_linux_arm64.rpm", "gh_2.62.0_linux_arm64.tar.gz",
		"gh_2.62.0_linux_armv6.tar.gz", "gh_2.62.0_macOS_amd64.zip", "gh_2.62.0_macOS_arm64.zip",
		"gh_2.62.0_macOS_universal.pkg", "gh_2.62.0_windows_386.msi", "gh_2.62.0_windows_386.zip",
		"gh_2.62.0_windows_amd64.msi", "gh_2.62.0_windows_amd64.zip", "gh_2.62.0_windows_arm64.zip",
	},
	"neovim": {
		"nvim-linux64.tar.gz", "nvim-linux64.tar.gz.sha256sum", "nvim.appimage", "nvim.appimage.zsync",
		"nvim-macos-arm64.tar.gz", "nvim-macos-x86_64.tar.gz", "nvim-win64.msi", "nvim-win64.zip",
	},
	"lazygit": {
		"checksums.txt", "lazygit_0.44.1_Darwin_arm64.tar.gz", "lazygit_0.44.1_Darwin_x86_64.tar.gz",
		"lazygit_0.44.1_Linux_32-bit.tar.gz", "lazygit_0.44.1_Linux_arm64.tar.gz", "lazygit_0.44.1_Linux_armv6.tar.gz",
		"lazygit_0.44.1_Linux_x86_64.tar.gz", "lazygit_0.44.1_Windows_32-bit.zip", "lazygit_0.44.1_Windows_arm64.zip",
		"lazygit_0.44.1_Windows_x86_64.zip", "lazygit_0.44.1_freebsd_x86_64.tar.gz",
	},
	"jq": {
		"jq-1.7.1.tar.gz", "jq-1.7.1.zip", "jq-linux-amd64", "jq-linux-arm64", "jq-linux-i386", "jq-macos-amd64",
		"jq-macos-arm64", "jq-windows-amd64.exe", "jq-windows-i386.exe", "sha256sum.txt",
	},
	"vscodium": {
		"VSCodium-darwin-arm64-1.95.3.zip", "VSCodium-darwin-x64-1.95.3.zip", "VSCodium.arm64.1.95.3.dmg",
		"VSCodium.x64.1.95.3.dmg", "VSCodiumSetup-x64-1.95.3.exe", "VSCodiumUserSetup-x64-1.95.3.exe",
		"VSCodiumSetup-arm64-1.95.3.exe", "VSCodium-x64-1.95.3.msi", "VSCodium-win32-x64-1.95.3.zip",
		"VSCodium-win32-arm64-1.95.3.zip", "codium_1.95.3_amd64.deb", "codium_1.95.3_arm64.deb",
		"codium-1.95.3-el8.x86_64.rpm", "VSCodium-linux-x64-1.95.3.tar.gz", "VSCodium-linux-arm64-1.95.3.tar.gz",
		"VSCodium-1.95.3.glibc2.17-x86_64.AppImage", "VSCodium-darwin-arm64-1.95.3.zip.sha256",
	},
	"zed": {
		"zed-linux-x86_64.tar.gz", "zed-linux-aarch64.tar.gz", "Zed-aarch64.dmg", "Zed-x86_64.dmg",
		"zed-remote-server-linux-x86_64.gz", "zed-remote-server-macos-aarch64.gz", "zed-remote-server-macos-x86_64.gz",
	},
	"obsidian": {
		"Obsidian-1.7.7.dmg", "Obsidian-1.7.7.AppImage", "Obsidian-1.7.7-arm64.AppImage", "obsidian_1.7.7_amd64.deb",
		"obsidian_1.7.7_amd64.snap", "Obsidian-1.7.7.tar.gz", "Obsidian-1.7.7-arm64.tar.gz", "Obsidian.1.7.7.exe",
		"obsidian-1.7.7.asar.gz",
	},
	"windows-installers": {"Tool-Setup-1.0.0.exe", "Tool-1.0.0.msi", "Tool-1.0.0.msi.sig"},
	"mac-pkg":            {"Tool-1.0.pkg", "Tool-1.0.pkg.sha256"},
	"single":             {"tool.tar.gz"},
}

var (
	macArm   = Machine{OS: "darwin", Arch: "arm64"}
	macIntel = Machine{OS: "darwin", Arch: "amd64"}
	linux    = Machine{OS: "linux", Arch: "amd64", Deb: true}
	linuxArm = Machine{OS: "linux", Arch: "arm64", Deb: true}
	fedora   = Machine{OS: "linux", Arch: "amd64", RPM: true}
	win      = Machine{OS: "windows", Arch: "amd64"}
	winArm   = Machine{OS: "windows", Arch: "arm64"}
)

func TestPickRealReleases(t *testing.T) {
	cases := []struct {
		release string
		m       Machine
		want    string
	}{
		{"ripgrep", macArm, "ripgrep-14.1.0-aarch64-apple-darwin.tar.gz"},
		{"ripgrep", macIntel, "ripgrep-14.1.0-x86_64-apple-darwin.tar.gz"},
		{"ripgrep", linux, "ripgrep-14.1.0-x86_64-unknown-linux-musl.tar.gz"},
		{"ripgrep", linuxArm, "ripgrep-14.1.0-aarch64-unknown-linux-gnu.tar.gz"},
		{"ripgrep", win, "ripgrep-14.1.0-x86_64-pc-windows-msvc.zip"},
		{"ripgrep", winArm, "ripgrep-14.1.0-x86_64-pc-windows-msvc.zip"},

		{"fzf", macArm, "fzf-0.56.0-darwin_arm64.tar.gz"},
		{"fzf", linuxArm, "fzf-0.56.0-linux_arm64.tar.gz"},
		{"fzf", win, "fzf-0.56.0-windows_amd64.zip"},
		{"fzf", winArm, "fzf-0.56.0-windows_arm64.zip"},

		{"gh", macArm, "gh_2.62.0_macOS_arm64.zip"},
		{"gh", macIntel, "gh_2.62.0_macOS_amd64.zip"},
		{"gh", linux, "gh_2.62.0_linux_amd64.tar.gz"},
		{"gh", fedora, "gh_2.62.0_linux_amd64.tar.gz"},
		{"gh", win, "gh_2.62.0_windows_amd64.zip"},
		{"gh", winArm, "gh_2.62.0_windows_arm64.zip"},

		{"neovim", macArm, "nvim-macos-arm64.tar.gz"},
		{"neovim", linux, "nvim-linux64.tar.gz"},
		{"neovim", linuxArm, "nvim.appimage"},
		{"neovim", win, "nvim-win64.zip"},

		{"lazygit", macArm, "lazygit_0.44.1_Darwin_arm64.tar.gz"},
		{"lazygit", linux, "lazygit_0.44.1_Linux_x86_64.tar.gz"},
		{"lazygit", win, "lazygit_0.44.1_Windows_x86_64.zip"},

		{"jq", macArm, "jq-macos-arm64"},
		{"jq", linux, "jq-linux-amd64"},
		{"jq", win, "jq-windows-amd64.exe"},

		{"vscodium", macArm, "VSCodium-darwin-arm64-1.95.3.zip"},
		{"vscodium", macIntel, "VSCodium-darwin-x64-1.95.3.zip"},
		{"vscodium", linux, "VSCodium-linux-x64-1.95.3.tar.gz"},
		{"vscodium", linuxArm, "VSCodium-linux-arm64-1.95.3.tar.gz"},
		{"vscodium", win, "VSCodium-win32-x64-1.95.3.zip"},
		{"vscodium", winArm, "VSCodium-win32-arm64-1.95.3.zip"},

		{"zed", macArm, "Zed-aarch64.dmg"},
		{"zed", macIntel, "Zed-x86_64.dmg"},
		{"zed", linux, "zed-linux-x86_64.tar.gz"},
		{"zed", linuxArm, "zed-linux-aarch64.tar.gz"},

		{"obsidian", macArm, "Obsidian-1.7.7.dmg"},
		{"obsidian", linux, "Obsidian-1.7.7.AppImage"},
		{"obsidian", linuxArm, "Obsidian-1.7.7-arm64.AppImage"},
		{"obsidian", win, "Obsidian.1.7.7.exe"},

		{"windows-installers", win, "Tool-1.0.0.msi"},
		{"mac-pkg", macArm, "Tool-1.0.pkg"},
		{"single", macArm, "tool.tar.gz"},
		{"single", win, "tool.tar.gz"},
	}
	for _, c := range cases {
		var assets []Asset
		for _, n := range releases[c.release] {
			assets = append(assets, Asset{Name: n})
		}
		got, err := Pick(assets, c.m, "")
		if err != nil || got.Name != c.want {
			t.Errorf("%s on %s/%s: got %q (%v), want %q", c.release, c.m.OS, c.m.Arch, got.Name, err, c.want)
		}
	}
}

func TestPickNothingFits(t *testing.T) {
	for _, c := range []struct {
		release string
		m       Machine
	}{
		{"mac-pkg", linux},
		{"windows-installers", macArm},
		{"jq", Machine{OS: "linux", Arch: "riscv64"}},
	} {
		var assets []Asset
		for _, n := range releases[c.release] {
			assets = append(assets, Asset{Name: n})
		}
		if got, err := Pick(assets, c.m, ""); err == nil {
			t.Errorf("%s on %s/%s: picked %q, want nothing", c.release, c.m.OS, c.m.Arch, got.Name)
		}
	}
}

func TestPickPattern(t *testing.T) {
	var assets []Asset
	for _, n := range releases["vscodium"] {
		assets = append(assets, Asset{Name: n})
	}
	if got, _ := Pick(assets, macArm, `\.dmg$`); got.Name != "VSCodium.arm64.1.95.3.dmg" {
		t.Error("pattern narrows, arch still decides:", got.Name)
	}
	if got, _ := Pick(assets, win, `UserSetup`); got.Name != "VSCodiumUserSetup-x64-1.95.3.exe" {
		t.Error(got.Name)
	}
	if _, err := Pick(assets, win, `(`); err == nil || !strings.Contains(err.Error(), "bad asset pattern") {
		t.Error(err)
	}
}

func TestClassify(t *testing.T) {
	cases := map[string]Kind{
		"tool.tar.xz": Archive, "tool.tar.zst": Archive, "tool.tbz2": Archive, "tool-linux.gz": Archive,
		"Tool.dmg": DMG, "Tool.pkg": PKG, "Tool.msi": MSI, "Tool Setup 1.0.exe": Setup, "tool-installer.exe": Setup,
		"tool.exe": Binary, "tool.AppImage": AppImage, "tool_1.0_amd64.deb": Deb, "tool-1.0.x86_64.rpm": RPM,
		"tool-linux-amd64": Binary,
	}
	for name, want := range cases {
		if info, ok := Classify(name); !ok || info.Kind != want {
			t.Errorf("%s: got %v %v, want %v", name, info.Kind, ok, want)
		}
	}
	for _, junk := range []string{"checksums.txt", "tool.tar.gz.sha256", "tool.sig", "tool-1.0-source.tar.gz",
		"tool_1.0_amd64.snap", "tool.vsix", "install.sh", "tool.pdb", "tool-src.zip", "SHA256SUMS", "tool.7z"} {
		if info, ok := Classify(junk); ok {
			t.Errorf("%s must be skipped, got %v", junk, info.Kind)
		}
	}
}
