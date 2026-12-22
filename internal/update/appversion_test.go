package update_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/update"
	"github.com/egoist/mygo/internal/update/updatetest"
)

// packageOf unpacks an app of version for goos: exe names its executable on
// Windows.
func packageOf(t *testing.T, goos, version, exe string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "app [1]")
	path, content := filepath.Join(dir, exe), updatetest.Exe("ProductName", "App", "FileVersion", version, "ProductVersion", version, "MyGoIdentifier", "com.example.app")
	if goos == "darwin" {
		path, content = filepath.Join(dir, "My App.app", "Contents", "Info.plist"), updatetest.InfoPlist(version)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCheckPackage(t *testing.T) {
	for _, goos := range []string{"darwin", "windows"} {
		for _, c := range []struct {
			holds, says, current string
			refused              string
		}{
			{holds: "0.5.6", says: "0.5.6", current: "0.5.5"},
			{holds: "0.5.10", says: "0.5.10", current: "0.5.9"},
			// The same version with the zeros Windows adds, or a v.
			{holds: "0.5.6.0", says: "0.5.6", current: "0.5.5"},
			{holds: "0.5.6", says: "0.5.6.0", current: "0.5.5.0"},
			{holds: "0.5.6", says: "v0.5.6", current: "v0.5.5"},
			{holds: "1.3", says: "1.3.0", current: "1.2.9"},
			// Prereleases, from a release, to another and to the release.
			{holds: "0.6.0-beta.1", says: "0.6.0-beta.1", current: "0.5.5"},
			{holds: "0.6.0-beta.10", says: "0.6.0-beta.10", current: "0.6.0-beta.9"},
			{holds: "0.6.0", says: "0.6.0", current: "0.6.0-beta.10"},
			{holds: "0.6.0+build.7", says: "0.6.0", current: "0.5.5"},

			{holds: "0.4.0", says: "99.0.0", current: "0.5.5", refused: "holds version 0.4.0 of the app, not 99.0.0"},
			{holds: "0.6.0-beta.1", says: "0.6.0", current: "0.5.5", refused: "not 0.6.0"},
			{holds: "0.6.0", says: "0.6.0-beta.1", current: "0.5.5", refused: "not 0.6.0-beta.1"},
			{holds: "0.5.5", says: "0.5.5", current: "0.5.5", refused: "not newer than 0.5.5"},
			{holds: "0.5.5.0", says: "0.5.5.0", current: "0.5.5", refused: "not newer than 0.5.5"},
			{holds: "0.4.0", says: "0.4.0", current: "0.5.5", refused: "not newer than 0.5.5"},
			{holds: "0.6.0-beta.1", says: "0.6.0-beta.1", current: "0.6.0", refused: "not newer than 0.6.0"},
			{holds: "", says: "0.5.6", current: "0.5.5", refused: "cannot read the version"},
		} {
			dir := packageOf(t, goos, c.holds, "app.exe")
			err := update.CheckPackage(dir, goos, "app.exe", c.says, c.current)
			if c.refused == "" && err != nil || c.refused != "" && (err == nil || !strings.Contains(err.Error(), c.refused)) {
				t.Errorf("%s: a package of %q said to be %s, for an app of %s: %v, want %q", goos, c.holds, c.says, c.current, err, c.refused)
			}
		}
	}
}

func TestCheckPackageUnreadable(t *testing.T) {
	check := func(dir, goos string) {
		t.Helper()
		if err := update.CheckPackage(dir, goos, "app.exe", "0.5.6", "0.5.5"); err == nil || !strings.Contains(err.Error(), "cannot read the version") {
			t.Errorf("%s: %v, want an error of reading the version", goos, err)
		}
	}
	for _, goos := range []string{"darwin", "windows"} {
		check(t.TempDir(), goos)
	}
	dir := packageOf(t, "darwin", "0.5.6", "")
	os.WriteFile(filepath.Join(dir, "My App.app", "Contents", "Info.plist"), []byte("<plist><dict>"), 0o644)
	check(dir, "darwin")

	// A damaged executable is an error, not a panic, wherever it is cut or
	// changed.
	exe := updatetest.Exe("ProductVersion", "0.5.6")
	dir = t.TempDir()
	path := filepath.Join(dir, "app.exe")
	for n := range len(exe) {
		if n%7 == 0 {
			os.WriteFile(path, exe[:n], 0o644)
			update.CheckPackage(dir, "windows", "app.exe", "0.5.6", "0.5.5")
		}
		if n >= 0x200 {
			b := append([]byte(nil), exe...)
			b[n] ^= 0xff
			os.WriteFile(path, b, 0o644)
			update.CheckPackage(dir, "windows", "app.exe", "0.5.6", "0.5.5")
		}
	}
	os.WriteFile(path, updatetest.Exe("ProductName", "App"), 0o644)
	check(dir, "windows")
	os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755)
	check(dir, "windows")
}

// The user may have renamed the executable, and an app may ship other ones:
// the version is that of the one mygo build made.
func TestCheckPackageRenamedExecutable(t *testing.T) {
	dir := packageOf(t, "windows", "0.5.6", "app.exe")
	if err := os.WriteFile(filepath.Join(dir, "a-tool.exe"), updatetest.Exe("ProductVersion", "7.0.0"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := update.CheckPackage(dir, "windows", "app (2).exe", "0.5.6", "0.5.5"); err != nil {
		t.Error(err)
	}
}

// Linux packages say their version nowhere but in the executable's code.
func TestCheckPackageLinux(t *testing.T) {
	if err := update.CheckPackage(t.TempDir(), "linux", "app", "0.5.6", "0.5.5"); err != nil {
		t.Error(err)
	}
}
