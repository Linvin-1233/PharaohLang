//go:build !windows

package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runShell(t *testing.T, home, system, arch, kind, shell string, args ...string) error {
	t.Helper()
	tools := t.TempDir()
	writeFile(t, filepath.Join(tools, "uname"), []byte("#!/bin/sh\ncase \"$1\" in -s) printf '%s' \"$TEST_SYSTEM\";; -m) printf '%s' \"$TEST_ARCH\";; *) exit 90;; esac\n"), 0755)
	writeFile(t, filepath.Join(tools, "curl"), []byte(`#!/bin/sh
set -eu
destination=
while [ "$#" -gt 0 ]; do
  case "$1" in --output) destination=$2; shift;; esac
  url=$1
  shift
done
[ "$TEST_KIND" != download-failure ] || exit 22
case "$url" in
  "https://github.com/Linvin-1233/PharaohLang/releases/download/v0.1.0-alpha.1/"*) ;;
  *) exit 91;;
esac
cp "$TEST_FIXTURE/${url##*/}" "$destination"
`), 0755)
	fixtureSystem := "linux"
	if system == "Darwin" {
		fixtureSystem = "darwin"
	}
	fixtureArch := "amd64"
	if arch == "arm64" || arch == "aarch64" {
		fixtureArch = "arm64"
	}
	cmd := exec.Command("sh", append([]string{"install.sh"}, args...)...)
	cmd.Env = append(os.Environ(), "HOME="+home, "SHELL="+shell, "ZDOTDIR=", "TMPDIR="+t.TempDir(),
		"PATH="+tools+":"+os.Getenv("PATH"), "TEST_SYSTEM="+system, "TEST_ARCH="+arch,
		"TEST_KIND="+kind, "TEST_FIXTURE="+fixture(t, fixtureSystem, fixtureArch, kind))
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("installer output: %s", output)
	}
	return err
}

func TestShellInstall(t *testing.T) {
	for _, target := range []struct{ system, arch string }{{"Linux", "x86_64"}, {"Linux", "aarch64"}, {"Darwin", "x86_64"}, {"Darwin", "arm64"}} {
		t.Run(target.system+"-"+target.arch, func(t *testing.T) {
			home := filepath.Join(t.TempDir(), "home with 'quotes")
			writeFile(t, filepath.Join(home, ".bashrc"), []byte("# existing config"), 0600)
			for i := 0; i < 2; i++ {
				if err := runShell(t, home, target.system, target.arch, "valid", "/bin/bash", version); err != nil {
					t.Fatal(err)
				}
			}
			binary := filepath.Join(home, ".local", "bin", "maat")
			requireContent(t, binary, executable)
			if output, err := exec.Command(binary).CombinedOutput(); err != nil || string(output) != "maat-installer-fixture" {
				t.Fatalf("installed executable: %q, %v", output, err)
			}
			for _, name := range []string{".bashrc", ".profile"} {
				data, err := os.ReadFile(filepath.Join(home, name))
				if err != nil || strings.Count(string(data), `export PATH="$HOME/.local/bin:$PATH"`) != 1 {
					t.Fatalf("PATH config %s: %q, %v", name, data, err)
				}
			}
		})
	}
}

func TestShellNoPathAndZsh(t *testing.T) {
	for _, noPath := range []bool{false, true} {
		home := t.TempDir()
		args := []string{version}
		if noPath {
			args = append(args, "--no-path")
		}
		if err := runShell(t, home, "Darwin", "arm64", "valid", "/bin/zsh", args...); err != nil {
			t.Fatal(err)
		}
		_, err := os.Stat(filepath.Join(home, ".zshrc"))
		if noPath != os.IsNotExist(err) {
			t.Fatalf("--no-path=%v: .zshrc error %v", noPath, err)
		}
	}
}

func TestShellFailurePreservesInstallation(t *testing.T) {
	for _, tc := range []struct{ kind, system, arch, tag string }{
		{"bad-checksum", "Linux", "x86_64", version},
		{"missing-checksum", "Linux", "x86_64", version},
		{"duplicate-checksum", "Linux", "x86_64", version},
		{"unexpected-entry", "Linux", "x86_64", version},
		{"empty-executable", "Linux", "x86_64", version},
		{"corrupt-archive", "Linux", "x86_64", version},
		{"download-failure", "Linux", "x86_64", version},
		{"invalid-version", "Linux", "x86_64", "v1.2.3;exit 0"},
		{"unsupported-os", "FreeBSD", "x86_64", version},
		{"unsupported-cpu", "Linux", "i386", version},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			home := t.TempDir()
			binary := filepath.Join(home, ".local", "bin", "maat")
			writeFile(t, binary, []byte("old installation"), 0755)
			writeFile(t, filepath.Join(home, ".profile"), []byte("old profile"), 0600)
			if err := runShell(t, home, tc.system, tc.arch, tc.kind, "/bin/sh", tc.tag); err == nil {
				t.Fatal("expected installation to fail")
			}
			requireContent(t, binary, []byte("old installation"))
			requireContent(t, filepath.Join(home, ".profile"), []byte("old profile"))
		})
	}
}

func TestShellRefusesSymlink(t *testing.T) {
	home := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	writeFile(t, outside, []byte("preserve me"), 0600)
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(bin, "maat")); err != nil {
		t.Fatal(err)
	}
	if err := runShell(t, home, "Linux", "x86_64", "valid", "/bin/bash", version); err == nil {
		t.Fatal("expected symlink destination to be refused")
	}
	requireContent(t, outside, []byte("preserve me"))
}
