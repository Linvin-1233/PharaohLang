# Installation

The `maat` executable contains both the compiler and interpreter. `maat --check <file.maat>` validates a program; `maat <file.maat>` validates and executes it. Prebuilt executables need neither Go nor a C compiler.

The published release, `v0.1.0-alpha.1`, contains the earlier language and cannot run the poems described in this documentation. The [redesigned language](language.md) is not part of a release yet. To use it, [install from source](#install-from-source).

## Command-line installation

The installers detect the OS/CPU, download the selected version, verify its archive against `checksums.txt`, and install for the current user without administrator privileges. They do not install for other users. Always select an explicit published tag, including the `v` prefix; prereleases work without a Latest release.

### Linux and macOS

With `curl`, `tar` and either `sha256sum` or `shasum` available:

```sh
version=v0.1.0-alpha.1
curl --proto '=https' --proto-redir '=https' -fL -o install.sh "https://github.com/Linvin-1233/PharaohLang/releases/download/$version/install.sh"
# Review install.sh before running it.
sh ./install.sh "$version"
```

This installs `$HOME/.local/bin/maat`. Bash users get an idempotent PATH entry in `.bashrc` and the existing login startup file (`.bash_profile`, `.bash_login`, or `.profile`). Zsh uses `${ZDOTDIR:-$HOME}/.zshrc`; POSIX shells use `.profile`. Existing startup content is preserved. Open a new terminal afterward, or run `export PATH="$HOME/.local/bin:$PATH"` in the current terminal.

Use `sh ./install.sh "$version" --no-path` to leave startup files untouched. This is also the option for unsupported shells such as Fish; configure their PATH manually.

### Windows

In Windows PowerShell 5.1 or later:

```powershell
$version = 'v0.1.0-alpha.1'
Invoke-WebRequest -UseBasicParsing "https://github.com/Linvin-1233/PharaohLang/releases/download/$version/install.ps1" -OutFile install.ps1
# Review install.ps1 before running it.
& .\install.ps1 -Version $version
```

This installs `%LOCALAPPDATA%\Programs\maat\bin\maat.exe`, adds that directory to the current user's PATH once, and updates the current PowerShell session. Open a new terminal if an existing terminal does not see the change. Use `-NoPath` to leave PATH unchanged. ARM64 Windows is detected even from an emulated x64 process.

The scripts are unsigned. Follow your execution policy and organization rules; do not globally disable execution-policy or OS security checks. If script execution is blocked, use the manual ZIP installation below. Downloading and reviewing scripts is intentional: the recommended commands do not pipe remote code into `sh` or `Invoke-Expression`. The scripts themselves must be trusted; the same release's manifest includes their checksums, but these are not publisher signatures.

To upgrade or roll back, download the installer from the desired tag and rerun it with that tag. Stop running Ma'at processes before replacing an executable on Windows. Failed archive verification leaves the existing executable and PATH configuration unchanged. See [uninstallation](#verify-upgrade-and-uninstall) for removal.

## Choose a download

For manual installation, open [GitHub Releases](https://github.com/Linvin-1233/PharaohLang/releases) and choose a published version. Download its archive and `checksums.txt` from the same release. Tags produce these archives, plus `install.sh`, `install.ps1` and `checksums.txt`:

| System | CPU | Archive |
|--------|-----|---------|
| Linux | Intel/AMD 64-bit | `maat_<tag>_linux_amd64.tar.gz` |
| Linux | ARM 64-bit | `maat_<tag>_linux_arm64.tar.gz` |
| macOS | Intel | `maat_<tag>_darwin_amd64.tar.gz` |
| macOS | Apple Silicon | `maat_<tag>_darwin_arm64.tar.gz` |
| Windows | Intel/AMD 64-bit | `maat_<tag>_windows_amd64.zip` |
| Windows | ARM 64-bit | `maat_<tag>_windows_arm64.zip` |

`<tag>` includes the `v` prefix, for example `v0.1.0`. Version numbers below are examples; replace them with a published tag. If there are no releases yet, use [source installation](#install-from-source).

On Unix, `uname -m` normally reports `x86_64` for amd64 and `arm64` or `aarch64` for arm64. On Windows, check **Settings > System > About > System type**.

## Linux and macOS

Download from the release page, or use these commands. Change `archive` for your OS and CPU using the table above.

```sh
version=v0.1.0-alpha.1
archive="maat_${version}_linux_amd64.tar.gz"
base="https://github.com/Linvin-1233/PharaohLang/releases/download/$version"
curl -fLO "$base/$archive"
curl -fLO "$base/checksums.txt"
```

On Linux, verify the downloaded archives against the manifest:

```sh
sha256sum --ignore-missing --check checksums.txt
```

On macOS, calculate the digest with `shasum -a 256 "$archive"` and compare it with the line for that exact file in `checksums.txt`. Stop if verification fails. These checks detect corrupted downloads; they are not a publisher signature.

Extract and install for your user, without `sudo`:

```sh
tar -xzf "$archive" maat
install -d "$HOME/.local/bin"
install -m 755 maat "$HOME/.local/bin/maat"
export PATH="$HOME/.local/bin:$PATH"
command -v maat
```

Persist the PATH entry in your shell startup file: typically `~/.bashrc` for interactive Bash on Linux or `~/.zshrc` for Zsh on macOS. Add `export PATH="$HOME/.local/bin:$PATH"` once and open a new terminal.

For all users instead, install with `sudo install -m 755 maat /usr/local/bin/maat` (create the directory first if needed). Ensure `/usr/local/bin` is on PATH. This option requires administrator privileges.

macOS binaries are not signed or notarized. Local security policy may require approval; do not disable Gatekeeper. Building from source is an alternative.

## Windows (PowerShell)

Download the matching ZIP and checksum manifest from the release page, or run the following. Choose `windows_arm64` instead if appropriate.

```powershell
$version = 'v0.1.0-alpha.1'
$archive = "maat_${version}_windows_amd64.zip"
$base = "https://github.com/Linvin-1233/PharaohLang/releases/download/$version"
Invoke-WebRequest "$base/$archive" -OutFile $archive
Invoke-WebRequest "$base/checksums.txt" -OutFile checksums.txt

$expected = ((Get-Content .\checksums.txt | Where-Object { $_.EndsWith(" *$archive") }) -split '\s+')[0]
if (-not $expected -or (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -ine $expected) {
    throw 'Archive checksum verification failed.'
}

$installDir = Join-Path $env:LOCALAPPDATA 'Programs\maat\bin'
New-Item -ItemType Directory -Force -Path $installDir | Out-Null
Expand-Archive -LiteralPath $archive -DestinationPath $installDir -Force

$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($userPath -split ';') -notcontains $installDir) {
    $newPath = (@($userPath, $installDir) | Where-Object { $_ }) -join ';'
    [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
}
$env:Path = "$installDir;$env:Path"
Get-Command maat
```

This changes only your user PATH, not the machine PATH, and needs no administrator privileges. Future terminals inherit the saved PATH. Windows downloads are not code-signed.

## Install from source

With Git and Go 1.22 or later installed:

```sh
git clone https://github.com/Linvin-1233/PharaohLang.git
cd PharaohLang
go install ./cmd/maat
```

Optionally check out a published tag before `go install` to install a specific version. Go installs `maat` (`maat.exe` on Windows) into `go env GOBIN` if configured. Otherwise, it uses `bin` under the first directory in `go env GOPATH`, normally `$HOME/go/bin` on Unix or `%USERPROFILE%\go\bin` on Windows. Add that directory to your PATH using the same shell/user PATH procedures above, substituting the Go installation directory.

Use the local command shown above: the current module path is `maat`, not `github.com/Linvin-1233/PharaohLang`, so remote `go install github.com/Linvin-1233/PharaohLang/cmd/maat@latest` is not supported.

## Verify, upgrade and uninstall

From a repository checkout that matches the installed version, verify installation with:

```sh
maat --check examples/𓉐/basics/𓂀.maat
maat examples/𓉐/basics/𓂀.maat
```

The first command succeeds silently; the second prints `𓋹𓍑𓋴` followed by a newline for the version described here. The CLI has no `--version` option; retain the downloaded tag name, or use `go version -m /path/to/maat` if Go is installed to inspect embedded build information.

To upgrade, stop running Ma'at processes, download and verify the new release, and replace the executable in the same directory. To roll back, reinstall a previous release. For source installations, check out the desired tag in a clean checkout and run `go install ./cmd/maat` again.

To uninstall, remove only the installed `maat` or `maat.exe` file. For example, on Unix use `rm "$HOME/.local/bin/maat"` for the user-local installation; on Windows use `Remove-Item -LiteralPath (Join-Path $env:LOCALAPPDATA 'Programs\maat\bin\maat.exe')`. If you added a dedicated Ma'at PATH entry, remove that entry from your shell startup file or Windows user environment settings. Do not remove shared PATH directories such as `~/.local/bin`, `/usr/local/bin`, or Go's binary directory.

For script installations, the Unix PATH line is marked `# Ma'at user-local command`. Keep the `~/.local/bin` PATH entry if other tools use it. Windows users can remove the dedicated `%LOCALAPPDATA%\Programs\maat\bin` entry through their user environment settings. There is no MSI registration or automatic uninstaller.

## Development downloads

Successful stable-Go jobs upload native binaries to the [CI workflow runs](https://github.com/Linvin-1233/PharaohLang/actions/workflows/ci.yml). Artifacts include the OS, CPU and commit in their name, expire after seven days, and generally require a GitHub login to download. They are development builds, not versioned releases. After extracting a Unix CI artifact, run `chmod +x maat` before use because artifact ZIPs do not preserve executable permissions.
