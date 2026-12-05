//go:build !darwin

package fetch

import "errors"

func undmg(string, string) error { return errors.New(".dmg images open only on macOS") }
