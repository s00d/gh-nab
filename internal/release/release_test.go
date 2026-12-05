package release

import "testing"

var assets = []Asset{
	{Name: "tool_1.0_checksums.txt"},
	{Name: "tool_1.0_darwin_arm64.tar.gz"},
	{Name: "tool_1.0_darwin_amd64.tar.gz"},
	{Name: "tool_1.0_linux_x86_64.tar.gz"},
	{Name: "tool_1.0_linux_aarch64.tar.gz"},
	{Name: "tool_1.0_linux_amd64.deb"},
	{Name: "tool-1.0-windows-x64.zip"},
	{Name: "tool_1.0_macos_universal"},
}

func TestPick(t *testing.T) {
	cases := map[[2]string]string{
		{"darwin", "arm64"}:  "tool_1.0_darwin_arm64.tar.gz",
		{"darwin", "amd64"}:  "tool_1.0_darwin_amd64.tar.gz",
		{"linux", "amd64"}:   "tool_1.0_linux_x86_64.tar.gz",
		{"linux", "arm64"}:   "tool_1.0_linux_aarch64.tar.gz",
		{"windows", "amd64"}: "tool-1.0-windows-x64.zip",
	}
	for k, want := range cases {
		got, err := Pick(assets, k[0], k[1], "")
		if err != nil || got.Name != want {
			t.Errorf("%v: got %q %v", k, got.Name, err)
		}
	}
	if got, _ := Pick(assets, "darwin", "arm64", "universal"); got.Name != "tool_1.0_macos_universal" {
		t.Error("pattern must win:", got.Name)
	}
	if _, err := Pick(assets, "freebsd", "amd64", ""); err == nil {
		t.Error("unknown OS must fail")
	}
}
