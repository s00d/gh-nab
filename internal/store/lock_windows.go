//go:build windows

package store

import (
	"os"

	"golang.org/x/sys/windows"
)

func lock(f *os.File, flags uint32) error {
	var ol windows.Overlapped
	return windows.LockFileEx(windows.Handle(f.Fd()), flags, 0, 1, 0, &ol)
}

func tryLock(f *os.File) bool {
	return lock(f, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY) == nil
}

func lockWait(f *os.File) error { return lock(f, windows.LOCKFILE_EXCLUSIVE_LOCK) }
