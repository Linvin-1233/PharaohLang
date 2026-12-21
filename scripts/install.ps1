#requires -Version 5.1
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$')]
    [string]$Version,
    [switch]$NoPath
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') { throw 'This installer supports Windows only.' }
$nativeArch = $env:PROCESSOR_ARCHITEW6432
if (-not $nativeArch) { $nativeArch = $env:PROCESSOR_ARCHITECTURE }
switch ($nativeArch) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { throw 'Only amd64 and arm64 Windows are supported.' }
}
if (-not $env:LOCALAPPDATA -or -not [IO.Path]::IsPathRooted($env:LOCALAPPDATA)) {
    throw 'LOCALAPPDATA must be an absolute path.'
}
$installDir = Join-Path $env:LOCALAPPDATA 'Programs\maat\bin'
if ($installDir.Contains(';')) { throw 'The installation path cannot contain a PATH separator.' }
$target = Join-Path $installDir 'maat.exe'
$archive = "maat_${Version}_windows_${arch}.zip"
$base = "https://github.com/Linvin-1233/PharaohLang/releases/download/$Version"
$tempDir = Join-Path ([IO.Path]::GetTempPath()) ('maat-install-' + [guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($tempDir) | Out-Null
$staged = $null
try {
    $zipPath = Join-Path $tempDir 'archive.zip'
    $manifestPath = Join-Path $tempDir 'checksums.txt'
    Invoke-WebRequest -UseBasicParsing -Uri "$base/$archive" -OutFile $zipPath -TimeoutSec 120
    Invoke-WebRequest -UseBasicParsing -Uri "$base/checksums.txt" -OutFile $manifestPath -TimeoutSec 120
    $pattern = '^[0-9a-fA-F]{64} [ *]' + [regex]::Escape($archive) + '$'
    $lines = @(Get-Content -LiteralPath $manifestPath | Where-Object { $_ -cmatch $pattern })
    if ($lines.Count -ne 1) { throw 'Expected exactly one checksum for the selected archive.' }
    if ((Get-FileHash -LiteralPath $zipPath -Algorithm SHA256).Hash -ine $lines[0].Substring(0, 64)) {
        throw 'Archive checksum verification failed.'
    }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [IO.Compression.ZipFile]::OpenRead($zipPath)
    $executable = Join-Path $tempDir 'maat.exe'
    try {
        if ($zip.Entries.Count -ne 1 -or $zip.Entries[0].FullName -cne 'maat.exe' -or $zip.Entries[0].Length -eq 0) {
            throw 'Unexpected archive contents.'
        }
        # Extract only this entry, never archive-supplied paths.
        [IO.Compression.ZipFileExtensions]::ExtractToFile($zip.Entries[0], $executable)
    } finally { $zip.Dispose() }

    if (Test-Path -LiteralPath $target) {
        $existing = Get-Item -LiteralPath $target -Force
        if ($existing.PSIsContainer -or ($existing.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            throw 'Refusing to replace a symlink or directory.'
        }
    }
    [IO.Directory]::CreateDirectory($installDir) | Out-Null
    $staged = Join-Path $installDir ('.maat-' + [guid]::NewGuid().ToString('N') + '.tmp')
    [IO.File]::Copy($executable, $staged)
    if ([IO.File]::Exists($target)) { [IO.File]::Replace($staged, $target, [NullString]::Value) }
    else { [IO.File]::Move($staged, $target) }
    $staged = $null
    if (-not $NoPath) {
        $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        if (($userPath -split ';') -notcontains $installDir) {
            $newPath = (@($userPath, $installDir) | Where-Object { $_ }) -join ';'
            [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
        }
        if (($env:Path -split ';') -notcontains $installDir) { $env:Path = "$installDir;$env:Path" }
    }
    Write-Host "Installed maat $Version to $target"
    if ($NoPath) { Write-Host "PATH was not changed. Add $installDir manually if needed." }
    else { Write-Host 'Open a new terminal to use maat from any directory.' }
} finally {
    if ($staged -and [IO.File]::Exists($staged)) { [IO.File]::Delete($staged) }
    foreach ($name in @('archive.zip', 'checksums.txt', 'maat.exe')) {
        [IO.File]::Delete((Join-Path $tempDir $name))
    }
    [IO.Directory]::Delete($tempDir)
}
