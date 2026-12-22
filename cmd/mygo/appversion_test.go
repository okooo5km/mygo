package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/update"
)

// The updater installs only packages whose version it can read
// (update.CheckPackage): it must read what builds write, or no app gets
// another update.
func TestBuildsSayTheirVersion(t *testing.T) {
	for _, version := range []string{"0.5.6", "0.6.0-beta.1", "1.2"} {
		c := &Config{Name: "clips", Identifier: "com.example.clips", Version: version, root: t.TempDir()}
		check := func(dir, goos string) {
			t.Helper()
			if err := update.CheckPackage(dir, goos, "clips.exe", version, "0.5.5"); err != nil {
				t.Errorf("%s: %v", goos, err)
			}
			if err := update.CheckPackage(dir, goos, "clips.exe", "99.0.0", "0.5.5"); err == nil || !strings.Contains(err.Error(), "holds version "+version+" ") {
				t.Errorf("%s: %s offered as 99.0.0: %v", goos, version, err)
			}
		}

		dir := t.TempDir()
		contents := filepath.Join(dir, "Clips.app", "Contents")
		if err := os.MkdirAll(contents, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(contents, "Info.plist"), infoPlist(c, "clips", "AppIcon.icns", ""), 0o644); err != nil {
			t.Fatal(err)
		}
		check(dir, "darwin")

		for _, arch := range []string{"amd64", "arm64"} {
			pkg, dir := t.TempDir(), t.TempDir()
			for name, content := range map[string]string{"go.mod": "module clips\n\ngo 1.24\n", "main.go": "package main\n\nfunc main() {}\n"} {
				if err := os.WriteFile(filepath.Join(pkg, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := windowsResources(c, pkg, arch); err != nil {
				t.Fatal(err)
			}
			build := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -H=windowsgui", "-o", filepath.Join(dir, "clips.exe"), ".")
			build.Dir = pkg
			build.Env = append(os.Environ(), "GOOS=windows", "GOARCH="+arch, "CGO_ENABLED=0", "GOWORK=off", "GOTOOLCHAIN=local")
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("go build: %v\n%s", err, out)
			}
			check(dir, "windows")
		}
	}
}
