package release

import (
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/s00d/gh-nab/internal/platform"
)

// Machine is the platform an asset is picked for.
type Machine struct {
	OS, Arch string
	Deb, RPM bool // the system installs .deb / .rpm packages
}

// Here is this machine.
func Here() Machine {
	_, deb := exec.LookPath("dpkg")
	_, rpm := exec.LookPath("rpm")
	return Machine{OS: platform.OS, Arch: platform.Arch, Deb: deb == nil, RPM: rpm == nil && deb != nil}
}

// kindRank: per OS, what to prefer. A plain program beats an image, an image
// beats an installer that changes the system. 0: never on this OS.
func (m Machine) kindRank(k Kind) int {
	switch k {
	case Archive:
		return 6
	case Binary:
		return 5
	}
	switch m.OS {
	case "darwin":
		return map[Kind]int{DMG: 4, PKG: 3}[k]
	case "windows":
		return map[Kind]int{MSI: 4, Setup: 3}[k]
	case "linux":
		switch {
		case k == AppImage:
			return 4
		case k == Deb && m.Deb, k == RPM && m.RPM:
			return 3
		}
	}
	return 0
}

// score rates an asset for m; ok is false when it can't work there.
// namedOS: some asset of the release names an OS, so an unnamed one is
// most likely not a program (sources, docs) and is skipped.
func (m Machine) score(name string, info Info, namedOS bool) (int, bool) {
	osKnown := len(info.OS) > 0
	if osKnown && !slices.Contains(info.OS, m.OS) || !osKnown && namedOS {
		return 0, false
	}
	rank := m.kindRank(info.Kind)
	if rank == 0 || m.OS == "windows" && info.Kind == Binary && !info.Exe {
		return 0, false
	}
	native, archKnown := 1, len(info.Arch) > 0
	switch {
	case info.Universal && m.OS == "darwin":
		archKnown = true
	case !archKnown, slices.Contains(info.Arch, m.Arch):
	case m.Arch == "arm64" && slices.Contains(info.Arch, "amd64") && m.OS != "linux":
		native = 0 // Rosetta 2, Windows on Arm emulation
	default:
		return 0, false
	}
	bonus := 0
	switch {
	case m.OS != "linux":
	case info.Libc == "musl":
		bonus += 2 // static: runs on any distro
	case info.Libc == "gnu":
		bonus++
	}
	if info.MSVC {
		bonus++
	}
	n := strings.ToLower(name)
	if m.OS != "windows" && (strings.HasSuffix(n, ".tar.gz") || strings.HasSuffix(n, ".tgz") || strings.HasSuffix(n, ".tar.xz")) ||
		m.OS == "windows" && strings.HasSuffix(n, ".zip") {
		bonus++
	}
	return native*1_000_000 + b2i(osKnown)*100_000 + b2i(archKnown)*10_000 + b2i(!info.Side)*1_000 + rank*100 + bonus, true
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Pick chooses the asset to install on m. pattern, a regexp from nab.toml,
// narrows the candidates first.
func Pick(assets []Asset, m Machine, pattern string) (Asset, error) {
	var re *regexp.Regexp
	if pattern != "" {
		var err error
		if re, err = regexp.Compile(pattern); err != nil {
			return Asset{}, fmt.Errorf("bad asset pattern %q: %w", pattern, err)
		}
	}
	type candidate struct {
		a     Asset
		info  Info
		score int
	}
	var all []candidate
	namedOS := false
	for _, a := range assets {
		if re != nil && !re.MatchString(a.Name) {
			continue
		}
		if info, ok := Classify(a.Name); ok {
			all = append(all, candidate{a: a, info: info})
			namedOS = namedOS || len(info.OS) > 0
		}
	}
	inferArch(all, func(c *candidate) (string, *Info) { return c.a.Name, &c.info })
	var fit []candidate
	for _, c := range all {
		if s, ok := m.score(c.a.Name, c.info, namedOS); ok {
			c.score = s
			fit = append(fit, c)
		}
	}
	if len(fit) == 0 {
		names := make([]string, len(assets))
		for i, a := range assets {
			names[i] = a.Name
		}
		where := "among: " + strings.Join(names, ", ")
		if len(assets) == 0 {
			where = "(the release has no files)"
		}
		hint := "set `asset = \"regexp\"` in nab.toml"
		if re != nil {
			hint = "the asset pattern " + pattern + " matched none that fits"
		}
		return Asset{}, fmt.Errorf("no release asset for %s/%s %s (%s)", m.OS, m.Arch, where, hint)
	}
	sort.SliceStable(fit, func(i, j int) bool {
		if fit[i].score != fit[j].score {
			return fit[i].score > fit[j].score
		}
		return fit[i].a.Name < fit[j].a.Name
	})
	return fit[0].a, nil
}

var archToken = regexp.MustCompile(`[-_. ]?(amd64|x64|arm64|386|i686|armv7\w*|universal)`)

// inferArch: builders (electron-builder and alike) name the default x64
// build without an arch and the others with one: Tool.AppImage next to
// Tool-arm64.AppImage. An unnamed file with a named sibling is the x64 one.
func inferArch[T any](list []T, get func(*T) (string, *Info)) {
	stems := map[string]bool{}
	for i := range list {
		name, info := get(&list[i])
		if len(info.Arch) > 0 {
			stems[archToken.ReplaceAllString(normalize(name), "")] = true
		}
	}
	for i := range list {
		name, info := get(&list[i])
		if len(info.Arch) == 0 && !info.Universal && stems[normalize(name)] {
			info.Arch = []string{"amd64"}
		}
	}
}
