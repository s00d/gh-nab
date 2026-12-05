// Package gitx wraps the system git. Every repo is cached as a bare, shallow,
// blob-less clone: reading nab.toml costs a few KB, the full tree is fetched
// only when a package builds from source.
package gitx

import (
	"archive/tar"
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/cli/go-gh/v2/pkg/auth"
	"github.com/s00d/gh-nab/internal/resolve"
)

type cmd struct {
	repo string // -C dir, empty for none
	url  string // remote URL, used to decide on gh auth
	auth bool
}

var ghToken = sync.OnceValue(func() string {
	t, _ := auth.TokenForHost("github.com")
	return t
})

func (c cmd) command(args ...string) *exec.Cmd {
	if c.repo != "" {
		args = append([]string{"-C", c.repo}, args...)
	}
	// Windows: object paths under a deep NAB_HOME pass MAX_PATH (260).
	args = append([]string{"-c", "core.longpaths=true"}, args...)
	x := exec.Command("git", args...)
	// Never hang on a credentials prompt: nab drives git non-interactively.
	x.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if c.auth {
		// The gh token, passed through env so it never shows in `ps`.
		basic := base64.StdEncoding.EncodeToString([]byte("x-access-token:" + ghToken()))
		x.Env = append(x.Env,
			"GIT_CONFIG_COUNT=1",
			"GIT_CONFIG_KEY_0=http.https://github.com/.extraheader",
			"GIT_CONFIG_VALUE_0=AUTHORIZATION: basic "+basic,
		)
	}
	return x
}

func (c cmd) run(args ...string) (string, error) {
	var out, errb bytes.Buffer
	x := c.command(args...)
	x.Stdout, x.Stderr = &out, &errb
	if err := x.Run(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			return "", fmt.Errorf("cannot run git (is it installed?): %w", err)
		}
		return "", errors.New("git: " + strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// runRemote talks to url; a private github.com repo is retried with the gh token.
// (Not sent upfront: a stale token would break public repos too.)
func runRemote(repo, url string, args ...string) (string, error) {
	out, err := cmd{repo: repo, url: url}.run(args...)
	if err != nil && strings.HasPrefix(url, "https://github.com/") && ghToken() != "" {
		if out2, err2 := (cmd{repo: repo, url: url, auth: true}).run(args...); err2 == nil {
			return out2, nil
		}
	}
	return out, err
}

// LsRemote gets HEAD, all branches and tags in one round trip.
func LsRemote(url string) (resolve.Refs, error) {
	out, err := runRemote("", url, "ls-remote", "--symref", url)
	if err != nil {
		return resolve.Refs{}, fmt.Errorf("cannot reach %s: %w", url, err)
	}
	return resolve.ParseLsRemote(out), nil
}

// Fetch makes t.SHA present in the cached repo; full also brings every blob of its tree.
func Fetch(repo, url string, t resolve.Target, full bool) error {
	if _, err := os.Stat(filepath.Join(repo, "HEAD")); err != nil {
		if err := os.MkdirAll(repo, 0o755); err != nil {
			return err
		}
		if _, err := (cmd{}).run("init", "--bare", "-q", repo); err != nil {
			return err
		}
		if _, err := (cmd{repo: repo}).run("remote", "add", "origin", url); err != nil {
			return err
		}
	}
	if full || !HasCommit(repo, t.SHA) {
		want := t.RefName
		if want == "" {
			want = t.SHA
		}
		mode := "--filter=blob:none"
		if full {
			mode = "--refetch"
		}
		if _, err := runRemote(repo, url, "fetch", "-q", "--depth", "1", "--no-tags", mode, "origin", want); err != nil {
			return fmt.Errorf("cannot fetch %s from %s: %w", want, url, err)
		}
	}
	if !HasCommit(repo, t.SHA) {
		return fmt.Errorf("%s moved while installing (%s is gone), try again", t.Label, resolve.Short(t.SHA))
	}
	return nil
}

func HasCommit(repo, sha string) bool {
	_, err := cmd{repo: repo}.run("cat-file", "-e", sha+"^{commit}")
	return err == nil
}

// ReadFile returns path at sha; ok is false when the file is not there.
func ReadFile(repo, url, sha, path string) (string, bool, error) {
	names, err := cmd{repo: repo}.run("ls-tree", "--name-only", sha, path)
	if err != nil || strings.TrimSpace(names) == "" {
		return "", false, err
	}
	// Blob-less clone: git lazily fetches this one blob from origin.
	text, err := runRemote(repo, url, "show", sha+":"+path)
	return text, err == nil, err
}

// Checkout writes the tree of sha into dest (no .git).
func Checkout(repo, sha, dest string) error {
	x := cmd{repo: repo}.command("archive", "--format=tar", sha)
	var errb bytes.Buffer
	x.Stderr = &errb
	pipe, err := x.StdoutPipe()
	if err != nil {
		return err
	}
	if err := x.Start(); err != nil {
		return fmt.Errorf("cannot run git: %w", err)
	}
	unpackErr := untar(pipe, dest)
	_, _ = io.Copy(io.Discard, pipe)
	if err := x.Wait(); err != nil {
		return fmt.Errorf("git archive: %s", strings.TrimSpace(errb.String()))
	}
	return unpackErr
}

func untar(r io.Reader, dest string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if !filepath.IsLocal(h.Name) {
			continue
		}
		path := filepath.Join(dest, h.Name)
		switch h.Typeflag {
		case tar.TypeDir:
			err = os.MkdirAll(path, 0o755)
		case tar.TypeSymlink:
			err = os.Symlink(h.Linkname, path)
		case tar.TypeReg:
			var f *os.File
			if f, err = os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(h.Mode)&0o777|0o600); err == nil {
				_, err = io.Copy(f, tr)
				f.Close()
			}
		}
		if err != nil {
			return err
		}
	}
}
