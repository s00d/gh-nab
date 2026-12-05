package fetch

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestUnpackFormats(t *testing.T) {
	dir := t.TempDir()

	var tgz bytes.Buffer
	gz := gzip.NewWriter(&tgz)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "pkg/tool", Mode: 0o755, Size: 2, Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte("hi"))
	tw.Close()
	gz.Close()

	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, _ := zw.Create("z/tool.exe")
	_, _ = w.Write([]byte("zz"))
	zw.Close()

	cases := map[string][]byte{"a.tar.gz": tgz.Bytes(), "b.zip": zb.Bytes(), "raw-tool": []byte("bin")}
	want := map[string]string{"a.tar.gz": "pkg/tool", "b.zip": "z/tool.exe", "raw-tool": "raw-tool"}
	for name, data := range cases {
		out := filepath.Join(dir, name+"-out")
		os.MkdirAll(out, 0o755)
		src := filepath.Join(dir, name)
		os.WriteFile(src, data, 0o644)
		if err := Unpack(src, name, out, ""); err != nil {
			t.Fatal(name, err)
		}
		if _, err := os.Stat(filepath.Join(out, want[name])); err != nil {
			t.Fatal(name, err)
		}
	}
}

func TestUnpackRejectsEscapes(t *testing.T) {
	dir := t.TempDir()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	_ = tw.WriteHeader(&tar.Header{Name: "../evil", Mode: 0o644, Size: 1, Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte("x"))
	tw.Close()
	src := filepath.Join(dir, "e.tar")
	os.WriteFile(src, buf.Bytes(), 0o644)
	if err := Unpack(src, "e.tar", filepath.Join(dir, "out"), ""); err == nil {
		t.Fatal("must refuse ../ paths")
	}
}

func TestDownloadFileURLReportsProgress(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	os.WriteFile(src, bytes.Repeat([]byte("x"), 100000), 0o644)
	var last, total int64
	if err := Download("file://"+src, filepath.Join(dir, "dst"), func(d, t int64) { last, total = d, t }); err != nil {
		t.Fatal(err)
	}
	if last != 100000 || total != 100000 {
		t.Fatal(last, total)
	}
}

func TestUnpackSystemTarFormatsAndSingleFiles(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	os.MkdirAll(filepath.Join(src, "pkg"), 0o755)
	os.WriteFile(filepath.Join(src, "pkg", "tool"), []byte("hi"), 0o755)
	for _, c := range []struct{ name, flags string }{{"t.tar.xz", "-cJf"}, {"t.tar.bz2", "-cjf"}} {
		arc := filepath.Join(dir, c.name)
		if out, err := exec.Command("tar", c.flags, arc, "-C", src, "pkg").CombinedOutput(); err != nil {
			t.Skipf("system tar can't write %s: %s", c.name, out)
		}
		out := filepath.Join(dir, c.name+"-out")
		os.MkdirAll(out, 0o755)
		if err := Unpack(arc, c.name, out, ""); err != nil {
			t.Fatal(c.name, err)
		}
		if b, _ := os.ReadFile(filepath.Join(out, "pkg", "tool")); string(b) != "hi" {
			t.Fatalf("%s: got %q", c.name, b)
		}
	}

	var gzb bytes.Buffer
	gz := gzip.NewWriter(&gzb)
	gz.Write([]byte("#!/bin/sh\n"))
	gz.Close()
	arc := filepath.Join(dir, "zed-remote-server-linux-x86_64.gz")
	os.WriteFile(arc, gzb.Bytes(), 0o644)
	out := filepath.Join(dir, "gz-out")
	os.MkdirAll(out, 0o755)
	if err := Unpack(arc, filepath.Base(arc), out, "zed"); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(filepath.Join(out, "zed")); err != nil || !executable(st) {
		t.Fatal("a single .gz becomes the named, executable program:", err)
	}

	raw := filepath.Join(dir, "jq-macos-arm64")
	os.WriteFile(raw, []byte("x"), 0o644)
	if err := Unpack(raw, "jq-macos-arm64", out, "jq"); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(filepath.Join(out, "jq")); err != nil || !executable(st) {
		t.Fatal("a raw binary is renamed and executable:", err)
	}
}

func TestUnzipKeepsSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, _ := zw.Create("Tool.app/Contents/Frameworks/A.framework/Versions/A/A")
	w.Write([]byte("lib"))
	h := &zip.FileHeader{Name: "Tool.app/Contents/Frameworks/A.framework/A"}
	h.SetMode(os.ModeSymlink | 0o755)
	w, _ = zw.CreateHeader(h)
	w.Write([]byte("Versions/A/A"))
	zw.Close()
	arc := filepath.Join(dir, "Tool.zip")
	os.WriteFile(arc, zb.Bytes(), 0o644)
	out := filepath.Join(dir, "out")
	os.MkdirAll(out, 0o755)
	if err := Unpack(arc, "Tool.zip", out, ""); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(out, "Tool.app/Contents/Frameworks/A.framework/A")
	if target, err := os.Readlink(link); err != nil || target != "Versions/A/A" {
		t.Fatal(target, err)
	}
	if b, _ := os.ReadFile(link); string(b) != "lib" {
		t.Fatal("link must resolve inside the bundle")
	}
}

// executable: Windows has no exec bit, the file being there is enough.
func executable(st os.FileInfo) bool { return runtime.GOOS == "windows" || st.Mode()&0o100 != 0 }
