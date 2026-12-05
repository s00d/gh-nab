// Package fetch downloads release assets and unpacks them.
package fetch

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Progress is told how many bytes arrived so far and the total (-1 if unknown).
type Progress func(done, total int64)

var client = &http.Client{Timeout: 30 * time.Minute}

// localPath turns a file:// URL path into an OS path: "/C:/x" is C:\x on Windows.
func localPath(p string) string {
	p = filepath.FromSlash(p)
	if len(p) > 2 && p[0] == filepath.Separator && p[2] == ':' {
		p = p[1:]
	}
	return p
}

// Download saves url to dest. file:// URLs are copied (handy for local repos and tests).
func Download(url, dest string, progress Progress) error {
	var body io.Reader
	total := int64(-1)
	if path, ok := strings.CutPrefix(url, "file://"); ok {
		f, err := os.Open(localPath(path))
		if err != nil {
			return err
		}
		defer f.Close()
		if st, err := f.Stat(); err == nil {
			total = st.Size()
		}
		body = f
	} else {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "gh-nab")
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("cannot download %s: %w", url, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("cannot download %s: %s", url, resp.Status)
		}
		total = resp.ContentLength
		body = resp.Body
	}
	if err := Save(body, total, dest, progress); err != nil {
		return fmt.Errorf("download of %s broke: %w", url, err)
	}
	return nil
}

// Save streams r into dest, reporting progress (total < 0 when unknown).
func Save(r io.Reader, total int64, dest string, progress Progress) error {
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, &counter{r: r, total: total, fn: progress})
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}

type counter struct {
	r     io.Reader
	done  int64
	total int64
	fn    Progress
}

func (c *counter) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.done += int64(n)
	if c.fn != nil {
		c.fn(c.done, c.total)
	}
	return n, err
}
