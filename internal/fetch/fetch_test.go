package fetch

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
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
		if err := Unpack(src, name, out); err != nil {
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
	if err := Unpack(src, "e.tar", filepath.Join(dir, "out")); err == nil {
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
