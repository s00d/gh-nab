package release

import (
	"regexp"
	"slices"
	"strings"
)

// Kind is what an asset is, judged by its name.
type Kind string

const (
	Archive  Kind = "archive"  // tar.*, zip, a single .gz/.bz2: programs or an .app inside
	Binary   Kind = "binary"   // the program itself
	DMG      Kind = "dmg"      // macOS disk image, usually an .app
	PKG      Kind = "pkg"      // macOS installer package
	MSI      Kind = "msi"      // Windows Installer package
	Setup    Kind = "setup"    // Windows setup.exe (NSIS, Inno, Squirrel…)
	AppImage Kind = "appimage" // Linux self-contained program
	Deb      Kind = "deb"      // Debian/Ubuntu package
	RPM      Kind = "rpm"      // Fedora/RHEL/SUSE package
)

// Installer: the file installs itself into the system instead of being run from {prefix}.
func (k Kind) Installer() bool {
	switch k {
	case PKG, MSI, Setup, Deb, RPM:
		return true
	}
	return false
}

// kindOS: kinds that exist on one OS only.
var kindOS = map[Kind]string{DMG: "darwin", PKG: "darwin", MSI: "windows", Setup: "windows", AppImage: "linux", Deb: "linux", RPM: "linux"}

// Info is what an asset's name tells.
type Info struct {
	Kind      Kind
	OS        []string // named in the file name or implied by the kind
	Arch      []string // named in the file name
	Universal bool     // a macOS build for every arch
	Libc      string   // "musl" or "gnu" when named (Linux)
	MSVC      bool     // Windows MSVC build (preferred over MinGW)
	Exe       bool     // ends with .exe
	Side      bool     // a side program (server, sdk, plugin…), not the main one
}

var (
	extKinds = []struct {
		ext  string
		kind Kind
	}{
		{".tar.gz", Archive}, {".tgz", Archive}, {".tar.xz", Archive}, {".txz", Archive},
		{".tar.bz2", Archive}, {".tbz", Archive}, {".tbz2", Archive}, {".tar.zst", Archive},
		{".tzst", Archive}, {".tar", Archive}, {".zip", Archive}, {".gz", Archive}, {".bz2", Archive},
		{".dmg", DMG}, {".pkg", PKG}, {".msi", MSI}, {".appimage", AppImage}, {".deb", Deb}, {".rpm", RPM},
	}
	// Never the program: checksums, signatures, metadata, debug info, other
	// ecosystems' packages, scripts, formats nab can't open.
	junkExt   = regexp.MustCompile(`\.(sha\d*|sha\d*sum|md5|sig|asc|pem|crt|cert|key|pub|sbom|spdx|cdx|json|jsonl|txt|md|rst|html|yml|yaml|xml|toml|pdb|dsym|sym|debug|map|zsync|blockmap|whl|jar|vsix|nupkg|crx|xpi|apk|aab|ipa|snap|flatpak|flatpakref|sh|ps1|bat|cmd|7z|rar|lz|lzma|xz|zst|xar|cab|patch|diff|pdf|png|svg|ico)$`)
	junkName  = regexp.MustCompile(`(^|[^a-z0-9])(checksums?|sha\d+sums?|source|src|sources|debug|dbg|dbgsym|symbols|sbom|provenance|attestation|license|readme|changelog|manifest|docs?|headers|devel|dev)([^a-z0-9]|$)`)
	setupName = regexp.MustCompile(`(^|[^a-z0-9])(setup|installer|install)|setup[^a-z]|usersetup|systemsetup`)

	osWords = map[string][]string{
		"darwin":  {"darwin", "macos", "mac", "osx", "apple", "mac-?os-?x"},
		"linux":   {"linux", "ubuntu", "debian", "fedora", "el\\d", "manylinux\\w*", "musllinux\\w*"},
		"windows": {"windows", "win", "win32", "win64", "pc-windows", "mingw\\w*", "msvc", "msys\\w*"},
	}
	otherOS = []string{"freebsd", "openbsd", "netbsd", "dragonfly(bsd)?", "solaris", "illumos", "sunos",
		"android", "ios", "aix", "plan9", "wasm", "wasi\\w*", "haiku", "zos"}
	archWords = map[string][]string{
		"amd64": {"amd64", "x64", "64bit", "x86-64", "intel", "win64"},
		"arm64": {"arm64", "armv8\\w*", "apple-?silicon", "m1"},
	}
	otherArch = []string{"386", "i386", "i486", "i586", "i686", "x86", "ia32", "32bit", "x32", "arm", "armv5\\w*",
		"armv6\\w*", "armv7\\w*", "armhf", "armel", "arm32", "riscv64", "riscv", "ppc64le", "ppc64", "ppc", "powerpc\\w*", "s390x",
		"mips\\w*", "loong64", "loongarch64", "sparc\\w*"}
)

