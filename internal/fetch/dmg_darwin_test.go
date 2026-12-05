package fetch

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestUnpackDMGCopiesVisibleEntries(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	os.MkdirAll(filepath.Join(src, "Tool.app", "Contents"), 0o755)
	os.WriteFile(filepath.Join(src, "Tool.app", "Contents", "Info.plist"), []byte("x"), 0o644)
	os.Symlink("/Applications", filepath.Join(src, "Applications"))
	img := filepath.Join(dir, "tool.dmg")
	if out, err := exec.Command("hdiutil", "create", "-quiet", "-fs", "HFS+", "-srcfolder", src, "-volname", "Tool", img).CombinedOutput(); err != nil {
		t.Fatalf("hdiutil create: %v %s", err, out)
	}
	dest := filepath.Join(dir, "out")
	os.MkdirAll(dest, 0o755)
	if err := Unpack(img, "Tool-1.0.dmg", dest, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "Tool.app", "Contents", "Info.plist")); err != nil {
		t.Fatal("app not copied:", err)
	}
	if _, err := os.Lstat(filepath.Join(dest, "Applications")); err == nil {
		t.Fatal("the /Applications shortcut must stay behind")
	}
	if _, err := os.Stat(img); err == nil {
		t.Fatal("the image must be removed after unpacking")
	}
}
