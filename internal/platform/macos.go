package platform

import (
	"bytes"
	"io"
	"os"
	"os/exec"
)

var machoMagic = [][]byte{
	{0xcf, 0xfa, 0xed, 0xfe}, {0xce, 0xfa, 0xed, 0xfe},
	{0xfe, 0xed, 0xfa, 0xcf}, {0xfe, 0xed, 0xfa, 0xce},
	{0xca, 0xfe, 0xba, 0xbe},
}

func isMachO(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, 4)
	if _, err := io.ReadFull(f, head); err != nil {
		return false
	}
	for _, m := range machoMagic {
		if bytes.Equal(head, m) {
			return true
		}
	}
	return false
}

func quiet(name string, args ...string) bool { return exec.Command(name, args...).Run() == nil }

// FixMacOS drops the quarantine flag under prefix and ad-hoc signs Mach-O
// binaries whose signature is missing or broken (arm64 kills those with
// "Killed: 9"). Returns the binaries it signed.
func FixMacOS(prefix string, bins []string) []string {
	if OS != "darwin" {
		return nil
	}
	quiet("xattr", "-dr", "com.apple.quarantine", prefix)
	var signed []string
	for _, b := range bins {
		if isMachO(b) && !quiet("codesign", "-v", b) && quiet("codesign", "--force", "-s", "-", b) {
			signed = append(signed, b)
		}
	}
	return signed
}