func word(alts ...string) *regexp.Regexp {
	return regexp.MustCompile(`(^|[^a-z0-9])(` + strings.Join(alts, "|") + `)([^a-z0-9]|$)`)
}

var (
	osRe        = map[string]*regexp.Regexp{}
	archRe      = map[string]*regexp.Regexp{}
	otherOSRe   = word(otherOS...)
	otherArchRe = word(otherArch...)
	universalRe = word("universal", "universal2", "fat")
	muslRe      = word("musl", "musllinux\\w*", "static")
	gnuRe       = word("gnu", "glibc", "manylinux\\w*")
	msvcRe      = word("msvc")
	// Side programs shipped next to the main one: picked only when nothing else fits.
	sideRe = word("server", "remote", "agent", "daemon", "sdk", "lib", "libs", "plugin", "plugins", "extension",
		"headless", "nightly", "test", "tests", "bench", "example", "examples", "minimal", "portable-?data")
)

func init() {
	for k, v := range osWords {
		osRe[k] = word(v...)
	}
	for k, v := range archWords {
		archRe[k] = word(v...)
	}
}

// normalize lowercases a name and rewrites the spellings that would trip
// word matching: "x86_64" must not read as 32-bit "x86".
var normalizer = strings.NewReplacer("x86_64", "amd64", "x86-64", "amd64", "x86.64", "amd64", "aarch64", "arm64",
	"apple-darwin", "darwin", "universal2", "universal", "linux64", "linux-amd64", "linux32", "linux-386",
	"64-bit", "amd64", "32-bit", "386", "x86_32", "386")

func normalize(name string) string { return normalizer.Replace(strings.ToLower(name)) }

// Classify reads an asset name. ok is false for files that are never the
// program (checksums, sources, debug symbols, other ecosystems' packages).
func Classify(name string) (Info, bool) {
	n := normalize(name)
	var info Info
	info.Kind = Binary
	for _, e := range extKinds {
		if strings.HasSuffix(n, e.ext) {
			info.Kind = e.kind
			break
		}
	}
	if info.Kind == Binary {
		switch {
		case strings.HasSuffix(n, ".exe"):
			info.Exe = true
			if setupName.MatchString(strings.TrimSuffix(n, ".exe")) {
				info.Kind = Setup
			}
			info.OS = []string{"windows"}
		case junkExt.MatchString(n):
			return info, false
		}
	}
	if junkName.MatchString(n) && info.Kind != Setup {
		return info, false
	}
	if os, ok := kindOS[info.Kind]; ok {
		info.OS = []string{os}
	}
	for _, os := range []string{"darwin", "linux", "windows"} {
		if osRe[os].MatchString(n) && !slices.Contains(info.OS, os) {
			info.OS = append(info.OS, os)
		}
	}
	if otherOSRe.MatchString(n) && len(info.OS) == 0 {
		info.OS = []string{"other"}
	}
	for _, a := range []string{"amd64", "arm64"} {
		if archRe[a].MatchString(n) {
			info.Arch = append(info.Arch, a)
		}
	}
	if len(info.Arch) == 0 && otherArchRe.MatchString(n) {
		info.Arch = []string{"other"}
	}
	info.Universal = universalRe.MatchString(n)
	switch {
	case muslRe.MatchString(n):
		info.Libc = "musl"
	case gnuRe.MatchString(n):
		info.Libc = "gnu"
	}
	info.MSVC = msvcRe.MatchString(n)
	info.Side = sideRe.MatchString(n)
	return info, true
}
