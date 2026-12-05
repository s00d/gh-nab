// Package check finds updates: parallel ls-remote, and the detached
// background run that keeps cache.toml fresh so commands never wait for the network.
package check

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"sync"

	"github.com/s00d/gh-nab/internal/gitx"
	"github.com/s00d/gh-nab/internal/install"
	"github.com/s00d/gh-nab/internal/platform"
	"github.com/s00d/gh-nab/internal/resolve"
	"github.com/s00d/gh-nab/internal/store"
	"github.com/s00d/gh-nab/internal/ui"
)

const workers = 8

type Found struct {
	Name   string
	Refs   resolve.Refs
	Target resolve.Target
}

type Failure struct {
	Name string
	Err  error
}

// Outdated checks every unpinned package (or only those in `only`),
// one ls-remote per repo, up to 8 at a time.
func Outdated(pkgs map[string]store.Pkg, only []string) ([]Found, []Failure) {
	var names []string
	for n, p := range pkgs {
		if !p.Pinned && (len(only) == 0 || contains(only, n)) {
			names = append(names, n)
		}
	}
	type result struct {
		f   *Found
		err error
		n   string
	}
	jobs, results := make(chan string), make(chan result)
	var wg sync.WaitGroup
	for range min(workers, len(names)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range jobs {
				p := pkgs[n]
				refs, err := gitx.LsRemote(p.URL)
				if err != nil {
					results <- result{n: n, err: err}
					continue
				}
				t, ok := resolve.Resolve(refs, p.Track)
				switch {
				case !ok:
					results <- result{n: n, err: fmt.Errorf("%s is gone from %s", p.Track, p.URL)}
				case t.SHA != p.SHA:
					results <- result{n: n, f: &Found{Name: n, Refs: refs, Target: t}}
				default:
					results <- result{n: n}
				}
			}
		}()
	}
	go func() {
		for _, n := range names {
			jobs <- n
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()
	var found []Found
	var failed []Failure
	for r := range results {
		if r.err != nil {
			failed = append(failed, Failure{r.n, r.err})
		} else if r.f != nil {
			found = append(found, *r.f)
		}
	}
	sort.Slice(found, func(i, j int) bool { return found[i].Name < found[j].Name })
	sort.Slice(failed, func(i, j int) bool { return failed[i].Name < failed[j].Name })
	return found, failed
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func CacheMap(found []Found) map[string]string {
	m := map[string]string{}
	for _, f := range found {
		m[f.Name] = f.Target.Label
	}
	return m
}

// OnStartup runs before every command: spawns a background check when the
// cache is stale and shows the banner from the cache. Two small file reads.
func OnStartup(paths store.Paths, banner bool) {
	platform.CleanupOld(paths.Bin())
	if os.Getenv("NAB_NO_CHECK") != "" {
		return
	}
	if _, err := os.Stat(paths.StateFile()); err != nil {
		return
	}
	cfg, _ := store.LoadConfig(paths)
	if cfg.AutoUpdate == store.AutoOff {
		return
	}
	cache, _ := store.LoadCache(paths)
	if store.Now()-cache.CheckedAt > cfg.CheckInterval {
		spawn(paths)
	}
	if banner && cfg.AutoUpdate == store.AutoNotify && len(cache.Outdated) > 0 {
		ui.Banner(cache.Outdated, "gh nab up")
	}
}

func spawn(paths store.Paths) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	log, err := os.Create(paths.CheckLog())
	if err != nil {
		return
	}
	defer log.Close()
	cmd := exec.Command(exe, "__check")
	cmd.Stdout, cmd.Stderr = log, log
	platform.Detach(cmd)
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}

// Background is `gh nab __check`: one at a time, output goes to check.log.
func Background(paths store.Paths) error {
	lock, ok := store.TryLockFile(paths.CheckLock())
	if !ok {
		return nil
	}
	defer lock.Close()
	cfg, err := store.LoadConfig(paths)
	if err != nil {
		return err
	}
	state, err := store.LoadState(paths)
	if err != nil {
		return err
	}
	found, failed := Outdated(state.Pkgs, nil)
	for _, f := range failed {
		fmt.Fprintf(os.Stderr, "%s: %v\n", f.Name, f.Err)
	}
	st, err := store.Open(paths, nil)
	if err != nil {
		return err
	}
	defer st.Close()
	st.Cache.CheckedAt = store.Now()
	st.Cache.Outdated = CacheMap(found)
	if err := st.Save(); err != nil {
		return err
	}
	if cfg.AutoUpdate != store.AutoApply {
		return nil
	}
	for _, f := range found {
		p, ok := st.State.Pkgs[f.Name]
		if !ok || p.Pinned {
			continue
		}
		refs := f.Refs
		o, err := install.Install(st, install.Request{URL: p.URL, App: p.App, Track: p.Track}, &refs)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", f.Name, err)
		} else {
			fmt.Fprintln(os.Stderr, o)
		}
	}
	return nil
}
