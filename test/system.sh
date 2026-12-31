#!/usr/bin/env bash
# Changes the policies of this computer. Meant for CI, not for your own machine.
set -euo pipefail
cd "$(dirname "$0")/.."
[ -n "${CI:-}" ] || { echo "This changes system settings. Set CI=1 to run it anyway."; exit 1; }

case "$(uname -s)" in
  Linux)
    chrome=/opt/google/chrome/chrome edge=/opt/microsoft/msedge/msedge firefox=$(command -v firefox) ;;
  Darwin)
    chrome="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
    edge="/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"
    firefox="/Applications/Firefox.app/Contents/MacOS/firefox" ;;
  *)
    chrome="C:/Program Files/Google/Chrome/Application/chrome.exe"
    edge="C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe"
    firefox="C:/Program Files/Mozilla Firefox/firefox.exe" ;;
esac

# The three browsers don't depend on each other, so they start together.
check() {
  local bad=0 out; out=$(mktemp -d)
  node test/chromium.mjs "$chrome" chrome "$1" > "$out/1" 2>&1 & local a=$!
  node test/chromium.mjs "$edge" edge "$1" > "$out/2" 2>&1 & local b=$!
  node test/firefox.mjs "$firefox" "$1" > "$out/3" 2>&1 & local c=$!
  wait $a || bad=1; wait $b || bad=1; wait $c || bad=1
  cat "$out"/*; rm -rf "$out"
  return $bad
}

# A Mac profile needs a click in System Settings. macOS then writes its values
# to this folder, so the test does that part itself.
managed="/Library/Managed Preferences"
mac_profile() {
  ./ai-off profile > profile.mobileconfig
  plutil -lint profile.mobileconfig
  sudo python3 - "$managed" <<'P'
import os, plistlib, sys
os.makedirs(sys.argv[1], exist_ok=True)
for p in plistlib.load(open("profile.mobileconfig", "rb"))["PayloadContent"]:
    values = {k: v for k, v in p.items() if not k.startswith("Payload")}
    with open(f"{sys.argv[1]}/{p['PayloadType']}.plist", "wb") as f:
        plistlib.dump(values, f)
P
  sudo killall cfprefsd || true
}

echo "== before"; check on
echo "== turn off"
if [ "$(uname -s)" = Darwin ]; then mac_profile; else ./ai-off --yes --recall; fi
status=$(./ai-off status); echo "$status"
if grep -q "●" <<< "$status"; then echo "status still lists something"; exit 1; fi
echo "== after"; check off
echo "== undo"
if [ "$(uname -s)" = Darwin ]; then sudo rm -f "$managed"/{com.google.Chrome,com.microsoft.Edge,com.brave.Browser,org.mozilla.firefox}.plist; sudo killall cfprefsd || true; else ./ai-off undo; fi
check on
if [ "$(uname -s)" = Linux ]; then
  for f in /etc/opt/chrome/policies/managed/ai-off.json /etc/opt/edge/policies/managed/ai-off.json /etc/firefox/policies/policies.json; do
    [ ! -e "$f" ] || { echo "$f is still there"; exit 1; }
  done
fi
echo "All good."
