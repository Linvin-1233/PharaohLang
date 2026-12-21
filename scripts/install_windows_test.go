package scripts_test

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

func runPowerShell(t *testing.T, home, arch, kind, tag string, noPath bool) error {
	t.Helper()
	script, err := filepath.Abs("install.ps1")
	if err != nil {
		t.Fatal(err)
	}
	const wrapper = `
$ErrorActionPreference = 'Stop'
# Mock only the persistent user environment boundary; never touch HKCU.
class Environment {
    static [string] GetEnvironmentVariable([string]$name, [string]$target) {
        if ($name -ne 'Path' -or $target -ne 'User') { throw 'Unexpected environment access' }
        return [IO.File]::ReadAllText($env:TEST_USER_PATH_FILE)
    }
    static [void] SetEnvironmentVariable([string]$name, [string]$value, [string]$target) {
        if ($name -ne 'Path' -or $target -ne 'User') { throw 'Unexpected environment mutation' }
        [IO.File]::WriteAllText($env:TEST_USER_PATH_FILE, $value)
    }
}
function Invoke-WebRequest {
    param($Uri, $OutFile, [switch]$UseBasicParsing, $TimeoutSec)
    if ($env:TEST_KIND -eq 'download-failure') { throw 'Fixture download failed' }
    if (-not $Uri.StartsWith('https://github.com/Linvin-1233/PharaohLang/releases/download/v0.1.0-alpha.1/')) { throw 'Unexpected download URL' }
    Copy-Item -LiteralPath (Join-Path $env:TEST_FIXTURE ($Uri.Split('/')[-1])) -Destination $OutFile
}
# Execute trusted local test source as a script block: do not change execution policy.
$installer = [scriptblock]::Create([IO.File]::ReadAllText($env:TEST_INSTALLER))
$arguments = @{ Version = $env:TEST_VERSION; NoPath = ($env:TEST_NO_PATH -eq 'true') }
& $installer @arguments
`
	encoded := utf16.Encode([]rune(wrapper))
	data := make([]byte, len(encoded)*2)
	for i, code := range encoded {
		binary.LittleEndian.PutUint16(data[i*2:], code)
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(data))
	pathFile := filepath.Join(home, "user-path.txt")
	if _, err := os.Stat(pathFile); os.IsNotExist(err) {
		writeFile(t, pathFile, []byte(`C:\shared`), 0600)
	}
	fixtureArch := "amd64"
	if arch == "ARM64" {
		fixtureArch = "arm64"
	}
	cmd.Env = append(os.Environ(), "LOCALAPPDATA="+home, "TEST_INSTALLER="+script, "TEST_VERSION="+tag,
		"PROCESSOR_ARCHITEW6432="+arch, "TEST_KIND="+kind, "TEST_FIXTURE="+fixture(t, "windows", fixtureArch, kind),
		"TEST_USER_PATH_FILE="+pathFile, "TEST_NO_PATH="+fmt.Sprint(noPath))
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("installer output: %s", output)
	}
	return err
}

func TestPowerShellInstall(t *testing.T) {
	for _, arch := range []string{"AMD64", "ARM64"} {
		t.Run(arch, func(t *testing.T) {
			home := filepath.Join(t.TempDir(), "home with 'quotes")
			for i := 0; i < 2; i++ {
				if err := runPowerShell(t, home, arch, "valid", version, false); err != nil {
					t.Fatal(err)
				}
			}
			requireContent(t, filepath.Join(home, "Programs", "maat", "bin", "maat.exe"), executable)
			requireContent(t, filepath.Join(home, "user-path.txt"), []byte(`C:\shared;`+filepath.Join(home, "Programs", "maat", "bin")))
		})
	}
}

func TestPowerShellNoPath(t *testing.T) {
	home := t.TempDir()
	if err := runPowerShell(t, home, "AMD64", "valid", version, true); err != nil {
		t.Fatal(err)
	}
	requireContent(t, filepath.Join(home, "Programs", "maat", "bin", "maat.exe"), executable)
	requireContent(t, filepath.Join(home, "user-path.txt"), []byte(`C:\shared`))
}

func TestPowerShellFailurePreservesInstallation(t *testing.T) {
	for _, tc := range []struct{ kind, arch, tag string }{
		{"bad-checksum", "AMD64", version},
		{"missing-checksum", "AMD64", version},
		{"duplicate-checksum", "AMD64", version},
		{"unexpected-entry", "AMD64", version},
		{"empty-executable", "AMD64", version},
		{"corrupt-archive", "AMD64", version},
		{"download-failure", "AMD64", version},
		{"invalid-version", "AMD64", "v1.2.3;exit 0"},
		{"unsupported-cpu", "x86", version},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			home := t.TempDir()
			binary := filepath.Join(home, "Programs", "maat", "bin", "maat.exe")
			writeFile(t, binary, []byte("old installation"), 0600)
			if err := runPowerShell(t, home, tc.arch, tc.kind, tc.tag, false); err == nil {
				t.Fatal("expected installation to fail")
			}
			requireContent(t, binary, []byte("old installation"))
			requireContent(t, filepath.Join(home, "user-path.txt"), []byte(`C:\shared`))
		})
	}
}
