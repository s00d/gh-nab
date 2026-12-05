// Package check finds updates on demand: one ls-remote per repo, 8 in parallel.
// Nothing runs in the background; `outdated` and `upgrade` call it.
package check

import (
	"fmt"
	"sort"
	"sync"

	"github.com/s00d/gh-nab/internal/gitx"
	"github.com/s00d/gh-nab/internal/resolve"
	"github.com/s00d/gh-nab/internal/store"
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
