// Package store owns everything nab keeps on disk: the directory layout,
// state.toml (what is installed) and cache.toml (last update check).
package store

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

const (
	// Manifest is the file a repo ships to describe its installation.
	Manifest = "nab.toml"
	// ManifestCopy is kept inside the install dir, for the uninstall hook.
	ManifestCopy = ".nab.toml"
)

// Paths is the directory layout under NAB_HOME (default ~/.nab).
type Paths struct{ Home string }

func PathsFromEnv() (Paths, error) {
	if h := os.Getenv("NAB_HOME"); h != "" {
		return Paths{Home: h}, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	return Paths{Home: filepath.Join(home, ".nab")}, nil
}

func (p Paths) Bin() string                { return filepath.Join(p.Home, "bin") }
func (p Paths) Pkgs() string               { return filepath.Join(p.Home, "pkgs") }
func (p Paths) PkgRoot(name string) string { return filepath.Join(p.Pkgs(), name) }
func (p Paths) Repos() string              { return filepath.Join(p.Home, "repos") }
func (p Paths) Repo(url string) string     { return filepath.Join(p.Repos(), RepoDirName(url)) }
func (p Paths) Build(name string) string   { return filepath.Join(p.Home, "build", name) }
func (p Paths) StateFile() string          { return filepath.Join(p.Home, "state.toml") }
func (p Paths) CacheFile() string          { return filepath.Join(p.Home, "cache.toml") }
func (p Paths) StateLock() string          { return filepath.Join(p.Home, "state.lock") }

// Prefix is the install dir of one version: pkgs/<name>/<sha12>.
func (p Paths) Prefix(name, sha string) string {
	return filepath.Join(p.PkgRoot(name), sha[:min(12, len(sha))])
}

// RepoDirName turns a git URL into a safe directory name, kept short
// (Windows paths stop at 260 chars): a long one keeps its tail plus a hash.
func RepoDirName(url string) string {
	var b strings.Builder
	for _, r := range url {
		if r < 128 && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '.') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	name := b.String()
	if len(name) > 48 {
		sum := sha256.Sum256([]byte(url))
		name = name[len(name)-40:] + "-" + hex.EncodeToString(sum[:4])
	}
	return name + ".git"
}
