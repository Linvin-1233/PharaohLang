#!/bin/sh
set -eu

fail() { printf 'maat installer: %s\n' "$*" >&2; exit 1; }
usage='Usage: sh install.sh <version> [--no-path]'
[ "${1-}" != --help ] || { printf '%s\n' "$usage"; exit 0; }
[ "$#" -ge 1 ] || fail "$usage"
version=$1
shift
no_path=false
for option in "$@"; do
    case "$option" in --no-path) no_path=true;; *) fail "$usage";; esac
done
printf '%s\n' "$version" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$' || fail 'Invalid version tag.'
case "${HOME-}" in /*) ;; *) fail 'HOME must be an absolute path.';; esac
case "$(uname -s)" in Linux) system=linux;; Darwin) system=darwin;; *) fail 'Only Linux and macOS are supported.';; esac
case "$(uname -m)" in x86_64|amd64) arch=amd64;; arm64|aarch64) arch=arm64;; *) fail 'Only amd64 and arm64 are supported.';; esac
command -v curl >/dev/null 2>&1 || fail 'curl is required.'
if command -v sha256sum >/dev/null 2>&1; then
    hasher=sha256sum
elif command -v shasum >/dev/null 2>&1; then
    hasher=shasum
else
    fail 'sha256sum or shasum is required.'
fi

profile=
login_profile=
if [ "$no_path" = false ]; then
    shell=${SHELL:-/bin/sh}
    case "${shell##*/}" in
        bash)
            profile="$HOME/.bashrc"
            if [ -f "$HOME/.bash_profile" ]; then login_profile="$HOME/.bash_profile"
            elif [ -f "$HOME/.bash_login" ]; then login_profile="$HOME/.bash_login"
            else login_profile="$HOME/.profile"; fi;;
        zsh) profile="${ZDOTDIR:-$HOME}/.zshrc";;
        sh|dash|ksh|'') profile="$HOME/.profile";;
        *) fail 'Unsupported login shell; use --no-path and configure PATH manually.';;
    esac
fi

temp_dir=$(mktemp -d)
staged=
cleanup() {
    rm -f "$temp_dir/archive.tar.gz" "$temp_dir/checksums.txt" "$temp_dir/maat"
    if [ -n "$staged" ]; then rm -f "$staged"; fi
    rmdir "$temp_dir"
}
trap cleanup 0
trap 'exit 1' 1 2 15
archive="maat_${version}_${system}_${arch}.tar.gz"
base="https://github.com/Linvin-1233/PharaohLang/releases/download/$version"
download() {
    curl --fail --location --silent --show-error --proto '=https' --proto-redir '=https' \
        --connect-timeout 15 --max-time 120 --output "$2" "$base/$1"
}
download "$archive" "$temp_dir/archive.tar.gz"
download checksums.txt "$temp_dir/checksums.txt"
expected=$(awk -v file="$archive" '$2 == file || $2 == "*" file { if (NF == 2) print tolower($1); else print "invalid" }' "$temp_dir/checksums.txt")
[ "${#expected}" -eq 64 ] || fail 'Expected exactly one checksum for the selected archive.'
case "$expected" in *[!0-9a-f]*) fail 'Invalid checksum.';; esac
if [ "$hasher" = sha256sum ]; then actual=$(sha256sum "$temp_dir/archive.tar.gz")
else actual=$(shasum -a 256 "$temp_dir/archive.tar.gz"); fi
[ "${actual%% *}" = "$expected" ] || fail 'Archive checksum verification failed.'
entries=$(tar -tzf "$temp_dir/archive.tar.gz")
[ "$entries" = maat ] || fail 'Unexpected archive contents.'
# Stream only the allowlisted member; never extract archive-supplied paths.
tar -xOzf "$temp_dir/archive.tar.gz" maat > "$temp_dir/maat"
[ -s "$temp_dir/maat" ] || fail 'The archive contains an empty executable.'

install_dir="$HOME/.local/bin"
target="$install_dir/maat"
[ ! -L "$target" ] && [ ! -d "$target" ] || fail 'Refusing to replace a symlink or directory.'
mkdir -p "$install_dir"
staged=$(mktemp "$install_dir/.maat.XXXXXXXX")
install -m 755 "$temp_dir/maat" "$staged"
mv -f "$staged" "$target"
staged=
path_line='export PATH="$HOME/.local/bin:$PATH"'
for config in "$profile" "$login_profile"; do
    [ -n "$config" ] || continue
    if [ ! -f "$config" ] || ! grep -Fxq "$path_line" "$config"; then
        printf '\n# Ma\047at user-local command\n%s\n' "$path_line" >> "$config"
    fi
done
printf 'Installed maat %s to %s\n' "$version" "$target"
if [ "$no_path" = true ]; then
    printf 'PATH was not changed. Configure it manually, or run: %s\n' "$path_line"
else
    printf 'Open a new terminal, or run: %s\n' "$path_line"
fi
