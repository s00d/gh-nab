package installer

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s00d/gh-nab/internal/store"
)

// fake records commands and answers Output from a script of replies.
type fake struct {
	ran     []string
	outputs map[string][]string // command line -> replies, consumed in order
	onStart func(exe string)
}

func (f *fake) Run(name string, args ...string) error {
	f.ran = append(f.ran, strings.Join(append([]string{name}, args...), " "))
	return nil
}

func (f *fake) Output(name string, args ...string) (string, error) {
	key := strings.Join(append([]string{name}, args...), " ")
	replies := f.outputs[key]
	if len(replies) == 0 {
		return "", errors.New("exit status 1")
	}
	f.outputs[key] = replies[1:]
	return replies[0], nil
}

func (f *fake) Start(exe, args string) error {
	f.ran = append(f.ran, "start "+filepath.Base(exe)+" "+args)
	if f.onStart != nil {
		f.onStart(exe)
	}
	return nil
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func system(os string, f *fake) System {
	return System{OS: os, Sudo: true, Run: f, Has: func(c string) bool { return c == "apt-get" || c == "dnf" }}
}

func TestAppBundlesGoToApplicationsAndAway(t *testing.T) {
	dir := t.TempDir()
	prefix, apps := filepath.Join(dir, "prefix"), filepath.Join(dir, "Applications")
	write(t, filepath.Join(prefix, "Tool.app", "Contents", "Info.plist"), "x")
	write(t, filepath.Join(prefix, "Tool-1.0", "Helper.app", "Contents", "Info.plist"), "x")
	write(t, filepath.Join(prefix, "README.txt"), "x")
	f := &fake{}
	sys := system("darwin", f)
	sys.Apps = apps

	old := []store.Receipt{{Kind: "app", Paths: []string{filepath.Join(apps, "OldName.app")}}}
	write(t, filepath.Join(apps, "OldName.app", "x"), "x")
	got, err := Place(sys, prefix, old)
	if err != nil {
		t.Fatal(err)
	}
	want := []store.Receipt{
		{Kind: "app", Paths: []string{filepath.Join(apps, "Helper.app")}}, // inside Tool-1.0/
		{Kind: "app", Paths: []string{filepath.Join(apps, "Tool.app")}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if f.ran[1] != "ditto "+filepath.Join(prefix, "Tool.app")+" "+filepath.Join(apps, "Tool.app") {
		t.Fatal(f.ran)
	}
	if _, err := os.Stat(filepath.Join(apps, "OldName.app")); err == nil {
		t.Fatal("a bundle the new version dropped must go")
	}
	if _, err := os.Stat(filepath.Join(prefix, "Tool.app")); err == nil {
		t.Fatal("the copy in the prefix must go: stored once")
	}

	write(t, filepath.Join(apps, "Tool.app", "x"), "x")
	if err := Remove(sys, got); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(apps, "Tool.app")); err == nil {
		t.Fatal("remove must delete the bundle")
	}
}

func TestPkgInstallsWithSudoAndRemovesItsFiles(t *testing.T) {
	prefix := t.TempDir()
	write(t, filepath.Join(prefix, "Tool-1.0.pkg"), "x")
	f := &fake{outputs: map[string][]string{
		"pkgutil --pkgs": {"com.apple.a\n", "com.apple.a\ndev.tool.app\ndev.tool.cli\n"},
	}}
	sys := system("darwin", f)
	got, err := Place(sys, prefix, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []store.Receipt{{Kind: "pkg", IDs: []string{"dev.tool.app", "dev.tool.cli"}}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if f.ran[0] != "sudo installer -pkg "+filepath.Join(prefix, "Tool-1.0.pkg")+" -target /" {
		t.Fatal(f.ran)
	}

	// An update registers no new ids: the old receipt carries over.
	write(t, filepath.Join(prefix, "Tool-1.1.pkg"), "x")
	f.outputs["pkgutil --pkgs"] = []string{"dev.tool.app\n", "dev.tool.app\n"}
	if again, _ := Place(sys, prefix, got); !reflect.DeepEqual(again, got) {
		t.Fatalf("update lost the ids: %+v", again)
	}

	f.ran = nil
	f.outputs["pkgutil --pkg-info dev.tool.app"] = []string{"package-id: dev.tool.app\nvolume: /\nlocation: \n"}
	f.outputs["pkgutil --only-files --files dev.tool.app"] = []string{"Applications/Tool.app/Contents/Info.plist\nusr/local/bin/tool\n"}
	f.outputs["pkgutil --only-dirs --files dev.tool.app"] = []string{"Applications/Tool.app\nApplications/Tool.app/Contents\nusr/local/bin\n"}
	if err := Remove(sys, got); err != nil {
		t.Fatal(err)
	}
	// dev.tool.cli has no pkg-info any more (already gone): skipped.
	want := []string{"sudo rm -rf /usr/local/bin/tool /Applications/Tool.app", "sudo pkgutil --forget dev.tool.app"}
	if !reflect.DeepEqual(f.ran, want) {
		t.Fatalf("ran %q", f.ran)
	}
}

func TestMSIKeepsItsFileForRemoval(t *testing.T) {
	prefix := t.TempDir()
	msi := filepath.Join(prefix, "Tool-1.0.msi")
	write(t, msi, "x")
	f := &fake{}
	sys := system("windows", f)
	got, err := Place(sys, prefix, nil)
	if err != nil || len(got) != 1 || got[0].Paths[0] != msi {
		t.Fatal(got, err)
	}
	if _, err := os.Stat(msi); err != nil {
		t.Fatal("msiexec needs the .msi to uninstall")
	}
	Remove(sys, got)
	if want := []string{"msiexec /i " + msi + " /passive /norestart", "msiexec /x " + msi + " /passive /norestart"}; !reflect.DeepEqual(f.ran, want) {
		t.Fatalf("%q", f.ran)
	}
}

func TestSetupRunsSilentlyAndFindsItsUninstaller(t *testing.T) {
	cases := []struct {
		flavor, mark, flags, entry, uninstall string
		quiet                                 bool
	}{
		{"nsis", "Nullsoft Install System v3", "/S", `"C:\Tool\Uninstall Tool.exe"`, `"C:\Tool\Uninstall Tool.exe" /S`, false},
		{"inno", "Inno Setup Setup Data", "/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /SP-", `"C:\Tool\unins000.exe"`, `"C:\Tool\unins000.exe" /VERYSILENT /SUPPRESSMSGBOXES /NORESTART`, false},
		{"burn", "....wixburn", "/quiet /norestart", `"C:\cache\Tool.exe" /uninstall /quiet`, `"C:\cache\Tool.exe" /uninstall /quiet`, true},
		{"squirrel", "SquirrelSetup", "--silent", `"C:\Users\u\AppData\Local\Tool\Update.exe" --uninstall`, `"C:\Users\u\AppData\Local\Tool\Update.exe" --uninstall -s`, false},
	}
	for _, c := range cases {
		prefix := t.TempDir()
		exe := filepath.Join(prefix, "Tool Setup 1.0.exe")
		write(t, exe, "MZ...."+c.mark+"....")
		installed := false
		f := &fake{onStart: func(string) { installed = true }}
		sys := system("windows", f)
		entry := Entry{Name: "Tool", Uninstall: c.entry}
		if c.quiet {
			entry = Entry{Name: "Tool", QuietUninstall: c.entry}
		}
		sys.Uninstalls = func() (map[string]Entry, error) {
			m := map[string]Entry{`HKLM\Other`: {Name: "Other"}}
			if installed {
				m[`HKCU\Tool`] = entry
			}
			return m, nil
		}
		got, err := Place(sys, prefix, nil)
		if err != nil {
			t.Fatal(c.flavor, err)
		}
		want := []store.Receipt{{Kind: "setup", IDs: []string{`HKCU\Tool`}, Uninstall: c.uninstall}}
		if !reflect.DeepEqual(got, want) || f.ran[0] != "start Tool Setup 1.0.exe "+c.flags {
			t.Fatalf("%s: got %+v, ran %q", c.flavor, got, f.ran)
		}
		f.ran = nil
		Remove(sys, got)
		exeWant, argsWant := splitCommand(c.uninstall)
		if f.ran[0] != "start "+filepath.Base(exeWant)+" "+argsWant {
			t.Fatalf("%s: uninstall ran %q", c.flavor, f.ran)
		}
	}
}

func TestPlainExeIsNoInstaller(t *testing.T) {
	prefix := t.TempDir()
	write(t, filepath.Join(prefix, "tool.exe"), "MZ just a program")
	if Found(system("windows", &fake{}), prefix) {
		t.Fatal("a plain program is linked, not installed")
	}
}

func TestDebAndRPMUsePackageManagers(t *testing.T) {
	prefix := t.TempDir()
	deb, rpm := filepath.Join(prefix, "tool_1.0_amd64.deb"), filepath.Join(prefix, "tool-1.0.x86_64.rpm")
	write(t, deb, "x")
	write(t, rpm, "x")
	f := &fake{outputs: map[string][]string{
		"dpkg-deb -f " + deb + " Package": {"tool\n"},
		"rpm -qp --qf %{NAME} " + rpm:     {"tool-rpm"},
	}}
	sys := system("linux", f)
	got, err := Place(sys, prefix, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []store.Receipt{{Kind: "rpm", IDs: []string{"tool-rpm"}}, {Kind: "deb", IDs: []string{"tool"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	Remove(sys, got)
	ran := []string{
		"sudo dnf install -y " + rpm, "sudo apt-get install -y " + deb,
		"sudo dnf remove -y tool-rpm", "sudo apt-get remove -y tool",
	}
	if !reflect.DeepEqual(f.ran, ran) {
		t.Fatalf("%q", f.ran)
	}
}

func TestSplitCommand(t *testing.T) {
	for line, want := range map[string][2]string{
		`"C:\Program Files\Tool\uninstall.exe" /S`: {`C:\Program Files\Tool\uninstall.exe`, "/S"},
		`MsiExec.exe /X{1234}`:                     {"MsiExec.exe", "/X{1234}"},
		`C:\Tool\unins000.exe`:                     {`C:\Tool\unins000.exe`, ""},
	} {
		if exe, args := splitCommand(line); exe != want[0] || args != want[1] {
			t.Errorf("%s: %q %q", line, exe, args)
		}
	}
}
