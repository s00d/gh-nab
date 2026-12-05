package manifest

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var (
	goos = []string{"aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js",
		"linux", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows"}
	goarch = []string{"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le",
		"mipsle", "ppc64", "ppc64le", "riscv64", "s390x", "wasm"}
	// Names people write instead of Go's.
	aliases = map[string]string{
		"macos": "darwin", "mac": "darwin", "osx": "darwin", "apple": "darwin",
		"win": "windows", "win32": "windows", "win64": "windows",
		"x86_64": "amd64", "x64": "amd64", "aarch64": "arm64", "x86": "386", "i386": "386",
	}
)

// Lint reports what parses but can't work as meant: a section key no
// platform will ever match, an asset pattern that isn't a regexp, a url that
// makes asset pointless. Each entry names its TOML path.
func (m *Manifest) Lint() []string {
	if len(m.Apps) == 0 {
		return m.App.lint("")
	}
	var out []string
	for _, name := range m.AppNames() {
		out = append(out, m.Apps[name].lint("apps."+name+".")...)
	}
	return out
}

func (a App) lint(at string) []string {
	var out []string
	for _, k := range sortedKeys(a.Install) {
		if msg := badKey(k); msg != "" {
			out = append(out, fmt.Sprintf("[%sinstall.%s]: %s", at, k, msg))
		}
		s := a.Install[k]
		if s.Asset != "" {
			if _, err := regexp.Compile(s.Asset); err != nil {
				out = append(out, fmt.Sprintf("[%sinstall.%s] asset is not a regexp: %v", at, k, err))
			}
			if s.URL != "" {
				out = append(out, fmt.Sprintf("[%sinstall.%s]: url is set, so asset is ignored", at, k))
			}
		}
		for _, r := range s.Requires {
			if _, err := ParseRequire(r); err != nil {
				out = append(out, fmt.Sprintf("[%sinstall.%s] %v", at, k, err))
			}
		}
		for i, c := range s.Run {
			if strings.TrimSpace(c) == "" {
				out = append(out, fmt.Sprintf("[%sinstall.%s] run[%d] is empty", at, k, i))
			}
		}
	}
	for _, k := range sortedKeys(a.Hooks) {
		if msg := badKey(k); msg != "" {
			out = append(out, fmt.Sprintf("[%shooks.%s]: %s", at, k, msg))
		}
	}
	return out
}

// badKey explains why a section key never matches, or returns "".
func badKey(k string) string {
	if k == "default" || k == "unix" || k == "windows" {
		return ""
	}
	os, arch, hasArch := strings.Cut(k, "-")
	okOS, okArch := slices.Contains(goos, os), !hasArch || slices.Contains(goarch, arch)
	if okOS && okArch {
		return ""
	}
	fix := func(s string) string {
		if v, ok := aliases[s]; ok {
			return v
		}
		return s
	}
	want := fix(os)
	if hasArch {
		want += "-" + fix(arch)
	}
	if want != k && badKey(want) == "" {
		return fmt.Sprintf("unknown platform, did you mean %q?", want)
	}
	return "unknown platform (use default, unix, windows, <os> or <os>-<arch> with Go names: darwin, linux, amd64, arm64…)"
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
