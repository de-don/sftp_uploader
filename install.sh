#!/bin/sh
# Installs the latest sftp_uploader release into ~/.local/bin.
#   curl -fsSL https://raw.githubusercontent.com/de-don/sftp_uploader/master/install.sh | sh
set -eu

repo=de-don/sftp_uploader
bin_dir=${BIN_DIR:-$HOME/.local/bin}
config_dir=${XDG_CONFIG_HOME:-$HOME/.config}/sftp_uploader

case $(uname -s) in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) echo "unsupported system: $(uname -s)" >&2; exit 1 ;;
esac
case $(uname -m) in
    x86_64 | amd64) arch=amd64 ;;
    aarch64 | arm64) arch=arm64 ;;
    *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

name=sftp_uploader_${os}_${arch}
base=https://github.com/$repo/releases/latest/download
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

curl -fsSL "$base/$name" -o "$tmp/$name"
curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt"
expected=$(awk -v n="$name" '$2 == n { print $1 }' "$tmp/checksums.txt")
if command -v sha256sum >/dev/null; then
    actual=$(sha256sum "$tmp/$name" | awk '{ print $1 }')
else
    actual=$(shasum -a 256 "$tmp/$name" | awk '{ print $1 }')
fi
[ -n "$expected" ] && [ "$expected" = "$actual" ] || { echo "checksum mismatch" >&2; exit 1; }

mkdir -p "$bin_dir" "$config_dir"
install -m 755 "$tmp/$name" "$bin_dir/sftp_uploader"
if [ ! -f "$config_dir/config.ini" ]; then
    (umask 077 && curl -fsSL "https://raw.githubusercontent.com/$repo/master/config.example.ini" -o "$config_dir/config.ini")
fi

echo "Installed: $bin_dir/sftp_uploader"
echo "Edit your server settings: $config_dir/config.ini"
echo "Then: flameshot gui -r | $bin_dir/sftp_uploader -r"
