#!/bin/sh
# Installs ai-off for macOS and Linux:
#   curl -fsSL https://raw.githubusercontent.com/langchou/ai-off/main/install.sh | sh
set -eu

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in darwin | linux) ;; *) echo "On Windows, use install.ps1. See the README." >&2; exit 1 ;; esac
case "$(uname -m)" in
  arm64 | aarch64) arch=arm64 ;;
  x86_64 | amd64) arch=amd64 ;;
  *) echo "There is no build for $(uname -m)." >&2; exit 1 ;;
esac

file="ai-off-$os-$arch"
url="${AI_OFF_URL:-https://github.com/langchou/ai-off/releases/latest/download}"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

curl -fsSL "$url/$file" -o "$tmp/$file"
curl -fsSL "$url/checksums.txt" -o "$tmp/checksums.txt"
want=$(awk -v f="$file" '$2 == f { print $1 }' "$tmp/checksums.txt")
if command -v sha256sum >/dev/null; then got=$(sha256sum "$tmp/$file"); else got=$(shasum -a 256 "$tmp/$file"); fi
if [ -z "$want" ] || [ "${got%% *}" != "$want" ]; then
  echo "The download is damaged. Nothing was installed." >&2
  exit 1
fi

dir="${AI_OFF_DIR:-$HOME/.local/bin}"
mkdir -p "$dir"
install -m 755 "$tmp/$file" "$dir/ai-off"
echo "Installed $dir/ai-off"
case ":$PATH:" in
  *":$dir:"*) echo "Run: ai-off" ;;
  *) echo "Run: $dir/ai-off" ;;
esac
