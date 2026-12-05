package store

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
)

// Load reads a TOML file into v; a missing file leaves v as it is.
func Load(path string, v any) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := toml.Decode(string(data), v); err != nil {
		return fmt.Errorf("cannot parse %s: %w", path, err)
	}
	return nil
}

// Save writes v atomically: temp file + rename.
func Save(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(v); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func LoadState(p Paths) (State, error) {
	s := State{Pkgs: map[string]Pkg{}}
	err := Load(p.StateFile(), &s)
	if s.Pkgs == nil {
		s.Pkgs = map[string]Pkg{}
	}
	return s, err
}

func LoadCache(p Paths) (Cache, error) {
	c := Cache{Outdated: map[string]string{}}
	err := Load(p.CacheFile(), &c)
	if c.Outdated == nil {
		c.Outdated = map[string]string{}
	}
	return c, err
}

func LoadConfig(p Paths) (Config, error) {
	c := DefaultConfig()
	return c, Load(p.ConfigFile(), &c)
}

func Now() int64 { return time.Now().Unix() }

// Store is the single owner of state + cache while a command changes them.
// It holds an OS file lock, so concurrent nab processes take turns.
type Store struct {
	Paths Paths
	State State
	Cache Cache
	lock  *os.File
}

// Open takes the state lock (calling onWait first if someone else holds it).
func Open(p Paths, onWait func()) (*Store, error) {
	if err := os.MkdirAll(p.Home, 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(p.StateLock(), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if !tryLock(f) {
		if onWait != nil {
			onWait()
		}
		if err := lockWait(f); err != nil {
			f.Close()
			return nil, err
		}
	}
	s := &Store{Paths: p, lock: f}
	if s.State, err = LoadState(p); err == nil {
		s.Cache, err = LoadCache(p)
	}
	if err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Save() error {
	if err := Save(s.Paths.StateFile(), s.State); err != nil {
		return err
	}
	return Save(s.Paths.CacheFile(), s.Cache)
}

// Close releases the lock (the OS also does it if the process dies).
func (s *Store) Close() error { return s.lock.Close() }

// TryLockFile takes an exclusive lock on path without waiting.
// The returned file must stay open for as long as the lock is needed.
func TryLockFile(path string) (*os.File, bool) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, false
	}
	if !tryLock(f) {
		f.Close()
		return nil, false
	}
	return f, true
}
