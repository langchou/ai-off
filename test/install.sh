#!/usr/bin/env bash
# Runs the install script for this system against a local copy of a release.
set -euo pipefail
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'kill "${server:-}" 2>/dev/null || true; rm -rf "$work"' EXIT
os=$(go env GOOS) arch=$(go env GOARCH) ext=
[ "$os" = windows ] && ext=.exe
file="ai-off-$os-$arch$ext"
go build -ldflags "-X main.version=v0.0.0-test" -o "$work/$file" .
hash=$(go run ./test/sha256 "$work/$file")
echo "$hash  $file" > "$work/checksums.txt"
port=$((20000 + RANDOM % 20000))
python=$(command -v python3 || command -v python)
"$python" -m http.server "$port" --bind 127.0.0.1 --directory "$work" >/dev/null 2>&1 &
server=$!
export AI_OFF_URL="http://127.0.0.1:$port"
curl -fsS --retry 20 --retry-delay 1 --retry-connrefused -o /dev/null "$AI_OFF_URL/checksums.txt"

install() {
  if [ "$os" = windows ]; then
    # The PowerShell that comes with Windows, the way the README runs it.
    powershell.exe -NoProfile -ExecutionPolicy Bypass -Command "Get-Content -Raw install.ps1 | iex; ai-off --version"
  else
    AI_OFF_DIR="$work/bin" sh install.sh && "$work/bin/ai-off" --version
  fi
}

install | tee "$work/out"
grep -q "v0.0.0-test" "$work/out"

echo "== a damaged download must not be installed"
echo junk >> "$work/$file"
if install > "$work/out" 2>&1; then cat "$work/out"; echo "it was installed"; exit 1; fi
grep -q "damaged" "$work/out"
echo "All good."
