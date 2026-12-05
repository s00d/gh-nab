package platform

import (
	"context"
	"os/exec"
	"regexp"
	"time"
)

// HasTool tells whether a command is on PATH.
func HasTool(tool string) bool {
	_, err := exec.LookPath(tool)
	return err == nil
}

var hasNumber = regexp.MustCompile(`\d+\.\d+`)

// ToolVersion returns what a tool prints about its version: `--version`,
// else `version` (go), else `-version` (java prints to stderr). "" if
// none of them says.
func ToolVersion(tool string) string {
	for _, arg := range []string{"--version", "version", "-version"} {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		out, _ := exec.CommandContext(ctx, tool, arg).CombinedOutput() // stdin: none, so nothing waits on it
		cancel()
		if hasNumber.Match(out) {
			return string(out)
		}
	}
	return ""
}
